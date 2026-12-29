---
title: Shorten command output for coding agents with rtk
description: Run git, search, log and test commands through rtk, connect it to a coding agent and check how much text you saved.
packages: [rtk-oss]
tested: {rtk-oss: 1.4.0}
updated: 2026-12-28
---

A coding agent reads everything a command prints, and you pay for that text in tokens, the units
that models count. `rtk` runs the command for you and prints a shorter version of the result. It
helps whether an agent is reading or you are.

The package is `rtk-oss` and the command is `rtk`. It holds the build that upstream publishes with
Apache-2.0 code only: command filters and agent hooks, without the separately licensed proxy
engine. Telemetry is off until you accept it, and `rtk init` asks about it with `Yes` preselected.

## Set up a sample project

These commands create a small Git repository with a source file, a log and a change not yet committed:

```sh
mkdir -p ~/rtk-demo/src
cd ~/rtk-demo
git init -q -b main
git config user.name Ana
git config user.email ana@example.com
for i in $(seq 1 40); do
  printf 'def price%d(x):\n    return x + %d\n\n' "$i" "$i"
done > src/shop.py
for i in $(seq 1 30); do echo "10:00:$i INFO request ok"; done > app.log
echo "10:01:00 ERROR database timeout" >> app.log
echo "10:01:00 ERROR database timeout" >> app.log
git add -A
git commit -qm "Add demo shop"
sed -i 's/return x + 3$/return x * 3/' src/shop.py
echo "call the supplier" > notes.txt
```

## Compare a command with its short version

Put `rtk` in front of the command you already use:

```sh
git status
rtk git status
```

```text
On branch main
Changes not staged for commit:
  (use "git add <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
	modified:   src/shop.py

Untracked files:
  (use "git add <file>..." to include in what will be committed)
	notes.txt

no changes added to commit (use "git add" and/or "git commit -a")
* main
 M src/shop.py
?? notes.txt
```

The second result keeps the branch, the changed file and the new file, and drops the advice. The
same works for listings and history, with `rtk ls` and `rtk git log`.

## Search without flooding the screen

`rtk grep` takes the options of `grep`. When a file has many matches, it shows the first ones and
says how many it left out:

```sh
rtk grep return src/shop.py
```

```text
40 matches in 1 files:

return x + 1
return x + 2
…
return x + 25
  +15 more in src/shop.py [+15 hidden: rtk recall …]
```

The rest is not lost: `rtk` keeps the complete output on your computer, for 30 days by default. Each
stored output has a code, shown at the end of that last line and in the list of `rtk recall --list`.
Here `awk` takes the code of the newest entry, and `--from 39` prints that output from line 39:

```sh
rtk recall --list
hash=$(rtk recall --list | awk 'NR==2 {print $1}')
rtk recall "$hash" --from 39
```

```text
HASH               COMMAND                      LINES  HIDDEN      ORIG  EXIT TRUNC
…   grep_0_src_shop_py              40      15      1.2K     - 
src/shop.py:116:return x + 39
src/shop.py:119:return x + 40
```

To read only the start of a file, use `rtk read` with `--head-lines`:

```sh
rtk read src/shop.py --head-lines 5
```

## Keep only what failed

For a log, `rtk log` counts the messages by level and joins repeated errors:

```sh
rtk log app.log
```

```text
Log Summary
   [error] 2 errors (1 unique)
   [warn] 0 warnings (0 unique)
   [info] 30 info messages

[ERRORS]
   [×2] 10:01:00 ERROR database timeout
```

For tests, `rtk` knows runners such as pytest. This block installs pytest with APT, writes a
function with a mistake and runs its two tests:

```sh
sudo apt-get install -y python3-pytest
printf 'def add(a, b):\n    return a - b\n' > calc.py
printf 'from calc import add\n\ndef test_add():\n    assert add(2, 3) == 5\n\ndef test_zero():\n    assert add(0, 0) == 0\n' > test_calc.py
rtk pytest -q
```

```text
…
Pytest: 1 passed, 1 failed in 0.01s

Failures:
1. [FAIL] test_add
     test_calc.py:4: in test_add
     E   assert -1 == 5
     E    +  where -1 = add(2, 3)
```

The result names the failed test, the line and the values, and leaves out the rest. For any other
command, `rtk err` prints only the error lines and keeps the exit status:

```sh
rtk err sh -c 'echo building; echo "error: missing config.json" >&2; exit 2'
```

```text
error: missing config.json
```

## Connect your coding agent

A hook is a small program that the agent calls before running a command. The hook from `rtk` swaps
`git status` for `rtk git status`, so you do not type the prefix. `rtk rewrite` shows what a
command would become:

```sh
rtk rewrite 'git status'
echo
rtk rewrite 'cat notes.txt && ls'
echo
```

`rtk init` sets up the hook. With `-g` it does so for your user account, and with `--dry-run` it only
lists the files it would change. This is the plan for Claude Code:

```sh
rtk init -g --agent claude --dry-run
```

If you agree, apply it. `--auto-patch` accepts the change to `~/.claude/settings.json` without
asking. In a terminal it then asks about telemetry: press `n` and then Enter to refuse. The last two
commands turn it off and confirm it:

```sh
rtk init -g --agent claude --auto-patch
rtk telemetry disable
rtk telemetry status
```

Restart the agent afterwards. For other agents, `rtk init --help` lists the names that `--agent`
accepts, and options such as `--codex` and `--gemini`. The `maki` agent needs no setup: it uses `rtk`
when it is installed. To remove what was added:

```sh
rtk init -g --uninstall
```

## See how much you saved

`rtk` records each command it runs in a local database:

```sh
rtk gain
```

The report shows the number of commands, the estimated tokens before and after, and a table by
command. If you removed the hook, it also warns that none is installed. Add `--history` to see the
latest commands, or `--project` to count only the current folder.

## Common problems

- **The output seems to miss something.** Use the code in the last line with `rtk recall`, or run
  the command without filters with `rtk bypass`, for example `rtk bypass git status`.
- **`rtk rg` or `rtk tree` fail.** `rtk` runs the real program underneath. Install it with
  `sudo apt-get install ripgrep tree`.
- **`rtk grep return src` says that `src` is a directory.** As with `grep`, add `-r` to search a
  folder.
- **`rtk llm-proxy` says that `rtk-proxy` was not found.** That proxy is the separately licensed
  part, and this package does not include it. The hooks and filters work without it.

## Next steps

- [Official documentation](https://www.rtk-ai.app/docs/)
- [Source code and agent setup](https://github.com/rtk-ai/rtk)
- [Telemetry details](https://github.com/rtk-ai/rtk/blob/master/docs/TELEMETRY.md)
