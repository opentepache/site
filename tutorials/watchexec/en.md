---
title: Run a command when your files change with watchexec
description: Rerun tests, restart a server or rebuild automatically each time you save a file, choosing which changes count.
packages: [watchexec]
tested: {watchexec: 2.10.0}
updated: 2026-12-28
---
When you write code, you often save a file, switch to the terminal and repeat the same command. watchexec does the repeating: it watches a folder and runs your command each time something in it changes. It works with any language and any command.

This guide is for you if you run tests, build scripts or local servers while you edit.

## Create a small project

```sh
mkdir -p ~/watchexec-demo/src && cd ~/watchexec-demo
echo 'echo "version 1"' > src/app.sh
echo "notes" > src/readme.txt
```

Day to day you start watchexec in one terminal, edit in your editor and press Ctrl+C to stop. So that each example fits in one terminal, here it starts in the background with `&`, the file is changed by a command, and `kill` stops it. `$!` is the process number of the last background command.

## Run a command on every change

`-w` names the folder to watch and `-e` keeps only changes to files with that extension. What follows `--` is the command to run. It runs once at the start and again after each change.

```sh
watchexec -w src -e sh -- sh src/app.sh &
watcher=$!
sleep 1
echo 'echo "version 2"' > src/app.sh
sleep 1
echo "more notes" >> src/readme.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: sh src/app.sh]
version 1
[Command was successful]
[Running: sh src/app.sh]
version 2
[Command was successful]
```

The change to `readme.txt` runs nothing, because it does not end in `.sh`. The lines in square brackets come from watchexec and may appear slightly before or after the output of your command. For your own tests, something like `watchexec -e py -- pytest` is enough. Add `-c` to clear the screen before each run, and `-q` to hide the messages in square brackets.

## Restart a server

Some commands, such as a web server, do not finish. By default watchexec ignores changes while the command is still running. With `-r` it stops the process and starts a new one. This script reads a file when it starts and then waits, as a server would.

```sh
echo "one" > message.txt
cat > server.sh <<'EOF'
echo "server started: $(cat message.txt)"
exec sleep 30
EOF
watchexec -r -w message.txt -- sh server.sh &
watcher=$!
sleep 1
echo "two" > message.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: sh server.sh]
server started: one
[Running: sh server.sh]
server started: two
[Waiting 10s for processes to exit before stopping...]
```

The last line appears because the server was still running when watchexec stopped: it asks the process to end and waits up to 10 seconds for it.

## Wait for a change and see which file it was

`-p` skips the first run and waits for a change. With `--emit-events-to=environment`, watchexec tells your command what changed through variables: `WATCHEXEC_WRITTEN_PATH` holds the files that were written, separated by `:`. The paths are relative to the folder in `WATCHEXEC_COMMON_PATH`, here `src`. The single quotes matter, because they stop your shell from replacing the variable before watchexec runs the command.

```sh
watchexec -p -w src --emit-events-to=environment -- 'echo "changed: $WATCHEXEC_WRITTEN_PATH"' &
watcher=$!
sleep 1
echo "one more line" >> src/readme.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: echo "changed: $WATCHEXEC_WRITTEN_PATH"]
changed: readme.txt
[Command was successful]
```

## Ignore the files your command writes

If the command writes inside the watched folder, its own output can trigger it again, over and over. `-i` leaves out the files that match a pattern. The quotes keep your shell from expanding the `*`.

```sh
watchexec -i '*.log' -- 'echo building; date >> build.log' &
watcher=$!
sleep 1
echo "change" >> build.log
sleep 1
echo "change" >> src/readme.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: echo building; date >> build.log]
building
[Command was successful]
[Running: echo building; date >> build.log]
building
[Command was successful]
```

There are two runs: the one at the start and the one after `readme.txt` changes. Editing `build.log` causes none. watchexec also skips what your `.gitignore` lists, so build folders are usually left out already.

## Common problems

**A save does nothing.** The file may be listed in `.gitignore` or in one of the default exclusions, or its extension is not in `-e`. The `--print-events` option shows the changes that get through the filters.

```sh
watchexec -p -w src -e sh --print-events -- echo run &
watcher=$!
sleep 1
echo '# comment' >> src/app.sh
sleep 1
kill $watcher; wait $watcher
```

The output names the path of the file and the kind of change. If nothing appears after a save, the change was filtered out or happened outside the watched folder.

**Only the first part of a pipe or `&&` is repeated.** Your shell reads `|` and `&&` before watchexec does and leaves the rest out. Put the whole command in single quotes: `watchexec -- 'ls src | wc -l'`.

**Changes made during a long run are lost.** That is the default. Use `--on-busy-update=queue` to run once more after the current run ends, or `-r` to restart at once.

**Quotes inside your command disappear.** watchexec joins the words after `--` and hands them to a shell, so `watchexec -- sh -c "sleep 1"` runs `sh -c sleep 1` and fails with `missing operand`. Quote the whole command to keep the inner quotes: `watchexec -- 'sh -c "sleep 1"'`.

## Next steps

- [watchexec command-line documentation](https://github.com/watchexec/watchexec/tree/main/crates/cli), the official description.
- Run `man watchexec` to read about filters, signals and the rest of the options.
