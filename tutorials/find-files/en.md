---
title: Find files and text with fd, ripgrep and fzf
description: Search a project by file name or by content, skip the noise that git already ignores, and pick results interactively from the terminal.
packages: [fd-find, ripgrep, fzf]
tested: {fd-find: 10.5.2, ripgrep: 16.0.0, fzf: 0.77.0}
updated: 2026-12-28
---
Looking for a file or a line of text is something you do many times a day in a project. These three tools cover it: fd finds files by name, ripgrep searches inside them, and fzf lets you pick one result from a list by typing a few letters.

This guide is for people who work with code or many text files in a terminal. It helps to know what `find` and `grep` do, although it is not required. Two commands have names that differ from the package: fd is run as `fdfind`, and ripgrep as `rg`.

## Set up a sample project

Create a small project with a few files, a hidden one, and a `build` folder that git is told to ignore:

```sh
mkdir -p ~/find-demo && cd ~/find-demo
git init -q
mkdir src tests docs build
cat > src/app.py <<'EOF'
import utils

def main():
    # TODO: read the port from the settings
    utils.start(8080)
EOF
cat > src/utils.py <<'EOF'
def start(port):
    print(f"listening on {port}")
EOF
cat > tests/test_app.py <<'EOF'
from src import app

# TODO: test a second port
EOF
printf '# Setup\n\nTodo list: choose a port.\n' > docs/setup.md
echo 'port 8080 ready' > build/app.log
echo 'PORT=8080' > .env
echo 'build/' > .gitignore
```

## Find files by name

Give `fdfind` part of a name and it lists what matches under the current folder. `-e` filters by extension and `-t d` keeps only folders:

```sh
fdfind app
fdfind -e md
fdfind -t d
```

```text
src/app.py
tests/test_app.py
docs/setup.md
docs/
src/
tests/
```

The text you type is a regular expression, a small pattern language. If the pattern is all lowercase, case does not matter; with one capital letter, it does.

## Search inside files

`rg` searches the content of every file under the folder you give, here `.`, the current one. `-n` adds line numbers, `-i` ignores case, `-l` lists only file names and `-C1` adds one line of context around each match. `--sort path` keeps the output in the same order every time; without it the order can change between runs.

```sh
rg -n --sort path TODO .
rg -i --sort path -l todo .
rg -n -C1 'def start' .
```

```text
./src/app.py:4:    # TODO: read the port from the settings
./tests/test_app.py:3:# TODO: test a second port
./docs/setup.md
./src/app.py
./tests/test_app.py
./src/utils.py:1:def start(port):
./src/utils.py-2-    print(f"listening on {port}")
```

These results are shown the way `rg` writes them to a file or to another program. On your screen it puts each file name on its own line, with its matches below, and always adds line numbers.

In the last result, `:` marks the line that matched and `-` the context. You can limit the search to one language with `-t`, and search text as it is, without regular expression rules, with `-F`:

```sh
rg --sort path -t py -l port .
rg -n --sort path -F 'start(' .
```

```text
./src/app.py
./src/utils.py
./tests/test_app.py
./src/app.py:5:    utils.start(8080)
./src/utils.py:1:def start(port):
```

## Look at hidden and ignored files

Both tools skip hidden files (names starting with a dot) and, inside a git repository, what `.gitignore` excludes. That keeps out compiled files and downloaded dependencies. When you need them, ask for them:

```sh
rg --sort path 8080 .
rg --sort path --hidden --no-ignore 8080 .
fdfind -H env
fdfind -I log
```

```text
./src/app.py:    utils.start(8080)
./.env:PORT=8080
./build/app.log:port 8080 ready
./src/app.py:    utils.start(8080)
.env
build/app.log
```

In `rg` the options are `--hidden` and `--no-ignore`; in `fdfind`, `-H` and `-I`. Together with `--hidden`, `rg` also looks inside the `.git` folder.

## Do something with the results

`-X` runs a command once with all the files found as arguments. Here it counts lines, and `sort -n` orders them by size:

```sh
fdfind -e py -X wc -l | sort -n
rg -n --sort path TODO -r FIXME .
```

```text
  2 ./src/utils.py
  3 ./tests/test_app.py
  5 ./src/app.py
 10 total
./src/app.py:4:    # FIXME: read the port from the settings
./tests/test_app.py:3:# FIXME: test a second port
```

The second command uses `-r` to show how each line would look with a replacement. It only changes what is printed; the files stay the same.

## Pick a result with fzf

fzf reads a list and narrows it as you type. The letters do not need to be next to each other. With `--filter` it prints the matches without opening the screen, which is useful to see how it chooses:

```sh
fdfind -t f | fzf --filter utl
```

```text
src/utils.py
```

Without that option, fzf takes over the terminal and prints the line you choose. The first command below also shows the content of the highlighted file on the side, where `{}` stands for that line:

```sh norun
fdfind -t f | fzf --preview 'cat {}'
rg -n TODO . | fzf
```

| Key | What it does |
| --- | --- |
| Up and Down | Move through the list |
| Enter | Accept the highlighted line |
| Esc | Leave without choosing |

## Use fzf from your shell

fzf can also add shortcuts to Bash. These lines turn them on for every session, and tell the file shortcut to use `fdfind`, so it leaves out ignored and hidden files:

```sh
echo 'eval "$(fzf --bash)"' >> ~/.bashrc
echo "export FZF_CTRL_T_COMMAND='fdfind --type f'" >> ~/.bashrc
source ~/.bashrc
```

| Key | What it does |
| --- | --- |
| Ctrl-T | Pick files and paste them into the command line |
| Tab | In that list, mark several files |
| Ctrl-R | Search your command history |
| Alt-C | Pick a folder and move into it |

You can also type `**` and press Tab to complete a path by searching. Write this and press Tab right after the asterisks, without a space:

```sh norun
cat src/**
```

With Zsh, use `source <(fzf --zsh)` in `~/.zshrc`. With Fish, use `fzf --fish | source` in `~/.config/fish/config.fish`.

## Common problems

**`fd` answers that the command does not exist.** The package installs it as `fdfind`. If you prefer the short name, add an alias; it takes effect in new terminals:

```sh
echo "alias fd=fdfind" >> ~/.bashrc
```

**A file you know about does not appear.** It is probably hidden or ignored. Repeat the search with the options from "Look at hidden and ignored files".

**`rg` finds nothing inside a `while read` loop or after a `|`.** When no folder is given and another program is sending it text, `rg` searches that text instead of your files. Write the folder, even if it is `.`.

**The text you search for starts with a dash.** `rg` takes it for an option. Put `-e` before it:

```sh
echo 'run with --verbose' > docs/flags.md
rg -e --verbose docs
```

```text
docs/flags.md:run with --verbose
```

## Next steps

- [ripgrep user guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md), with filters and configuration.
- [fd documentation](https://github.com/sharkdp/fd), with more ways to run commands on results.
- [fzf documentation](https://junegunn.github.io/fzf/), with its search syntax and settings.
