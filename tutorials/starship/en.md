---
title: Set up a useful shell prompt with Starship
description: Turn on Starship in Bash, choose symbols your terminal can show, adjust what the prompt says and add your own information to it.
packages: [starship]
tested: {starship: 1.28.1}
updated: 2026-12-28
---
Starship draws the prompt, the text that appears before you type a command. It shows what matters in the current folder: the Git branch, whether there are uncommitted changes, the version of a project or how long the last command took. Parts that do not apply stay hidden.

This guide is for people who use Bash and want that information without writing their own prompt code. It needs Git for the sample project and no account.

## Turn it on

Create a small project and load Starship from `~/.bashrc`:

```sh
mkdir -p ~/starship-demo && cd ~/starship-demo
git init -q -b main
printf '{"name": "demo", "version": "1.2.3"}\n' > package.json
echo 'write the docs' > TODO.md
echo 'eval "$(starship init bash)"' >> ~/.bashrc
source ~/.bashrc
```

The prompt changes right away. In Zsh the line is `eval "$(starship init zsh)"`, and in Fish it is `starship init fish | source`.

## Use symbols your terminal can show

Some of the icons Starship draws by default only exist in a Nerd Font, a font with extra symbols. Without one you may see empty boxes. A preset is a ready-made configuration; this one uses plain text:

```sh
mkdir -p ~/.config
starship preset plain-text-symbols -o ~/.config/starship.toml
```

The file `~/.config/starship.toml` holds your configuration. If it already exists, Starship refuses to overwrite it unless you add `--force`, so keep a copy before doing that. `starship preset --list` shows the other presets. If you do use a Nerd Font, you can skip this step.

## Find out what each part means

`starship explain` describes every piece of the prompt in the folder where you are:

```sh
starship explain
```

```text
 Here's a breakdown of your prompt:
 starship-demo   -  The current working directory
 on git main     -  The active branch of the current Git repo
 [?]              -  Symbols representing the state of the current Git repo, filtered to your current directory
 is pkg v1.2.3   -  The package version of the current directory's project
 via nodejs      -  The currently installed version of NodeJS
 >               -  A character (usually an arrow) beside where the text is entered in your terminal
```

`[?]` means Git sees files it is not tracking yet. `nodejs` appears because of `package.json`; if Node.js is installed, its version is shown too. Your list may have more parts, depending on your system.

## Adjust what it shows

`starship config` changes one setting in the file. Each part of the prompt is called a module, and its settings are written as `module.option`:

```sh
starship config cmd_duration.min_time 1000
starship config directory.truncation_length 2
starship config add_newline false
```

The first line shows the duration of commands that take 1000 milliseconds (one second) or more, instead of two seconds. The second keeps only the last two folders of the path. The third removes the blank line before each prompt. `starship module` prints a single module, so you can check the result without waiting for a slow command:

```sh
mkdir -p a/b/c && cd a/b/c
starship module directory
echo
starship module cmd_duration --cmd-duration 1234
echo
cd ~/starship-demo
```

```text
b/c 
took 1s 
```

Inside a Git repository the path never goes above its top folder: there you see `starship-demo`, not `~/starship-demo`.

## Add your own information

A custom module runs a command and shows its output. This one counts the lines of `TODO.md` that are not empty, and only appears in folders that have that file:

```sh
cat >> ~/.config/starship.toml <<'EOF'

[custom.todo]
description = "Lines in TODO.md"
command = "grep -c . TODO.md"
detect_files = ["TODO.md"]
format = "[todo $output](bold yellow) "
EOF
starship module custom.todo
echo
```

```text
todo 1 
```

`command` is what runs, `detect_files` decides where, and `format` sets the text and colour. The command runs every time the prompt is drawn, so keep it quick and only add commands you trust.

## Hide what you do not need

To turn a module off, set its `disabled` option:

```sh
starship config package.disabled true
starship explain | grep pkg || echo 'the package module is hidden'
```

```text
the package module is hidden
```

If the prompt takes a while to appear, this shows how long each module needs:

```sh
starship timings
```

It lists the modules of the current folder with their time in milliseconds, so you know which one to turn off.

## Common problems

**The prompt has boxes or strange characters.** The terminal font lacks the icons. Apply the `plain-text-symbols` preset as above, or choose a Nerd Font in your terminal.

**Nothing changes after editing `~/.bashrc`.** Run `source ~/.bashrc` or open a new terminal. If a line further down sets `PROMPT_COMMAND`, the variable Bash uses to update the prompt, it replaces Starship's: move the Starship line to the end of the file.

**A warning says a command timed out.** Starship gives external commands 500 milliseconds. This raises the limit to one second:

```sh
starship config command_timeout 1000
```

## Next steps

- [Configuration reference](https://starship.rs/config/), with every module and its options.
- [Presets](https://starship.rs/presets/), with a picture of each one.
- [Source code and release notes](https://github.com/starship/starship).
