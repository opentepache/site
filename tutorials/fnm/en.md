---
title: Switch Node.js versions per project with fnm
description: Install Node.js with fnm, keep several versions, switch automatically in each project folder and run a command with a chosen version.
packages: [fnm]
tested: {fnm: 1.39.0}
updated: 2026-12-28
---
Different projects often need different versions of Node.js, the program that runs JavaScript outside the browser. fnm installs as many as you need in your home folder and changes which one `node` points to, without `sudo` and without touching the system.

This guide is for people who develop with JavaScript or TypeScript. fnm downloads Node.js from nodejs.org, so you need a network connection.

## Set up your shell

fnm works by changing your `PATH`, so the shell has to load it. These lines install `libatomic1`, a system library that current Node.js needs and a minimal Debian may lack, add one line to `~/.bashrc` for new terminals and load it in this one:

```sh
sudo apt-get install -y libatomic1
echo 'eval "$(fnm env --use-on-cd --shell bash)"' >> ~/.bashrc
eval "$(fnm env --use-on-cd --shell bash)"
```

`--use-on-cd` makes fnm check for a version file every time you use `cd`. For Zsh, put the same line with `--shell zsh` in `~/.zshrc`. For Fish, put `fnm env --use-on-cd --shell fish | source` in `~/.config/fish/conf.d/fnm.fish`.

## Install the current LTS version

LTS means long-term support: the versions that receive fixes for longest, the usual choice for real work. `fnm list-remote --lts` lists them and `fnm install --lts` installs the newest. `npm`, the Node.js package manager, comes with it:

```sh
fnm list-remote --lts | tail -n 3
fnm install --lts
node --version
npm --version
```

```text
v26.14.0 (Lithium)
v26.15.0 (Lithium)
v26.15.1 (Lithium)
Installing Node v26.15.1 (x64)

v26.15.1
11.21.3
```

The first version you install becomes the default, the one new terminals use. The numbers you get may be newer.

## Keep several versions

A number such as `22` installs the latest release of that line. `fnm list` shows what you have, and `fnm use` switches only in the current terminal:

```sh
fnm install 22
fnm list
fnm use 22
node --version
```

```text
Installing Node v22.24.0 (x64)

* v22.24.0
* v26.15.1 lts-latest, default
* system
Using Node v22.24.0
v22.24.0
```

`system` stands for a Node.js installed by other means, if there is one. To change what new terminals get, run `fnm default 22`.

## Choose the version per folder

Save the number in a file called `.node-version` (or `.nvmrc`) at the root of the project, and fnm switches when you enter it:

```sh
mkdir -p ~/fnm-demo/app
echo 22 > ~/fnm-demo/app/.node-version
fnm use default
cd ~/fnm-demo/app
node --version
cd ~/fnm-demo
node --version
fnm use default
```

```text
Using Node for alias default
Using Node v22.24.0
v22.24.0
v22.24.0
Using Node for alias default
```

Note the second `v22.24.0`: leaving the folder does not switch back. The version stays until another version file or `fnm use` changes it.

If there is no version file, fnm reads the `engines.node` field of `package.json`. Commit the version file so that everyone on the project uses the same line.

## Run one command with another version

`fnm exec` runs a command with the version you name and leaves your terminal as it was. It is also the way to call Node.js from a script or a scheduled task, where `~/.bashrc` is not loaded:

```sh
fnm exec --using=22 node -e 'console.log(process.version)'
fnm current
```

```text
v22.24.0
v26.15.1
```

## Name and remove versions

An alias is a name of your own for a version, which you can use wherever a number goes. Each version takes a couple of hundred megabytes, so remove the ones you no longer use. `uninstall` deletes that version along with the global packages you installed in it:

```sh
fnm alias 22 legacy
fnm list
fnm unalias legacy
fnm uninstall 22
fnm list
```

```text
* v22.24.0 legacy
* v26.15.1 lts-latest, default
* system
Node version v22.24.0 was removed successfully
* v26.15.1 lts-latest, default
* system
```

## Common problems

**node complains about libatomic.so.1.** The message is `error while loading shared libraries: libatomic.so.1`. Install the library with `sudo apt-get install libatomic1`.

**node is not found in a new terminal.** Run `fnm current`. If it answers that `fnm env` was not applied, the `eval` line is missing from the file your shell reads. Otherwise it prints the active version.

**The version does not change in a subfolder.** By default fnm only looks for the version file in the folder you enter, so going straight to `app/src` skips the one in `app`. Add `--version-file-strategy=recursive` to the `fnm env` line to search the parent folders too. With it, fnm also goes back to the default version when you leave the project.

**A folder asks for a version you do not have.** When you enter it in a terminal, fnm asks whether to install it; answer `y`. You can also install it from inside the folder: with no number, `fnm install` and `fnm use` read the version file.

```sh
mkdir -p ~/fnm-demo/old && cd ~/fnm-demo/old
echo 20 > .nvmrc
fnm install
fnm use
node --version
```

Change back with `fnm use default`.

## Next steps

- [fnm README](https://github.com/Schniz/fnm), with the setup for each shell and the options.
- `fnm help` followed by a command shows its options, for example `fnm help env`.
