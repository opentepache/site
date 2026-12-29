---
title: Jump between folders with zoxide
description: Go to the folders you use most by typing part of their name, pick among several matches and control what zoxide remembers.
packages: [zoxide]
tested: {zoxide: 0.11.0}
updated: 2026-12-28
---
If you work in the terminal, you probably type the same long paths after `cd` many times a day. zoxide notes which folders you visit, and then takes you to one of them when you type part of its name with the command `z`.

It keeps that list in a file on your computer and ranks each folder by how often and how recently you were there. This guide uses Bash.

## Turn it on

zoxide does nothing until your shell loads it. Add this line at the end of `~/.bashrc` and reload the file:

```sh
echo 'eval "$(zoxide init bash)"' >> ~/.bashrc
source ~/.bashrc
```

In Zsh, the line is `eval "$(zoxide init zsh)"`, in `~/.zshrc`. In Fish, it is `zoxide init fish | source`, in `~/.config/fish/config.fish`.

## Teach it your folders

The list starts empty. It fills up as you move around with `cd` or `z`. Create some folders and visit them:

```sh
mkdir -p ~/zoxide-demo/work/api/tests ~/zoxide-demo/work/web ~/zoxide-demo/old/api
cd ~/zoxide-demo/old/api
cd ~/zoxide-demo/work/api
cd ~/zoxide-demo/work/web
cd ~/zoxide-demo/work/api
cd
```

## Jump with a few letters

Now `z` followed by a word goes to the best folder whose path ends in a name that contains it. There are two folders called `api`, and the one you visited more often wins. To reach the other one, add a word from its path, in the order they appear. `z -` returns to the previous folder.

```sh
z api
pwd
z web
pwd
z old api
pwd
z -
pwd
cd
```

```text
/home/ana/zoxide-demo/work/api
/home/ana/zoxide-demo/work/web
/home/ana/zoxide-demo/old/api
/home/ana/zoxide-demo/work/web
```

Your user name replaces `ana` in the paths. Upper and lower case make no difference. `z` also accepts an ordinary path, so you can use it wherever you would type `cd`.

## See what it remembers

`zoxide query` shows the list without moving you. `--list` prints every match and `--score` adds the number used to order them:

```sh
zoxide query --list --score
zoxide query --list api
```

```text
  12.0 /home/ana/zoxide-demo/work/api
  12.0 /home/ana/zoxide-demo/work/web
   8.0 /home/ana/zoxide-demo/old/api
/home/ana/zoxide-demo/work/api
/home/ana/zoxide-demo/old/api
```

`zoxide remove` takes a folder off the list. The folder itself is not touched:

```sh
zoxide remove ~/zoxide-demo/old/api
zoxide query --list api
```

```text
/home/ana/zoxide-demo/work/api
```

## Choose among several matches

`zi` opens the matches in fzf, a program that filters a list while you type. APT installs it along with zoxide unless you have turned off recommended packages.

```sh norun
zi api
```

| Key | What it does |
| --- | --- |
| Up and Down | Move through the list |
| Enter | Go to the highlighted folder |
| Esc | Leave without moving |

You can also type `z api`, then a space, and press `Tab` to choose from the same kind of list. In Bash this needs version 4.4 or later.

## Adjust what gets saved

Two variables are useful. With `_ZO_ECHO=1`, `z` prints the folder before going there. `_ZO_EXCLUDE_DIRS` is a list of patterns, separated by `:`, for folders that must not be recorded. Its default value is your home folder, so keep it in the list. zoxide reads these settings when it is loaded, which is why `~/.bashrc` is read again after setting them.

```sh
export _ZO_ECHO=1
export _ZO_EXCLUDE_DIRS="$HOME:$HOME/zoxide-demo/private/*"
source ~/.bashrc
mkdir -p ~/zoxide-demo/private/keys
cd ~/zoxide-demo/private/keys
cd
z web
zoxide query --list keys
cd
unset _ZO_ECHO
source ~/.bashrc
```

```text
/home/ana/zoxide-demo/work/web
```

The last search prints nothing, because that folder was not saved. The two final lines turn the printing off again. To keep these settings, write the two `export` lines in `~/.bashrc` above the line that loads zoxide.

If you prefer `cd` itself to work this way, change that line to `eval "$(zoxide init bash --cmd cd)"`. The commands are then `cd` and `cdi`.

## Common problems

**`z` answers that there is no match.** zoxide only knows folders you have visited since you turned it on. Also, the last word you type has to be found in the last part of the path. In the example, `work` alone matches nothing, while `work /` finds a folder inside `work`:

```sh
z work
z work /
pwd
```

```text
zoxide: no match found
/home/ana/zoxide-demo/work/web
```

**`z` does not exist as a command.** The `eval` line is missing, or you have not reloaded the settings. Open a new terminal or run `source ~/.bashrc`.

**zoxide prints a warning about its configuration.** Something that changes your prompt is loaded after it. Move the `eval` line to the end of `~/.bashrc`.

## Next steps

- [zoxide documentation](https://github.com/ajeetdsouza/zoxide#readme), with the options for each shell and how to import the history of similar tools.
- [How matching and ranking work](https://github.com/ajeetdsouza/zoxide/wiki/Algorithm).
