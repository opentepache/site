---
title: Organise coding agents with herdr
description: Split the terminal into panes, leave programs running when you exit and see which coding agent is waiting for your answer with herdr.
packages: [herdr]
tested: {herdr: 0.9.5}
updated: 2026-12-28
---
herdr splits a terminal into panes, tabs and workspaces, and keeps them running even if you close the window. It is meant for people who work with several coding agents at once: assistant programs that write code, which herdr recognises so it can show which one is working and which is waiting for an answer. The agents are not part of the package; you install and use them under their own terms.

By default, herdr contacts `herdr.dev` in the background to look for new versions and to update the rules it uses to detect agents. You turn that off below; the program is updated with APT.

## Set up the configuration

The command below creates the settings file only if it does not exist. If you already have one, add the two sections by hand. `[update]` turns off the background checks. `[ui.sidebar.agents]` makes the sidebar show each agent's state as a word next to its coloured dot:

```sh
mkdir -p ~/herdr-demo ~/.config/herdr && cd ~/herdr-demo
[ -e ~/.config/herdr/config.toml ] || cat > ~/.config/herdr/config.toml <<'EOF'
[update]
version_check = false
manifest_check = false

[ui.sidebar.agents]
rows = [["state_icon", "workspace"], ["agent", "state_text"]]
EOF
herdr config check
```

```text
config: ok
```

## Open herdr and split the screen

Go to your project folder and run:

```sh norun
herdr
```

The first time, a welcome screen appears: `Enter` continues and `Esc` closes the list of integrations that follows. Workspaces and agents stay on the left. You can use the mouse to pick a pane, drag its borders or open a menu with the right button.

With the keyboard, press the prefix `Ctrl+b` first, release it and then press the key:

| Key after `Ctrl+b` | What it does |
|---|---|
| `v` | Splits and opens a pane on the right |
| `-` | Splits and opens a pane below |
| `h` `j` `k` `l` | Moves to the pane on the left, below, above or right |
| `z` | Zooms the pane; again restores it |
| `x` | Closes the pane |
| `c` | Opens a tab; type a name or press `Enter` |
| `n` and `p` | Next and previous tab |
| `?` | Shows the shortcuts |
| `q` | Detaches without closing anything |

## Leave and come back without losing work

After `Ctrl+b` and `q`, or when you close the window, a background process keeps your programs going. Run `herdr` again and you find them where they were. To shut everything down, including the programs in the panes:

```sh norun
herdr server stop
```

When you start it again, herdr brings back the panes and their folders, but the programs that were running have ended.

## Keep an eye on the agents

Start your agent inside a pane, as you would in any terminal. The sidebar shows its state: `working`, `blocked` (waiting for your answer), `done` (finished, and you have not looked yet) or `idle`.

Some agents have an integration that lets herdr resume their conversation after its server restarts; for some it also reports their state. Installing it changes the agent's configuration. For example, for Claude Code:

```sh norun
herdr integration install claude
```

## Control herdr from another command

The same actions can be scripted. Here you use a separate session called `guide`, so the one you have open is not touched. `server` starts it with no screen:

```sh
herdr --session guide server > server.log 2>&1 &
sleep 2
herdr --session guide workspace create --cwd "$PWD" --label demo | grep -o '"pane_id":"[^"]*"'
```

```text
"pane_id":"w1:p1"
```

The pane is called `w1:p1`: workspace 1, pane 1. `pane run` runs a command in it, `wait-output` waits for a piece of text and `pane read` returns what is on screen:

```sh
herdr --session guide pane run w1:p1 'seq 3; echo ready'
herdr --session guide pane wait-output w1:p1 --match ready --timeout 5000 >/dev/null
herdr --session guide pane read w1:p1
echo
```

```text
$ seq 3; echo ready
1
2
3
ready
$
```

A program of your own can also declare its state. herdr forgets it when the pane goes back to the shell prompt, so here `sleep` stands in for the running program. The example marks the pane as blocked and then lists the agents:

```sh
herdr --session guide pane run w1:p1 'sleep 60'
sleep 1
herdr --session guide pane report-agent w1:p1 --source demo --agent my-script --state blocked
herdr --session guide agent list | grep -o '"agent":"[^"]*","agent_status":"[^"]*"'
```

```text
"agent":"my-script","agent_status":"blocked"
```

The full replies are JSON. When you finish, stop and delete the practice session:

```sh
herdr session stop guide
herdr session delete guide
```

```text
stopped session guide
deleted session guide
```

## Common problems

**`nested herdr is disabled by default`.** You ran `herdr` inside a herdr pane. There is no need: use the panes and tabs of the session you are already in.

**`Ctrl+b` clashes with another program, such as tmux.** Change the prefix with `prefix = "f12"`, or another key, in the `[keys]` section of `config.toml`. Then run `herdr server reload-config`.

**A setting has no effect.** `herdr config check` validates the file and shows any errors it finds.

## Next steps

- [herdr documentation](https://herdr.dev/tui/docs/).
- [Supported agents](https://herdr.dev/tui/docs/agents/).
- [Source code and release notes](https://github.com/herdrdev/herdr).
