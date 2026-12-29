---
title: Set environment variables per project with direnv
description: Load variables, a .env file or a Python virtual environment when you enter a project folder, and unload them when you leave.
packages: [direnv]
tested: {direnv: 2.38.2}
updated: 2026-12-28
---
Each project tends to need its own environment variables: a port, a database host, a folder with scripts. Exporting them by hand is easy to forget, and putting them all in `~/.bashrc` mixes one project with another. direnv loads the variables written in a file called `.envrc` when you enter a folder, and removes them when you leave.

This guide is for people who switch between projects in a terminal. The Python section also installs the `python3-venv` package with APT.

## Connect direnv to your shell

direnv needs a hook: a line that makes the shell call it before showing each prompt. The first command adds it to `~/.bashrc` for future sessions, and the second turns it on in the current one:

```sh
echo 'eval "$(direnv hook bash)"' >> ~/.bashrc
eval "$(direnv hook bash)"
```

With Zsh, the line is `eval "$(direnv hook zsh)"` in `~/.zshrc`. With Fish, it is `direnv hook fish | source` in `~/.config/fish/config.fish`. Put it after other tools that change the prompt.

## Load variables when you enter a folder

Create a project folder and write an `.envrc` file in it:

```sh
mkdir -p ~/direnv-demo/api && cd ~/direnv-demo/api
echo 'export APP_ENV=development' > .envrc
```

direnv does not load it yet. It answers with a warning:

```text
direnv: error /home/ana/direnv-demo/api/.envrc is blocked. Run `direnv allow` to approve its content
```

An `.envrc` file is shell code that runs on your computer. That is why direnv waits for you to approve each file. Read it first, above all if it came with someone else's project. Then approve it:

```sh
direnv allow
echo "APP_ENV is $APP_ENV"
```

```text
direnv: loading ~/direnv-demo/api/.envrc
direnv: export +APP_ENV
APP_ENV is development
```

The `+` sign marks a variable that was added. Now leave the folder and come back:

```sh
cd ..
echo "APP_ENV is $APP_ENV"
cd api
```

```text
direnv: unloading
APP_ENV is
direnv: loading ~/direnv-demo/api/.envrc
direnv: export +APP_ENV
```

## Approve a file again after a change

The approval covers the exact content of the file. If anything changes, direnv blocks it again until you review it. The `sleep 1` below waits one second: direnv compares modification times in whole seconds, and a change made in the same second as the last load can go unnoticed. When you edit by hand you do not need it.

```sh
sleep 1
echo 'export APP_PORT=8080' >> .envrc
```

The warning appears again. Look at the file and approve it:

```sh
cat .envrc
direnv allow
echo "port $APP_PORT"
```

```text
export APP_ENV=development
export APP_PORT=8080
direnv: loading ~/direnv-demo/api/.envrc
direnv: export +APP_ENV +APP_PORT
port 8080
```

The `direnv edit .` command opens the file in your editor and approves the changes when you save and close it.

## Reuse a .env file and add your scripts

Many projects already keep their settings in a `.env` file, with one `NAME=value` per line. The `dotenv` instruction inside `.envrc` loads it:

```sh
mkdir -p ~/direnv-demo/web && cd ~/direnv-demo/web
printf 'DB_HOST=db.example.com\nDB_NAME=shop\n' > .env
echo 'dotenv' > .envrc
direnv allow
echo "$DB_NAME on $DB_HOST"
```

```text
…
shop on db.example.com
```

direnv asks for approval of `.envrc`, not of `.env`: if the `.env` file changes, the new values load without asking. If it holds passwords, keep it out of version control.

`PATH_add` puts a project folder at the front of `PATH`, the list of places where the shell looks for programs. Your scripts can then be run by name, only while you are inside the project:

```sh
mkdir -p ~/direnv-demo/tools/bin && cd ~/direnv-demo/tools
printf '#!/bin/sh\necho "hello from this project"\n' > bin/hello
chmod +x bin/hello
echo 'PATH_add bin' > .envrc
direnv allow
hello
```

```text
…
hello from this project
```

## Use a Python virtual environment

A virtual environment keeps the Python libraries of one project apart from the rest of the system. `layout python3` creates it the first time and activates it every time you enter the folder. Debian and Ubuntu ship the module it needs separately, so install it first:

```sh
sudo apt-get install -y python3-venv
mkdir -p ~/direnv-demo/py && cd ~/direnv-demo/py
echo 'layout python3' > .envrc
direnv allow
echo "${VIRTUAL_ENV#$PWD/}"
```

```text
…
.direnv/python-3.13
```

The last command prints where the environment is: a `.direnv` folder inside the project. Leave that folder out of version control. The number in its name follows the Python version of your system.

## Inherit from a parent folder

direnv loads only the closest `.envrc`. To keep the variables of a parent folder and change some of them, start the file with `source_up`:

```sh
mkdir -p ~/direnv-demo/api/tests && cd ~/direnv-demo/api/tests
printf 'source_up\nexport APP_ENV=test\n' > .envrc
direnv allow
echo "$APP_ENV on port $APP_PORT"
```

```text
…
test on port 8080
```

direnv does not check whether the parent file is approved when it is loaded this way, so read that one too before you run `direnv allow`.

To take back the approval of the current folder, use `direnv deny`. Its variables are removed:

```sh
direnv deny
echo "APP_ENV is $APP_ENV"
```

```text
APP_ENV is
```

## Common problems

**Nothing happens when you enter the folder.** The hook is missing in this session. In Bash, this shows whether it is there:

```sh
echo "$PROMPT_COMMAND"
```

```text
_direnv_hook
```

The answer can include other entries. If `_direnv_hook` is not among them, repeat the first section.

**A variable does not show up.** In `.envrc`, write `export NAME=value`. Without `export`, the variable stays inside direnv.

**An alias or a shell function does not reach your terminal.** direnv only carries environment variables. Put the command in a script and add its folder with `PATH_add`.

## Next steps

- [direnv documentation](https://direnv.net/), with the hook for each shell.
- [Standard library reference](https://direnv.net/man/direnv-stdlib.1.html), with the other instructions you can use in `.envrc`. The same text is in `man direnv-stdlib`.
