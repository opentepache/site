---
title: Work with panes, tabs and sessions in Zellij
description: Split your terminal, keep sessions running after you leave, describe a workspace in a layout file and control it from scripts.
packages: [zellij]
tested: {zellij: 0.46.2}
updated: 2026-12-28
---
Zellij divides one terminal into panes and tabs and keeps them in a session that goes on running when you leave. It shows the available keys at the bottom of the screen, so you do not have to memorise them first.

This guide is for people who keep several terminals open for one project, or work on a remote machine and do not want to lose what was running if the connection drops. No account is needed.

## Describe your workspace

Create a folder with a small log file:

```sh
mkdir -p ~/zellij-demo && cd ~/zellij-demo
echo 'service started' > app.log
```

A layout is a file that says which tabs and panes to open. This one has a tab with a shell next to a file listing, and another that follows the log:

```sh
cat > dev.kdl <<'EOF'
layout {
    default_tab_template {
        pane size=1 borderless=true {
            plugin location="zellij:tab-bar"
        }
        children
        pane size=1 borderless=true {
            plugin location="zellij:status-bar"
        }
    }
    tab name="code" focus=true {
        pane split_direction="vertical" {
            pane
            pane command="ls" {
                args "-l"
            }
        }
    }
    tab name="logs" {
        pane command="tail" {
            args "-f" "app.log"
        }
    }
}
EOF
```

A `pane` is one area of the screen; `command` and `args` say what runs in it. `split_direction="vertical"` puts the panes side by side. The `default_tab_template` block keeps the tab bar and the key bar in every tab; without it, a custom layout has neither.

## Start a session and enter it

`attach --create-background` creates a session without entering it, and `--default-layout` sets its layout. The pause lets the session finish starting before the next lines ask about it:

```sh
zellij attach --create-background dev options --default-layout ~/zellij-demo/dev.kdl
sleep 2
zellij list-sessions --short
zellij --session dev action query-tab-names
```

```text
dev
code
logs
```

The output shows the session and its two tabs. Now enter it:

```sh norun
zellij attach dev
```

The first time, a welcome window appears; Esc closes it. To start with a single empty pane instead of a layout, run `zellij`.

## Move around

| Keys | What they do |
|---|---|
| Ctrl-P, then `n` | New pane |
| Ctrl-P, then `x` | Close the current pane |
| Ctrl-P, then `f` | Show the current pane full screen, and back |
| Ctrl-P, then `w` | Show or hide floating panes, which sit on top of the others |
| Ctrl-T, then `n` | New tab |
| Ctrl-T, then `2` | Go to the second tab |
| Ctrl-O, then `d` | Detach: leave, with everything still running |
| Ctrl-G | Lock or unlock the Zellij keys |
| Ctrl-Q | Ask whether to detach or end the session |

Press the keys one after the other. After detaching, `zellij attach dev` takes you back.

## Run commands from outside

From any terminal you can act on a session with `--session`. `run` opens a new pane with a command and prints its identifier. `action dump-screen` prints what a pane shows:

```sh
zellij --session dev run --name hello -- echo hello
pane=$(zellij --session dev run -- cat app.log)
sleep 1
zellij --session dev action dump-screen --pane-id "$pane"
```

```text
terminal_3
service started
```

The first line is the identifier of the `hello` pane; the number may differ. The second is the content of the other new pane. `sleep` gives the command time to run. This is useful to send a long task to a session from a script and read its result later.

## Bring back a closed session

Zellij saves sessions once a minute; `save-session` does it now. `kill-session` stops the programs of a session, but keeps its description:

```sh
zellij --session dev action save-session
zellij kill-session dev
sleep 1
zellij list-sessions --no-formatting
```

```text
dev [Created …] (EXITED - attach to resurrect)
```

Attaching to it again, here in the background, rebuilds the tabs and panes:

```sh
zellij attach --create-background dev
sleep 1
zellij --session dev action query-tab-names
```

```text
code
logs
```

Programs do not continue where they were. A pane that had a command waits for you to press Enter before running it again.

To remove a session for good, delete it. `--force` also ends it if it is running, and there is no undo:

```sh
zellij delete-session --force dev
```

## Common problems

**A shortcut of your editor or shell opens a Zellij menu.** Press Ctrl-G to lock Zellij while you use that program. To have it locked from the start, this saves the `unlock-first` key preset in your configuration, `~/.config/zellij/config.kdl`. With it you press Ctrl-G first and then single letters, such as `p` and `n` for a new pane. The previous file stays next to it as `config.kdl.bak`:

```sh
zellij setup --keybinding-preset unlock-first
```

**The bars show strange symbols.** Your terminal font lacks them. Start Zellij with the plain interface:

```sh norun
zellij options --simplified-ui true
```

**It says the session already exists.** You passed `-s` with a name in use. Use `zellij attach` with that name, or see the names with `zellij list-sessions`.

**Selecting text with the mouse does not copy the way it used to.** Zellij handles the mouse. Hold Shift while you select to let the terminal do it.

## Next steps

- [Zellij documentation](https://zellij.dev/documentation/), including layouts and key bindings.
- [Source code and release notes](https://github.com/zellij-org/zellij).
