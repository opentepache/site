---
title: Send HTTP requests from the terminal with xh
description: Test a web API with xh. Preview requests, send JSON, check status codes and keep headers between calls, against a local practice server.
packages: [xh]
tested: {xh: 0.26.3}
updated: 2026-12-28
---
When you work with a web API you need to send it a request and read the answer: check that an address responds, see which headers come back, or create a record with a few fields. xh does that with a short command line, without writing JSON or headers by hand.

This guide is for developers and system administrators who test APIs from the terminal. The examples talk to a small server that runs on your own machine, so nothing is sent outside. It is written in Python, which you install with APT in the first block.

## Start a practice server

This creates a folder, writes a server with a list of two users and starts it in the background on port 8000:

```sh
sudo apt-get install -y python3
mkdir -p ~/xh-demo && cd ~/xh-demo
cat > server.py <<'EOF'
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit

USERS = [{"name": "Ada", "role": "admin"}, {"name": "Grace", "role": "dev"}]


class Demo(BaseHTTPRequestHandler):
    def reply(self, status, data, headers={}):
        body = (json.dumps(data, indent=4) + "\n").encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        for name, value in headers.items():
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        url = urlsplit(self.path)
        role = parse_qs(url.query).get("role")
        if url.path == "/users":
            self.reply(200, [u for u in USERS if not role or u["role"] in role])
        elif url.path == "/people":
            self.reply(301, {}, {"Location": "/users"})
        else:
            self.reply(404, {"error": "not found"})

    def do_POST(self):
        data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.reply(201, {"received": data, "team": self.headers.get("X-Team")})

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("127.0.0.1", 8000), Demo).serve_forever()
EOF
python3 server.py &
sleep 1
```

Two options appear in almost every example. `-I` (`--ignore-stdin`) tells xh not to read its standard input, which matters when the command runs from a script. `-b` shows only the body of the answer. Without `-b`, in a terminal xh also shows the status and headers, and colours the output.

## Look at a request before sending it

`--offline` builds the request and prints it without sending anything. Use it to check what xh understood. The address comes first; after it, `name==value` adds a parameter to the query string, and xh encodes it for you.

```sh
xh -I --offline example.com/search q=='red shoes' page==2
```

```text
GET /search?q=red+shoes&page=2 HTTP/1.1
Accept-Encoding: gzip, deflate, br, zstd
User-Agent: xh/0.26.3
Connection: keep-alive
Accept: */*
Host: example.com
```

To pass the request to someone who uses curl, `--curl` prints the equivalent command:

```sh
xh -I --curl https://api.example.com/items name=pen price:=2
```

```text
curl https://api.example.com/items -H 'content-type: application/json' -H 'accept: application/json, */*;q=0.5' -d '{"name":"pen","price":2}'
```

## Ask for data

A request without data is a GET. An address that starts with `:` points to your own machine, so `:8000/users` means `http://localhost:8000/users`.

```sh
xh -I -b :8000/users role==dev
```

```text
[
    {
        "name": "Grace",
        "role": "dev"
    }
]
```

With `-h` you get only the status line and the headers. The date will be yours:

```sh
xh -I -h :8000/users
```

```text
HTTP/1.0 200 OK
Server: BaseHTTP/0.6 Python/3.13.5
Date: Tue, 29 Dec 2026 04:44:08 GMT
Content-Type: application/json
Content-Length: 123
```

## Send JSON

When you add data, xh sends a POST with a JSON body. The separator decides what each item is: `name=value` is a text field, `name:=value` is a raw JSON value (a number, `true`, a list) and `Name:value` is a header.

```sh
xh -I -b :8000/users name=Linus role=dev active:=true X-Team:core
```

```text
{
    "received": {
        "name": "Linus",
        "role": "dev",
        "active": true
    },
    "team": "core"
}
```

For a larger body, write it in a file and pass it with `@`:

```sh
echo '{"name": "Margaret", "role": "admin"}' > new.json
xh -I -b :8000/users @new.json
```

```text
{
    "received": {
        "name": "Margaret",
        "role": "admin"
    },
    "team": null
}
```

## Use the result in a script

xh ends with an error status when the server answers with an error: 4 for a 4xx code and 5 for a 5xx one. A script can rely on that without reading the text.

```sh
xh -I -b :8000/missing
echo "status $?"
```

```text
xh: warning: HTTP 404 Not Found
{
    "error": "not found"
}
status 4
```

A redirect that is not followed also counts, with status 3. Add `--follow` to go to the new address:

```sh
xh -I -b --follow :8000/people
```

```text
[
    {
        "name": "Ada",
        "role": "admin"
    },
    {
        "name": "Grace",
        "role": "dev"
    }
]
```

## Keep headers between requests

A session saves custom headers, credentials and cookies in a file and sends them again. Here the header is given only in the first request, and the second one still carries it. The `./` makes xh use a file in this folder.

```sh
xh -I -b --session=./session.json :8000/users role==admin X-Team:core
xh -I -b --session=./session.json :8000/users name=Alan
```

```text
[
    {
        "name": "Ada",
        "role": "admin"
    }
]
{
    "received": {
        "name": "Alan"
    },
    "team": "core"
}
```

The session file is plain text. If it holds a token or a password, do not share it or add it to a repository.

## Save an answer to a file

`-d` downloads the body instead of printing it, and `-o` names the file. It replaces a file with the same name without asking.

```sh
xh -I -d -o users.json :8000/users
```

xh shows the headers, the size and the speed while it works. `-d` also follows redirects.

When you finish, stop the practice server:

```sh
kill %1
```

## Common problems

**xh complains about the request body in a script or a cron job.** Outside a terminal, xh takes whatever arrives on standard input as the body, and it cannot combine that with `name=value` items. Add `-I`:

```sh
echo '{}' | xh --offline example.com name=Ada || echo "status $?"
```

```text
xh: error: Request body (from stdin) and request data (key=value) cannot be mixed. Pass --ignore-stdin to ignore standard input.
status 1
```

**A secure site answers with an error or a redirect.** An address without a scheme uses `http://`. Write `https://` in front, or add `--https`.

**`:=` fails with a JSON parse error.** The value after `:=` must be valid JSON, and the shell must not touch its quotes. Put the value between single quotes; `--print=B` shows only the body that would be sent:

```sh
xh -I --offline --print=B example.com tags:='["a","b"]'
```

```text
{"tags":["a","b"]}
```

## Next steps

- [xh README](https://github.com/ducaale/xh), with every kind of request item and more examples.
- [HTTPie documentation on nested JSON](https://httpie.io/docs/cli/nested-json), for bodies with objects inside objects; xh uses the same syntax.
- `xh help` prints the full description of each option.
