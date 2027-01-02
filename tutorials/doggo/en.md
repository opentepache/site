---
title: Look up DNS records with doggo
description: Query addresses, mail servers and reverse records, ask a chosen or encrypted resolver, and use the answers in scripts with short or JSON output.
packages: [doggo]
tested: {doggo: 1.5.0}
updated: 2026-12-30
---
DNS is the service that turns a name such as `example.com` into the data a program needs: an IP address, the mail server of a domain or a line of text that proves who owns it. doggo asks those questions from the terminal and shows the answers in a table. It helps when you publish a website, set up mail or wonder why a name does not resolve.

Most examples query a small DNS server that runs on your own machine, so you get the same answers as here. The section on public resolvers sends the name you ask about to those companies.

## Start a practice server

Without further options, doggo asks the DNS servers configured on your system. For practice you use dnsmasq, installed with APT, on port 5353. It knows a few names under `lab.example.com` that exist nowhere else.

```sh
sudo apt-get install -y dnsmasq-base jq
mkdir -p ~/dns-demo && cd ~/dns-demo
cat > zone.conf <<'EOF'
no-resolv
no-hosts
listen-address=127.0.0.1
bind-interfaces
port=5353
local=/lab.example.com/
local=/2.0.192.in-addr.arpa/
local-ttl=300
host-record=lab.example.com,192.0.2.10,2001:db8::10
cname=www.lab.example.com,lab.example.com
host-record=mail.lab.example.com,192.0.2.25
mx-host=lab.example.com,mail.lab.example.com,10
txt-record=lab.example.com,"v=spf1 mx -all"
EOF
/usr/sbin/dnsmasq --conf-file=zone.conf --pid-file="$PWD/dns.pid"
```

The `jq` program, installed in the same line, reads JSON and appears further on.

## Look up a name

Write the name and, after `@`, the server to ask. Without a record type, doggo asks for both kinds of address: `A` (IPv4) and `AAAA` (IPv6).

```sh
doggo lab.example.com @127.0.0.1:5353
```

```text
NAME              TYPE  CLASS  TTL   ADDRESS       NAMESERVER      
lab.example.com.  A     IN     300s  192.0.2.10    127.0.0.1:5353  
lab.example.com.  AAAA  IN     300s  2001:db8::10  127.0.0.1:5353  
```

`TTL` is how long, in seconds, others may keep the answer before asking again. It matters when you change a record: old answers can last that long. `NAMESERVER` says who replied.

## Ask for other record types

Add the type after the name. `MX` lists the mail servers of a domain, with a priority number in front (lower goes first):

```sh
doggo lab.example.com MX @127.0.0.1:5353
```

```text
NAME                   TYPE  CLASS  TTL   ADDRESS                   NAMESERVER      
lab.example.com.       MX    IN     300s  10 mail.lab.example.com.  127.0.0.1:5353  
mail.lab.example.com.  A     IN     300s  192.0.2.25                127.0.0.1:5353  
```

The second row is the address of that mail server, which some DNS servers add to save you a question.

`TXT` records hold free text, such as the SPF rule that says who may send mail for a domain. To go the other way, from an address to its name, use `-x`:

```sh
doggo lab.example.com TXT @127.0.0.1:5353
doggo -x 192.0.2.10 @127.0.0.1:5353
```

```text
NAME              TYPE  CLASS  TTL   ADDRESS           NAMESERVER      
lab.example.com.  TXT   IN     300s  "v=spf1 mx -all"  127.0.0.1:5353  
NAME                      TYPE  CLASS  TTL   ADDRESS           NAMESERVER      
10.2.0.192.in-addr.arpa.  PTR   IN     300s  lab.example.com.  127.0.0.1:5353  
```

## Use the answer in a script

`--short` prints only the values, one per line. `--json` prints everything in a structured form that `jq` can filter:

```sh
doggo www.lab.example.com A @127.0.0.1:5353 --short
doggo lab.example.com MX @127.0.0.1:5353 --json | jq -r '.responses[].answers[].address'
```

```text
lab.example.com.
192.0.2.10
10 mail.lab.example.com.
```

The first command shows two lines because `www` is an alias (`CNAME`): doggo prints the name it points to and then the address.

## Ask a public or encrypted resolver

When a change does not show up for you, ask a different resolver and compare. A plain query travels unencrypted. With `https://` (DNS over HTTPS) or `tls://` (DNS over TLS) in front of the server, it is encrypted on the way.

```sh
doggo example.com A @9.9.9.9
doggo example.com A @https://cloudflare-dns.com/dns-query
doggo example.com A @tls://1.1.1.1
```

Your addresses and times will differ from these:

```text
NAME          TYPE  CLASS  TTL   ADDRESS         NAMESERVER  
example.com.  A     IN     101s  172.66.147.243  9.9.9.9:53  
…
```

To follow the answer from the root of DNS down to the server that owns the name, add `--trace`. It talks to those servers directly, so the network must allow it.

```sh
doggo example.com --trace
```

## Common problems

**There is no answer and no error.** A name that does not exist, or has no record of that type, is not treated as a failure: doggo ends with status 0. The table is empty or has one `SOA` row, which describes the domain and is not the answer you asked for. In a script, use `--short`, which leaves that row out, and check the output instead of the status:

```sh
out=$(doggo nothing.lab.example.com @127.0.0.1:5353 --short)
echo "status $?, answer: '$out'"
```

```text
status 0, answer: ''
```

**`i/o timeout` or `connection refused`.** The server does not answer or a firewall blocks port 53. Try another server or an `https://` address. `--timeout` sets how long to wait:

```sh
doggo lab.example.com @127.0.0.1:5999 --timeout 2s || echo "status $?"
```

```text
…
status 9
```

**Short names give unexpected results.** When it asks the DNS servers of your system, doggo completes a name such as `www` with your search domains, the endings listed in `/etc/resolv.conf`. Write the full name, or add `--search=false`.

When you finish, stop the practice server:

```sh
kill "$(cat dns.pid)"
```

## Next steps

- [doggo documentation](https://doggo.mrkaran.dev/docs/), with every transport and option.
- `doggo --help` shows how to keep your preferred options in a configuration file or in `DOGGO_` environment variables.
