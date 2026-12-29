---
title: Load test a web server with vegeta
description: Send requests at a fixed rate with vegeta, read latencies and status codes, find where a service stops keeping up and draw the results.
packages: [vegeta]
tested: {vegeta: 12.13.0}
updated: 2026-12-28
---
Before a service gets real traffic, it helps to know how it behaves under load: how long answers take, whether errors appear and how many requests per second it can handle. vegeta sends requests at the rate you choose and summarises what came back.

This guide is for developers and system administrators. A load test can take a service down, so run it only against servers you own or have permission to test. The examples use a small server on your own machine, written in Python, which you install with APT in the first block.

## Start a practice server

The server answers `/` at once, waits 0.2 seconds before answering `/slow` and returns 404 for anything else:

```sh
sudo apt-get install -y python3
mkdir -p ~/vegeta-demo && cd ~/vegeta-demo
cat > server.py <<'EOF'
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Demo(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/slow":
            time.sleep(0.2)
        self.send_response(200 if self.path in ("/", "/slow") else 404)
        self.send_header("Content-Length", "3")
        self.end_headers()
        self.wfile.write(b"ok\n")

    def log_message(self, *args):
        pass


ThreadingHTTPServer.request_queue_size = 128
ThreadingHTTPServer(("127.0.0.1", 8000), Demo).serve_forever()
EOF
python3 server.py 2>/dev/null &
sleep 1
```

## Run a first test

`vegeta attack` sends the requests and `vegeta report` reads the results. A target is a line with the method and the address. `-rate=50` means 50 requests per second and `-duration=5s` how long to keep sending. The results go to a file, in a binary format:

```sh
echo "GET http://127.0.0.1:8000/" | vegeta attack -rate=50 -duration=5s > first.bin
vegeta report first.bin
```

```text
Requests      [total, rate, throughput]         250, 50.21, 50.20
Duration      [total, attack, wait]             4.98s, 4.979s, 991.579µs
Latencies     [min, mean, 50, 90, 95, 99, max]  553.59µs, 987.703µs, 856.287µs, 1.156ms, 1.575ms, 4.763ms, 5.322ms
Bytes In      [total, mean]                     750, 3.00
Bytes Out     [total, mean]                     0, 0.00
Success       [ratio]                           100.00%
Status Codes  [code:count]                      200:250
Error Set:
```

Your times will differ. These lines matter most:

| Line | What it tells you |
| --- | --- |
| Requests | How many were sent, the rate reached and the throughput, which counts only successful answers |
| Latencies | Time per request: minimum, mean, percentiles and maximum. 99 is the time that 99 of every 100 requests stayed within |
| Success | Share of answers with a 2xx or 3xx status |
| Status Codes | Count per code; 0 means there was no answer |

## Test several addresses

A file can hold several targets, which vegeta uses in turn. A line with `Name: value` under a target adds that header to it.

```sh
cat > targets.txt <<'EOF'
GET http://127.0.0.1:8000/
GET http://127.0.0.1:8000/slow
GET http://127.0.0.1:8000/missing
X-Test: load
EOF
vegeta attack -targets=targets.txt -rate=30 -duration=4s > mixed.bin
vegeta report mixed.bin
```

```text
Requests      [total, rate, throughput]         120, 30.25, 19.35
Duration      [total, attack, wait]             4.134s, 3.966s, 168.039ms
Latencies     [min, mean, 50, 90, 95, 99, max]  542.099µs, 67.552ms, 915.979µs, 201.034ms, 201.154ms, 201.288ms, 201.351ms
Bytes In      [total, mean]                     360, 3.00
Bytes Out     [total, mean]                     0, 0.00
Success       [ratio]                           66.67%
Status Codes  [code:count]                      200:80  404:40
Error Set:
404 Not Found
```

A third of the requests went to a path that does not exist, and the report says so. It also shows why the mean is not enough: it is around 68 ms, but no request took that long. Most finished in about a millisecond and the slow ones took 200 ms.

## Look at the distribution

The same results file can be read again without repeating the test. A histogram groups the requests by time; you choose the limits of each group:

```sh
vegeta report -type='hist[0,5ms,100ms,300ms]' mixed.bin
```

```text
Bucket           #   %       Histogram
[0s,     5ms]    80  66.67%  ##################################################
[5ms,    100ms]  0   0.00%
[100ms,  300ms]  40  33.33%  #########################
[300ms,  +Inf]   0   0.00%
```

For a script, `-type=json` gives the full report. Times are in nanoseconds, so this divides by a million:

```sh
vegeta report -type=json mixed.bin |
  python3 -c 'import json, sys; r = json.load(sys.stdin); print(r["success"], r["latencies"]["99th"] / 1e6, "ms")'
```

```text
0.6666666666666666 201.287875 ms
```

## Find the limit

vegeta opens as many workers, or parallel senders, as it needs to hold the rate. With `-max-workers` you cap them, which is like a fixed number of clients that wait for each answer. `-workers` is how many it starts with.

```sh
echo "GET http://127.0.0.1:8000/slow" |
  vegeta attack -rate=100 -duration=3s -max-workers=5 -workers=5 |
  vegeta report
```

```text
Requests      [total, rate, throughput]         76, 25.20, 23.63
Duration      [total, attack, wait]             3.216s, 3.016s, 200.818ms
…
Success       [ratio]                           100.00%
Status Codes  [code:count]                      200:76
…
```

You asked for 100 per second and got about 25: five workers, each busy for 0.2 seconds, cannot do more. With `-rate=0` there is no target rate, and each worker sends as soon as it gets an answer:

```sh
echo "GET http://127.0.0.1:8000/slow" |
  vegeta attack -rate=0 -max-workers=20 -duration=3s |
  vegeta report | grep -E 'Requests|Success'
```

With 20 workers and 0.2 seconds per answer, expect a rate close to 100 per second. Raise the number step by step and watch where the latencies grow or errors appear.

## Draw the results

`vegeta plot` writes a web page with a chart of latency over time. `-title` sets the title of the page. Open it in a browser:

```sh
vegeta plot -title=Demo mixed.bin > plot.html
```

Errors appear as a series of their own, so you can see when they started. When you finish, stop the server:

```sh
kill %1
```

## Common problems

**vegeta rejects the target.** Each target needs the method in front, as in `GET http://127.0.0.1:8000/`:

```sh
echo "127.0.0.1:8000" | vegeta attack -rate=5 -duration=1s > bad.bin || echo "status $?"
```

```text
… bad target: 127.0.0.1:8000
status 1
```

**Success is 0% and the only code is 0.** No answer arrived. The `Error Set` says why: nothing listens on that port, the name does not resolve or the answer took longer than `-timeout`, 30 seconds by default. This test forces the last case:

```sh
python3 server.py 2>/dev/null &
sleep 1
echo "GET http://127.0.0.1:8000/slow" |
  vegeta attack -rate=10 -duration=2s -timeout=100ms |
  vegeta report | grep -E 'Success|Status|deadline'
kill %1
```

```text
Success       [ratio]                           0.00%
Status Codes  [code:count]                      0:20
Get "http://127.0.0.1:8000/slow": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

**The reached rate is lower than `-rate`.** Look for a low `-max-workers`, or check whether the machine that sends is the one that is saturated. Testing from another machine keeps the load generator from competing with the service.

## Next steps

- [vegeta README](https://github.com/tsenart/vegeta), with every option of the attack, the targets format and the report types.
- `vegeta -h` lists the commands and their options.
