---
title: Read JSON and logfmt logs comfortably with hl
description: Turn JSON and logfmt logs into readable lines, filter them by level, field or time, merge several files and follow them live.
packages: [hl]
tested: {hl: 0.36.8}
updated: 2026-12-28
---
Many programs write their logs as one JSON object per line, or in logfmt, a list of `key=value` pairs. Both are good for machines and tiring for people. hl rewrites each entry as a line with the time, the level and the message first, and the other fields after them.

This guide is for anyone who runs services and reads their logs. hl works on your files and on whatever another program sends it; you do not need an account or a server.

## Prepare two example logs

By default hl opens its output in a pager, a program such as `less` that lets you scroll; `q` closes it. To see everything directly in the terminal while you practice, turn it off with a variable:

```sh
export HL_PAGING=never
mkdir -p ~/hl-demo
cd ~/hl-demo
cat > api.log <<'EOF'
{"ts":"2026-12-28T09:00:01Z","level":"info","msg":"server started","port":8080}
{"ts":"2026-12-28T09:05:40Z","level":"debug","msg":"cache miss","key":"user:42"}
{"ts":"2026-12-28T09:07:02Z","level":"warn","msg":"request","path":"/orders","status":200,"duration":1.8}
{"ts":"2026-12-28T09:09:13Z","level":"error","msg":"request","path":"/orders","status":500,"duration":0.4}
EOF
cat > worker.log <<'EOF'
ts=2026-12-28T09:01:00Z level=info msg="worker ready" queue=mail
ts=2026-12-28T09:09:12Z level=error msg="job failed" queue=mail error="database timeout"
EOF
hl api.log
```

```text
2026-12-28 09:00:01.000 [INF] server started › port=8080
2026-12-28 09:05:40.000 [DBG] cache miss › key=user:42
2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
2026-12-28 09:09:13.000 [ERR] request › path=/orders status=500 duration=0.4
```

## Keep only what matters

`-l` shows a level and everything more serious. With `w` you get warnings and errors:

```sh
hl -l w api.log
```

```text
2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
2026-12-28 09:09:13.000 [ERR] request › path=/orders status=500 duration=0.4
```

`-f` filters by the value of a field: `=` must be equal, `!=` different and `~=` contains. For conditions with numbers or several choices, use `-q`:

```sh
hl -q 'status >= 500 or duration > 1' api.log
```

This prints the same two lines: one took longer than a second and the other failed. To limit the time range, use `--since` and `--until`:

```sh
hl --since '2026-12-28 09:05:00' --until '2026-12-28 09:08:00' api.log
```

```text
2026-12-28 09:05:40.000 [DBG] cache miss › key=user:42
2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
```

With recent logs, shorter forms such as `--since -1h` or `--since today` also work.

## Merge several files by time

Give hl all the files and add `--sort`. It mixes the entries in the order they happened, even if one file is JSON and the other logfmt:

```sh
hl --sort api.log worker.log
```

```text
#0 │ api.log    │ 2026-12-28 09:00:01.000 [INF] server started › port=8080
#1 │ worker.log │ 2026-12-28 09:01:00.000 [INF] worker ready › queue=mail
#0 │ api.log    │ 2026-12-28 09:05:40.000 [DBG] cache miss › key=user:42
#0 │ api.log    │ 2026-12-28 09:07:02.000 [WRN] request › path=/orders status=200 duration=1.8
#1 │ worker.log │ 2026-12-28 09:09:12.000 [ERR] job failed › queue=mail error="database timeout"
#0 │ api.log    │ 2026-12-28 09:09:13.000 [ERR] request › path=/orders status=500 duration=0.4
```

The first columns say which file each line comes from. Compressed files, for example `.gz`, can be read the same way.

## Choose fields and time zone

`-h` hides a field. `'*'` means all of them, and a `!` in front brings one back:

```sh
hl -l e -h '*' -h '!status' api.log
```

```text
2026-12-28 09:09:13.000 [ERR] request › status=500 ...
```

The dots tell you there are hidden fields. Times are shown in UTC, so they may not match your clock; `-L` uses your local zone, and `--time-zone` takes a name:

```sh
hl -l e --time-zone America/Mexico_City worker.log
```

```text
2026-12-28 03:09:12.000 [ERR] job failed › queue=mail error="database timeout"
```

To get the original lines of what you filtered, for another program, add `-r`.

## Follow logs live

`-F` keeps reading the files and shows new entries as they arrive, in time order. `Ctrl + c` stops it:

```sh norun
hl -F api.log worker.log
```

hl also reads from a pipe, and understands the JSON that the system journal produces:

```sh norun
journalctl -o json -n 200 | hl
journalctl -o json -f | hl -P
```

The first shows the last 200 entries of the journal; the second follows it. `-P` turns off the pager. You may only see your own entries unless your user belongs to the group that can read the whole journal.

## Common problems

**Each line has a prefix before the JSON.** Some tools put a name or a date in front, and hl then leaves the line as it is. Add `--allow-prefix`.

**The screen stays in a viewer and the prompt does not come back.** That is the pager. Press `q`, or use `-P` when you do not want it.

**A filter returns nothing.** Compare your condition with an original entry, which you can see with `-r`. In field names, hl ignores upper and lower case and treats `-` and `_` as the same, so any other difference counts.

**A filter with `!=` leaves out too much.** It also drops the entries that lack the field. To keep them, add `?`, as in `-f 'status?!=200'`.

## Next steps

- [hl documentation](https://github.com/pamburus/hl#readme), with the full query language and configuration.
