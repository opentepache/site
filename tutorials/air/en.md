---
title: Reload a Go program on every save with air
description: Rebuild and restart a Go program each time you save a file, read build errors, pass arguments, keep settings and refresh the browser.
packages: [air]
tested: {air: 1.68.0}
updated: 2026-12-28
---
While you write a web server in Go, every change means stopping the program, building it again and starting it. air watches the files of your project and does those three steps each time you save.

This guide is for people who develop Go programs that keep running, such as web servers. air builds with your Go toolchain, so Go has to be installed. It is a tool for development, not for running a service in production.

## Set up a sample server

Install Go with APT. The `sudo` is there because APT changes the system:

```sh
sudo apt-get install -y golang-go
```

Create a small web server. It greets with `Hello`, or with the first argument it receives. The last line indents the file the standard Go way:

```sh
mkdir -p ~/air-demo && cd ~/air-demo
cat > go.mod <<'EOF'
module example.com/demo

go 1.24
EOF
cat > main.go <<'EOF'
package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    greeting := "Hello"
    if len(os.Args) > 1 {
        greeting = os.Args[1]
    }
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "<html><body>%s from the demo</body></html>\n", greeting)
    })
    log.Println("listening on 127.0.0.1:8080")
    log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
EOF
gofmt -w main.go
```

## Start it and change the code

Normally you run `air` in one terminal, from the project folder, and edit in your editor. You stop it with Ctrl+C. To follow this guide in a single terminal, start it in the background, send its messages to `air.log` and keep its process number:

```sh
air > air.log 2>&1 &
AIR_PID=$!
curl -s --retry 60 --retry-delay 1 --retry-connrefused http://127.0.0.1:8080
```

```text
<html><body>Hello from the demo</body></html>
```

Bash also prints a line such as `[1] 784` when it starts something in the background. `curl` asks for the page and retries until the server answers. The first build can take a while. Now change the text, wait a few seconds and ask again:

```sh
sed -i 's/from the demo/from air/' main.go
sleep 6
curl -s http://127.0.0.1:8080
tail -n 4 air.log
```

```text
<html><body>Hello from air</body></html>
main.go has changed
building...
running...
2026/12/29 05:35:46 listening on 127.0.0.1:8080
```

You did not build or restart anything. The date and time in the last line will be yours.

## Read build errors

Introduce a typo and look at what air says:

```sh
sed -i 's/log.Println/log.Printn/' main.go
sleep 6
grep -A2 '^# ' air.log
curl -s http://127.0.0.1:8080
```

```text
# example.com/demo
./main.go:18:6: undefined: log.Printn
failed to build, error: exit status 1
<html><body>Hello from air</body></html>
```

The compiler error appears in air's output, and the last version that did build keeps answering. Fix the typo and stop air:

```sh
sed -i 's/log.Printn/log.Println/' main.go
sleep 6
kill $AIR_PID
wait $AIR_PID
```

## Pass arguments to your program

What comes after `--` goes to your program, not to air:

```sh
air -- Howdy > air.log 2>&1 &
AIR_PID=$!
curl -s --retry 60 --retry-delay 1 --retry-connrefused http://127.0.0.1:8080
kill $AIR_PID
wait $AIR_PID
```

```text
<html><body>Howdy from air</body></html>
```

## Keep the settings in a file

`air init` writes a `.air.toml` file with the default values. air reads it on every start from that folder. These commands set the argument there and add `txt` to the file extensions that trigger a rebuild:

```sh
air init
sed -i 's/args_bin = \[\]/args_bin = ["Howdy"]/' .air.toml
sed -i 's/include_ext = \[/include_ext = ["txt", /' .air.toml
grep -E '^ *(args_bin|cmd|exclude_dir|include_ext) =' .air.toml
```

```text
…
.air.toml file created to the current directory with the default settings
  args_bin = ["Howdy"]
  cmd = "go build -o ./tmp/main ."
  exclude_dir = ["assets", "tmp", "vendor", "testdata"]
  include_ext = ["txt", "go", "tpl", "tmpl", "html"]
```

`cmd` is the build command: change it if your `main` package lives elsewhere, for example `./cmd/server`. `exclude_dir` lists folders air does not watch. The compiled program goes to `tmp`, so add that folder to your `.gitignore`.

## Refresh the browser too

air can sit between the browser and your program. You open air's port, and the page reloads by itself after each successful build. Turn on the proxy and set both ports: the one your program listens on and the one you will visit.

```sh
sed -i 's/enabled = false/enabled = true/' .air.toml
sed -i 's/app_port = 0/app_port = 8080/' .air.toml
sed -i 's/proxy_port = 0/proxy_port = 8090/' .air.toml
air > air.log 2>&1 &
AIR_PID=$!
curl -s --retry 60 --retry-delay 1 --retry-connrefused http://127.0.0.1:8090 | grep -E 'Howdy|EventSource\('
kill $AIR_PID
wait $AIR_PID
```

```text
<html><body>Howdy from air<script>(() => {
        const eventSource = new EventSource("/__air_internal/sse");
```

The answer on port 8090 is your page plus a script that waits for the reload signal. In a browser, visit `http://127.0.0.1:8090`. The page needs a `</body>` tag, which is where the script goes.

## Common problems

**`bind: address already in use`.** Another program holds the port, often an earlier copy of your server or a second air. `ss -ltnp` shows which process listens on each port.

**You save a file and nothing happens.** air only watches the extensions in `include_ext`: by default `go`, `tpl`, `tmpl` and `html`. Add yours, as shown above.

**The page does not change after a save.** Look at the output of air: if the build failed, you are still seeing the previous version.

## Next steps

- [air documentation](https://github.com/air-verse/air), with every setting of `.air.toml`.
- [Release notes](https://github.com/air-verse/air/releases).
