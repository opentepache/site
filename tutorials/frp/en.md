---
title: Reach a service behind NAT with frp
description: Publish a local web server through your own frp server, by port or by domain, keep it private with a shared key and check that it is running.
packages: [frp]
tested: {frp: 0.73.0}
updated: 2026-12-30
---
A computer behind a home router or a company firewall cannot usually receive connections from outside. frp solves that with two programs. `frps` runs on a server that others can reach, and `frpc` runs next to the service you want to publish. `frpc` opens the connection outwards, and visitors arrive through `frps`.

This guide is for anyone who runs their own server and wants to reach a web page, an API or another TCP service on a second machine. To try everything safely, both programs run here on one computer and listen only on `127.0.0.1`, so nothing is exposed. The package does not set up a systemd service: you start each program yourself.

## Prepare a service and two configuration files

The first block installs Python, used only as a sample web server on port 8000. The token is a password shared by server and client; this one is random.

```sh
sudo apt-get install -y python3
mkdir -p ~/frp-demo/site && cd ~/frp-demo
echo "hello from behind the router" > site/index.html
python3 -m http.server 8000 --bind 127.0.0.1 --directory site >web.log 2>&1 &
TOKEN=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
```

The server file says where to wait for clients (`bindPort`), which port serves websites by domain (`vhostHTTPPort`) and where to show its status (`webServer`):

```sh
cat > frps.toml <<EOF
bindAddr = "127.0.0.1"
bindPort = 7000
auth.token = "$TOKEN"
vhostHTTPPort = 8080
log.disablePrintColor = true

webServer.addr = "127.0.0.1"
webServer.port = 7500
webServer.user = "admin"
webServer.password = "$TOKEN"
EOF
```

The client file says where the server is and lists what to publish. Each `[[proxies]]` block is one service. This one sends port 6000 of the server to port 8000 of the client. `webServer` here lets you query the running client later. Both files hold the token, so `chmod 600` makes them readable only by you.

```sh
cat > frpc.toml <<EOF
serverAddr = "127.0.0.1"
serverPort = 7000
auth.token = "$TOKEN"
log.disablePrintColor = true
webServer.addr = "127.0.0.1"
webServer.port = 7400

[[proxies]]
name = "web"
type = "tcp"
localPort = 8000
remotePort = 6000
EOF
chmod 600 frps.toml frpc.toml
```

## Start the server and the client

`verify` reads a file and reports mistakes without starting anything. `-c` names the file.

```sh
frps verify -c frps.toml
frpc verify -c frpc.toml
```

```text
frps: the configuration file frps.toml syntax is ok
frpc: the configuration file frpc.toml syntax is ok
```

Start both in the background, then ask for the page through port 6000, which belongs to `frps`:

```sh
frps -c frps.toml >frps.log 2>&1 &
sleep 1
frpc -c frpc.toml >frpc.log 2>&1 &
sleep 2
curl -s http://127.0.0.1:6000
```

```text
hello from behind the router
```

## Publish a website by domain name

With `type = "http"`, several sites share one port and `frps` picks the right one by the domain the visitor asked for. Add a second service and reload the client without stopping it:

```sh
cat >> frpc.toml <<EOF

[[proxies]]
name = "site"
type = "http"
localPort = 8000
customDomains = ["app.example.com"]
EOF
frpc reload -c frpc.toml
sleep 1
curl -s -H 'Host: app.example.com' http://127.0.0.1:8080
```

```text
reload success
hello from behind the router
```

On a real server, point the DNS record of your domain at it. Here `-H` imitates that by sending the domain name in the request.

## See what is running

```sh
frpc status -c frpc.toml
```

```text
Proxy Status...

TCP
Name  Status   LocalAddr       Plugin  RemoteAddr      Error  
web   running  127.0.0.1:8000          127.0.0.1:6000         

HTTP
Name  Status   LocalAddr       Plugin  RemoteAddr            Error  
site  running  127.0.0.1:8000          app.example.com:8080         
```

The server offers the same kind of information in a web page at `http://127.0.0.1:7500`, with the user and password of `frps.toml`.

## Share a service without opening a public port

An `stcp` service has no port on the server. Only a second `frpc`, called a visitor, that knows the same secret key can reach it. That suits administration panels and SSH.

```sh
SECRET=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
cat >> frpc.toml <<EOF

[[proxies]]
name = "private-web"
type = "stcp"
secretKey = "$SECRET"
localPort = 8000
EOF
frpc reload -c frpc.toml
cat > visitor.toml <<EOF
serverAddr = "127.0.0.1"
serverPort = 7000
auth.token = "$TOKEN"
log.disablePrintColor = true

[[visitors]]
name = "my-laptop"
type = "stcp"
serverName = "private-web"
secretKey = "$SECRET"
bindAddr = "127.0.0.1"
bindPort = 9000
EOF
chmod 600 visitor.toml
frpc -c visitor.toml >visitor.log 2>&1 &
sleep 2
curl -s http://127.0.0.1:9000
```

```text
reload success
hello from behind the router
```

On the visitor machine, port 9000 now behaves like the private service.

## Move to a real server

Copy `frps.toml` to the public machine, set `bindAddr = "0.0.0.0"` and use the server's address in `serverAddr`. Ports published with `tcp` then accept connections from anyone, so publish only what has its own protection, and keep the token long and private. In the firewall, open `bindPort` and the ports you publish, and no others.

## Common problems

**The client stops at once.** When the token differs from the server's, `frpc` says so and exits. Copy the same `auth.token` to both files.

```sh
sed 's/^auth.token.*/auth.token = "wrong"/; /^webServer/d' frpc.toml > bad.toml
frpc -c bad.toml || echo "status $?"
```

```text
…
login to the server failed: token in login doesn't match token from configuration. With loginFailExit enabled, no additional retries will be attempted
status 1
```

**`open ./frpc.ini: no such file or directory`.** Without `-c`, `frpc` looks for that file in the current folder. Name your TOML file.

**A service shows `port already used`.** Another published service already uses that `remotePort`. If the message is `port unavailable`, a program outside frp holds it. Choose a different port.

**The request returns nothing.** frp is up but the local service is not. Check it on the client machine first; `frpc.log` then shows `connect to local service … connection refused`.

When you finish, stop everything you started:

```sh
kill %1 %2 %3 %4
```

## Next steps

- [frp documentation](https://gofrp.org/en/docs/), with every proxy type and server option.
- [Authentication in frp](https://gofrp.org/en/docs/features/common/authentication/), for alternatives to a shared token.
- `/usr/share/doc/frp/examples/` holds a minimal file for each program.
