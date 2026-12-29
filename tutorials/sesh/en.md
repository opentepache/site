---
title: Manage your tmux sessions by project with sesh
description: Open one tmux session per project, describe its windows in a file and jump between sessions with a picker inside tmux.
packages: [sesh]
tested: {sesh: 2.39.0}
updated: 2026-12-28
---
tmux keeps terminal sessions running even when you close the window, and each session can hold the work of one project. sesh creates those sessions from a folder or from a short description, and switches between them by name, so you do not have to remember tmux's own commands.

This guide is for people who work on several projects in the terminal. tmux is installed along with sesh, and no account is needed. By default sesh asks GitHub once a day whether there is a newer version. The setup below turns that off, since APT already handles updates.

## Set up two sample projects

```sh
mkdir -p ~/sesh-demo/website ~/sesh-demo/api
git -C ~/sesh-demo/website init -q -b main
echo 'export SESH_NO_UPDATE_NOTIFIER=1' >> ~/.bashrc
export SESH_NO_UPDATE_NOTIFIER=1
```

The last line applies the setting to the current terminal; the one added to `~/.bashrc` covers the new ones.

## Open a session for a folder

```sh norun
sesh connect ~/sesh-demo/website
```

This creates a session named after the folder, `website`, and puts you inside it. To leave without closing anything, press Ctrl-B, release, and then `d`. That is called detaching: programs keep running, and the same command takes you back.

With `--background`, sesh creates the session without entering it, which is handy in scripts. Running it again for an existing session does not create another one:

```sh
sesh connect --background ~/sesh-demo/website
sesh list --running
```

```text
website
website
```

The first line is the name sesh prints on connecting; the second is the list of running sessions.

## Describe a project once

A file, `~/.config/sesh/sesh.toml`, can give a project a name, a command to run when its session starts and extra windows. A window is like a tab inside the session.

```sh
mkdir -p ~/.config/sesh
cat >> ~/.config/sesh/sesh.toml <<'EOF'
[[session]]
name = "api"
path = "~/sesh-demo/api"
startup_command = "echo api ready"
windows = ["logs"]

[[window]]
name = "logs"
startup_script = "echo logs will appear here"
EOF
sesh list --config
```

```text
api
```

`[[session]]` defines a project and `[[window]]` a window that projects can list in `windows`. Now create the session by its name and ask tmux for its last window:

```sh
sesh connect --background api
tmux list-windows -t api -F '#{window_name}' | tail -n 1
```

```text
api
logs
```

The session has two windows. The first one runs `startup_command`, and the last one is `logs`, where `startup_script` runs. Both settings apply only when the session is created.

## See what you can open

`sesh list` joins running sessions, the ones in the file and the folders you have opened before. A project can be both running and configured, so `--hide-duplicates` shows each name once:

```sh
sesh list --hide-duplicates
```

```text
api
website
```

sesh ranks the folders by how often and how recently you connect to them, so the order of your list will change with use. If you use zoxide, sesh reads the folders it knows the first time; this brings them in again later:

```sh norun
sesh frecency import zoxide
```

## Switch from inside tmux

Add two key bindings to tmux, plus an option so that closing a session moves you to another one instead of leaving tmux:

```sh
cat >> ~/.tmux.conf <<'EOF'
bind-key K display-popup -h 80% -w 60% -E "sesh picker --hide-duplicates"
bind-key L run-shell "sesh last"
set-option -g detach-on-destroy off
EOF
tmux source-file ~/.tmux.conf
```

If `tmux source-file` says there is no server, the file will be read the next time tmux starts. Then enter a session:

```sh norun
sesh connect api
```

Press Ctrl-B, release it, and then one of these:

| Key | What it does |
|---|---|
| Ctrl-B, then `K` | Open the sesh picker in a floating box |
| Ctrl-B, then `L` | Go back to the session you were in before |
| Ctrl-B, then `d` | Detach and return to the normal terminal |

Inside the picker, type part of a name, move with the arrows and press Enter. Esc closes it.

## Close a session

`sesh kill` ends a session and every program running in it, so save your work first. The project stays in your file:

```sh
sesh kill api
sesh list --running
```

```text
website
```

The next `sesh connect api` creates it again and runs its startup commands.

## Common problems

**A change in `sesh.toml` has no effect.** The session already exists, and sesh only reads windows and commands when it creates one. Close it with `sesh kill` and connect again.

**A project appears twice in the list.** It is running and also in the file. Add `--hide-duplicates` to `sesh list` or `sesh picker`.

**The session of a subfolder has a longer name than expected.** Inside a Git repository, sesh names the session after the repository and the path within it, such as `website/src`.

## Next steps

- [sesh documentation](https://github.com/joshmedeski/sesh), with every option of the configuration file.
- [Release notes](https://github.com/joshmedeski/sesh/releases).
