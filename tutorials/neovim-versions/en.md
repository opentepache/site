---
title: Keep several Neovim versions with bob
description: Install, switch and try Neovim versions with bob, pin the one a project uses and go back to the previous one when something breaks.
packages: [bob]
tested: {bob: 4.3.0}
updated: 2026-12-28
---
bob is a version manager for Neovim. It downloads the versions you ask for from the project's official GitHub releases, keeps them in your home folder and lets you choose which one answers the `nvim` command. It does not need `sudo` for that.

This guide is for you if you want to try a new version without losing the one that works, or keep the same version on several machines. You need an internet connection. You do not need the Neovim package installed, and if you have it, it stays where it is.

## Set up the shell

bob puts its own `nvim` in `~/.local/share/bob/nvim-bin`. That folder has to come before the system ones in the `PATH` variable. Here you add it to `~/.bashrc` yourself and tell bob not to try. If your `config.toml` already has the `add_neovim_binary_to_path` key, edit it instead of adding it:

```sh
mkdir -p ~/.config/bob
echo 'add_neovim_binary_to_path = false' >> ~/.config/bob/config.toml
echo 'export PATH="$HOME/.local/share/bob/nvim-bin:$PATH"' >> ~/.bashrc
export PATH="$HOME/.local/share/bob/nvim-bin:$PATH"
```

In Zsh the line is the same and goes in `~/.zshrc`. In Fish use `fish_add_path ~/.local/share/bob/nvim-bin`.

## Install and use the stable version

`bob use` switches to the version you name and downloads it if needed. `stable` means the latest one released as stable:

```sh
bob use stable
nvim --version | head -n 1
```

```text
NVIM v0.13.0
```

bob also prints several lines with timestamps and download progress. The number you see depends on the day you run it.

## Switch to a specific version

`bob list-remote` lists what can be downloaded. The list is long, so this filter keeps only the 0.12 and 0.13 series:

```sh
bob list-remote | grep -E 'v0\.1[23]\.'
bob use 0.12.7
nvim --version | head -n 1
bob list
```

```text
v0.13.0 (stable)
v0.12.7
v0.12.6
…
NVIM v0.12.7
…
│  v0.13.0  │  Installed  │
│  v0.12.7  │  Used       │
…
```

`Used` marks the one that answers to `nvim`. The others stay on disk, and going back to them downloads nothing.

## Run another version without switching

`bob run` starts an installed version once. Whatever you type after the number is passed to Neovim:

```sh
bob run 0.13.0 --version | head -n 1
nvim --version | head -n 1
```

```text
NVIM v0.13.0
NVIM v0.12.7
```

Every version reads the same configuration from `~/.config/nvim`. A new option can cause errors in an older version.

## Pin the version with a file

bob can read the number from a file, which you can keep next to your configuration and take to another machine. You name it with the `version_sync_file_location` key, which needs a full path:

```sh
mkdir -p ~/bob-demo
echo "version_sync_file_location = \"$HOME/bob-demo/nvim-version\"" >> ~/.config/bob/config.toml
echo '0.13.0' > ~/bob-demo/nvim-version
bob sync
nvim --version | head -n 1
```

```text
NVIM v0.13.0
```

`bob sync` installs the version in the file and puts it in use. From now on, every `bob use` also writes to it. For real use, choose a folder you will keep: if it goes missing, `bob use` ends with an error.

```sh
bob use 0.12.7
cat ~/bob-demo/nvim-version
echo
```

```text
v0.12.7
```

## Try the development version

`nightly` is the most recent build of the code under development. It can break, so try it with `bob run` before you adopt it:

```sh
bob install nightly
bob run nightly --version | head -n 1
```

```text
NVIM v0.14.0-dev-…
```

To free space, `bob uninstall` deletes a version you no longer use. Switch to the one you want to keep first:

```sh
bob use 0.13.0
bob uninstall 0.12.7
bob list
```

```text
…
│  nightly  │  Installed  │
│  v0.13.0  │  Used       │
…
```

To remove everything, `bob erase` deletes all the downloaded versions and bob's `nvim`, without asking first. Then remove the `PATH` line from `~/.bashrc`.

## Common problems

**`nvim` opens a different version from the one you chose.** `command -v nvim` should show a path inside `.local/share/bob`. If it shows `/usr/bin/nvim`, bob's folder is not in `PATH` or comes after `/usr/bin`. Open a new terminal or check `~/.bashrc`.

**`Failed to exec neovim` after deleting a version.** You uninstalled the one in use and bob still points to it. Pick another from `bob list`, with `bob use` and its number.

**bob rejects the version number.** Write all three numbers, `0.12.7` and not `0.12`, and pick one that `bob list-remote` shows.

**`GitHub API rate limit reached`.** GitHub limits how many requests per hour it answers without an account, and everyone behind the same internet connection shares that limit. Wait an hour. Meanwhile, `bob run` still starts the versions you have installed.

## Next steps

- [bob documentation](https://github.com/MordechaiHadad/bob), with every configuration key.
- [Neovim releases](https://github.com/neovim/neovim/releases), to read what changes in each version.
