---
title: Search your shell history with Atuin
description: Record every command with its folder and result, search it from Bash, keep private lines out of it and sync it between machines.
packages: [atuin]
tested: {atuin: 18.29.0}
updated: 2026-12-28
---
Atuin keeps your command history in a local database. For each command it also saves the folder where you ran it, how long it took and whether it failed, and you can search by any of those.

This guide is for people who often look for a command they ran days ago. It uses Bash. Everything works on your own machine without an account; only the last task, syncing between machines, needs one. By default Atuin also contacts its own server to check for new versions. The setup below turns that off, since APT already handles updates.

## Set up Atuin

Create a practice folder, turn off the version check, and load Atuin from `~/.bashrc`:

```sh
mkdir -p ~/atuin-demo/project && cd ~/atuin-demo
atuin config set update_check false
echo 'eval "$(atuin init bash)"' >> ~/.bashrc
source ~/.bashrc
```

In Zsh the line is `eval "$(atuin init zsh)"`, and in Fish it is `atuin init fish | source`. Your settings are now in `~/.atuin/config.toml`, a file with a comment for each option.

To bring in older commands, Atuin can import the history file of your shell; `atuin import auto` does it with your own. Here, so that the results are predictable, a small sample file takes its place. `HISTFILE` tells the import which file to read:

```sh
cat > sample_history <<'EOF'
sudo apt update
git status
docker compose up -d
git log --oneline
ssh ana@192.0.2.10
git status
EOF
HISTFILE=~/atuin-demo/sample_history atuin import bash
```

Imported commands have no folder or result, because the Bash history file does not keep them.

## Search while you type

At the prompt, press Ctrl-R. Atuin opens a list of your commands, with the newest at the bottom. Type a few letters to narrow it.

| Key | What it does |
|---|---|
| Ctrl-R | Open the search; inside it, change between all history, this machine, this session and others |
| Up, Down | Move through the results |
| Enter | Run the highlighted command |
| Tab | Put it on the command line to edit it first |
| Esc | Close the search |

Note that Enter runs the command right away. Use Tab when you want to check it. Atuin also opens this search with the Up arrow; if you prefer the usual behaviour, run `atuin config set bind_up_arrow false` and open a new terminal.

The same search works from the command line, so you can use the results elsewhere. `--cmd-only` prints just the commands, oldest first, and `--search-mode prefix` keeps those that start with the text:

```sh
atuin search --search-mode prefix --cmd-only "git "
```

```text
git log --oneline
git status
```

To see which commands you use most, ask for the statistics. It prints a bar for each of the most used ones, followed by the total and the number of different ones:

```sh
atuin stats
```

## Find commands by folder and result

From now on Atuin records what you run, with its folder and exit status. Try it in a terminal; the `ls` line fails on purpose:

```sh norun
cd project
ls missing-file
echo build finished
cd ..
```

`--cwd` keeps what you ran in one folder, and `--exit` keeps what ended with a given status. A status other than 0 means the command failed.

```sh norun
atuin search --cwd ~/atuin-demo/project --cmd-only
atuin search --exit 2 --cmd-only
```

```text
ls missing-file
echo build finished
cd ..
ls missing-file
```

The first three lines come from the first search and the last one from the second.

## Keep private commands out

Atuin already skips commands that contain some known kinds of access keys. You can add your own patterns in `history_filter`. Suppose you do not want server addresses in the history. The `sed` below writes the setting on the first line of the configuration file, so new commands that start with `ssh` are no longer saved. `prune` also removes the ones saved before, and `--dry-run` first shows which, without touching anything:

```sh
sed -i '1i history_filter = ["^ssh "]' ~/.atuin/config.toml
atuin history prune --dry-run
```

```text
Found 1 entry to prune.
… ssh ana@192.0.2.10	0s
```

The line starts with the date, cut here. If the list is what you expect, remove them:

```sh
atuin history prune
```

The patterns are regular expressions. They do not change the history file of Bash itself. For a single command you do not need a pattern: type a space before it and Atuin does not save it.

To remove something once, without adding a pattern, search for it first:

```sh
atuin search --search-mode prefix --cmd-only "docker "
```

```text
docker compose up -d
```

The same search with `--delete` erases every match and cannot be undone:

```sh
atuin search --search-mode prefix --delete "docker "
atuin search --search-mode prefix --cmd-only "docker "
```

The last search prints nothing.

## Sync between machines

Syncing is optional. It uploads your history, encrypted on your machine, to the Atuin server or to one of your own. Create the account on the first machine, then print your encryption key and keep it somewhere safe:

```sh norun
atuin register -u <username> -e <email>
atuin key
atuin sync
```

On the other machine, sign in with the same user. Atuin asks for the password and the key:

```sh norun
atuin login -u <username>
atuin sync
```

Without the key the synced history cannot be read.

## Common problems

**The search shows only a few commands.** Atuin only records what you run after its line is loaded. Import the older history with `atuin import auto`, and check that the line is in `~/.bashrc`.

**The commands inside a script are not recorded.** Atuin saves the line you type, such as `bash build.sh`, not what the script runs. It also records nothing in a shell whose own output is redirected to a file.

**A command is missing from the results.** Check the filter shown at the bottom left of the search. With any filter other than `GLOBAL` you only see part of the history; press Ctrl-R until it says `GLOBAL`.

## Next steps

- [Atuin documentation](https://docs.atuin.sh/), with every option of the search and the configuration.
- [Source code and release notes](https://github.com/atuinsh/atuin).
