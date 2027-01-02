---
title: Search files and text in the terminal with television
description: Filter files, TODO lines and Git branches with tv, with previews, channels of your own and Bash shortcuts.
packages: [television]
tested: {television: 0.15.9}
updated: 2026-12-30
---
`television`, whose command is `tv`, is an interactive finder: it shows a list, filters it as you type, previews the highlighted entry and, when you press Enter, prints what you picked. Each list is called a channel: there is one for files, one for Git branches, and the ones you define.

This guide is for anyone who looks things up in the terminal and wants to hand them to another command.

## Prepare the programs and some sample files

Channels use other programs to list and display things. With APT, install `fdfind` (package `fd-find`), which lists files; `batcat` (package `bat`), which shows them in color; and `rg` (package `ripgrep`), which searches text.

```sh
sudo apt-get install -y fd-find bat ripgrep
```

Create a folder with two small files.

```sh
mkdir -p ~/tv-demo/src ~/tv-demo/docs && cd ~/tv-demo
printf 'def login(user):\n    # TODO: check the password\n    return True\n' > src/app.py
printf '# Notes\nTODO: write the manual\n' > docs/notes.md
```

## Adapt the files channel to Debian

The bundled `files` channel calls `fd` and `bat`, but on Debian and Ubuntu those commands are named `fdfind` and `batcat`. Define a channel with the same name and yours is used instead. `source` produces the list, `preview` shows the highlighted entry and `{}` is replaced by it.

```sh
mkdir -p ~/.config/television/cable
cat > ~/.config/television/cable/files.toml <<'EOF'
[metadata]
name = "files"
description = "Files in the current folder"
requirements = ["fdfind", "batcat"]

[source]
command = "fdfind --type f"

[preview]
command = "batcat --color=always --style=numbers '{}'"
EOF
```

Now open `tv`, which uses `files` unless you name another channel, or pass the chosen file to another command. In the second case pick a single file: `less` would take several as one name. If you quit without picking, it gets an empty name and says the file does not exist.

```sh norun
tv
less "$(tv files)"
```

| Key | What it does |
| --- | --- |
| Type | Filters the list; letters need not be adjacent |
| ↑ and ↓ | Move the highlight |
| Enter | Picks and exits |
| Tab | Marks the entry and moves to the next one, to pick several |
| Ctrl+T | Opens the channel list |
| Ctrl+O | Hides or shows the preview |
| Ctrl+H | Shows the key help |
| Esc | Exits without picking |

## Filter any list

`tv` also takes what arrives through a pipe, or the output of the command you give with `--source-command`. The `--take-1` option picks the first entry without opening the screen, which is handy for testing. In a script, when you are not piping anything in, add `< /dev/null` so `tv` does not read the script's own input.

```sh
printf 'staging\nproduction\n' | tv --take-1
tv --source-command 'fdfind -e md' --take-1 < /dev/null
```

```text
staging
docs/notes.md
```

Without that option you do the picking. `--preview-command` adds a preview.

```sh norun
printf 'staging\nproduction\n' | tv
tv --source-command 'fdfind -e md' --preview-command "batcat --color=always '{}'"
```

## Create a channel for your pending work

This channel collects the `TODO` lines in the folder. `rg` returns each one as `file:line:text`. The template `{split:\::0}` takes the first piece separated by `:`, and `{split:\::1}` the second. `output` decides what is printed when you pick, and `offset` scrolls the preview to that line.

```sh
cat > ~/.config/television/cable/todo.toml <<'EOF'
[metadata]
name = "todo"
description = "Lines with TODO"
requirements = ["rg", "batcat"]

[source]
command = "rg --sort path --line-number --no-heading TODO"
output = "{split:\\::0}:{split:\\::1}"

[preview]
command = "batcat --color=always --style=numbers --highlight-line '{split:\\::1}' '{split:\\::0}'"
offset = "{split:\\::1}"
EOF
tv todo --take-1 < /dev/null
```

```text
docs/notes.md:2
```

With that you can open the file right at the chosen line. `${choice%:*}` is the name and `${choice##*:}` the number.

```sh norun
choice=$(tv todo)
less "+${choice##*:}" "${choice%:*}"
```

## Call it from the command line

`tv init bash` generates the Bash shortcuts. Add it to the end of `~/.bashrc` and open a new terminal.

```sh
echo 'eval "$(tv init bash)"' >> ~/.bashrc
```

For Zsh use `eval "$(tv init zsh)"` in `~/.zshrc`, and for Fish, `tv init fish | source` in `config.fish`.

| Key | What it does |
| --- | --- |
| Ctrl+T | Searches with the channel that fits what you have already typed |
| Ctrl+R | Searches your history, replacing the Bash search |

Type `cat ` and press Ctrl+T to pick a file. In a Git repository, `git switch ` followed by Ctrl+T offers the branches. Your choice is written on the line and does not run until you press Enter.

## Common problems

**It exits with "television had a problem and crashed" when you type.** The first revision of this package (`0.15.9-0~tepache1`) did this on computers with 3 processors or fewer. Check yours with `dpkg -s television` and upgrade the package with APT.

**The list or the preview shows `fd: command not found` or `bat: command not found`.** The channel uses the original names of those programs. Redefine it like the `files` channel above, with `fdfind` and `batcat`.

**Ctrl+R does not show what you just ran.** The channel reads `~/.bash_history`, and Bash usually writes there when the session ends. Run `history -a` to save it first.

**APT proposes removing `treeviewx`.** That package also installs a `tv` command, so you cannot have both.

## Next steps

- [The television documentation](https://alexpasmantier.github.io/television/), covering channels and settings.
- Run `tv list-channels` to see the available channels and `tv --help` for the options.
