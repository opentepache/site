---
title: Find files, commands and branches with fzf
description: Use fzf to pick from any list by typing a few letters, add its Bash key bindings, preview files and build it into your own commands.
packages: [fzf]
tested: {fzf: 0.77.0}
updated: 2026-12-28
---
fzf is a fuzzy finder: you give it a list, type a few letters, and it keeps the lines that match, even when the letters are not next to each other. Whatever you choose is printed, so another command can use it. The list can be files, old commands, Git branches or any other text with one item per line.

This guide is for people who work in the terminal and want to stop typing long paths or searching their history line by line. One of the examples also uses Git.

## Set up a sample folder and the key bindings

Create a small project to practise on:

```sh
mkdir -p ~/fzf-demo && cd ~/fzf-demo
mkdir -p src docs logs
printf 'package main\n' > src/server.go
printf 'package main\n' > src/server_test.go
printf 'package main\n' > src/client.go
printf '# Install\n\nSteps to install the service.\n' > docs/install.md
printf '# Deploy\n\nSteps to deploy it.\n' > docs/deploy.md
echo started > logs/server.log
```

fzf can also add key bindings and completion to your shell. For Bash, add one line to `~/.bashrc` and load the file again:

```sh
echo 'eval "$(fzf --bash)"' >> ~/.bashrc
source ~/.bashrc
```

In Zsh the line is `source <(fzf --zsh)`, and in Fish it is `fzf --fish | source`.

## Pick an item from a list

Send any list to fzf through a pipe:

```sh norun
find . -type f | fzf
```

The finder opens. Type `install` and the list shrinks to `./docs/install.md`. Press Enter and that path is printed in the terminal.

| Key | What it does |
|---|---|
| Up, Down | Move through the list |
| Enter | Accept the highlighted line |
| Esc | Leave without choosing |

If you run plain `fzf` with nothing piped into it, it lists the files under the current folder.

## Narrow the search

The text you type follows a small syntax. A space joins conditions, and all of them must be met.

| You type | It keeps lines that |
|---|---|
| `sgo` | contain those letters in that order |
| `'server` | contain `server` exactly |
| `^./src` | start with `./src` |
| `.go$` | end with `.go` |
| `!test` | do not contain `test` |
| `md$ \| log$` | end with `md` or with `log` |

You can try an expression without opening the finder. `--filter` prints the matching lines, best match first, and exits. `sort` here only gives the list a fixed order.

```sh
find . -type f | sort | fzf --filter 'server !test'
```

```text
./src/server.go
./logs/server.log
```

```sh
find . -type f | sort | fzf --filter '^./src .go$'
```

```text
./src/client.go
./src/server.go
./src/server_test.go
```

## Use the shell key bindings

With the line in `~/.bashrc`, these work at the prompt:

| Key | What it does |
|---|---|
| Ctrl-T | Choose files or folders and paste their paths on the command line |
| Ctrl-R | Search your command history and put the chosen command on the line |
| Alt-C | Choose a folder and change into it |
| `**` then Tab | Complete a path with fzf, for example `cat docs/**` |

In the Ctrl-T list, Tab marks several items before you press Enter. Nothing runs when you choose from Ctrl-R: you can still edit the command.

## See the content before choosing

`--preview` runs a command for the highlighted line and shows its output next to the list. fzf replaces `{}` with that line. This shows the first 20 lines of each file:

```sh norun
find . -type f | fzf --preview 'head -n 20 {}'
```

To get the same preview every time you press Ctrl-T, set the `FZF_CTRL_T_OPTS` variable. Folders in the list show an error from `head` there, because it only reads files. Add the line to `~/.bashrc` to keep it.

```sh
export FZF_CTRL_T_OPTS="--preview 'head -n 20 {}'"
```

## Put fzf inside your own commands

Because fzf prints what you choose, `$( )` can hand it to another command. To see it with Git branches, make a repository with two of them:

```sh
git init -q -b main
git -c user.name=Ana -c user.email=ana@example.com commit -q --allow-empty -m start
git branch fix-login
git branch --format='%(refname:short)'
```

```text
fix-login
main
```

This switches to the branch you pick:

```sh norun
git switch "$(git branch --format='%(refname:short)' | fzf)"
```

With `-m` you can mark several lines with Tab. Here `xargs` receives them and counts the lines of each file; `-d '\n'` treats each line as one name, even if it has spaces.

```sh norun
find docs -type f | fzf -m | xargs -d '\n' wc -l
```

## Common problems

**Ctrl-T or Alt-C do not open the finder.** The shell integration is not loaded in that terminal. Check that the line is in `~/.bashrc` and open a new terminal. Some terminals do not send Alt as a modifier; pressing Esc and then `c` does the same as Alt-C.

**Files inside some folders are missing.** When fzf builds the list itself, it skips `.git` and `node_modules`. The `--walker-skip` option replaces that list with your own folder names, separated by commas.

**A script carries on after you press Esc.** Leaving without a choice prints nothing and returns status 130. In a script, check it before using the result:

```sh norun
file=$(fzf) || exit
```

## Next steps

- [fzf documentation](https://junegunn.github.io/fzf/), with the search syntax, options and recipes.
- [Source code and release notes](https://github.com/junegunn/fzf).
