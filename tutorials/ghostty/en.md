---
title: Set up the Ghostty terminal and learn its shortcuts
description: Pick a theme and font in Ghostty, check your configuration, split the window into panes and fix the terminal warning over SSH.
packages: [ghostty]
tested: {ghostty: 1.4.0}
updated: 2026-12-28
---
Ghostty is a terminal emulator: the desktop program where your shell and commands run. It has tabs, panes and colour themes, and you configure it with a text file.

This guide is for you if you have just installed it on a machine with a graphical desktop. You will set it up your way, check the configuration before relying on it and move around with the keyboard. The window needs a graphical session; the query commands shown here work in any terminal.

## Open Ghostty

Find it in your desktop's application menu or start it from another terminal:

```sh norun
ghostty
```

To open it with a program already running, use `-e`. This example opens a window with `top`, the process monitor:

```sh norun
ghostty -e top
```

## Write your configuration

Ghostty reads `~/.config/ghostty/config.ghostty`. Each line is `key = value`. The command below creates the file only if it does not exist; if you already have one, add the lines by hand:

```sh
mkdir -p ~/.config/ghostty
[ -e ~/.config/ghostty/config.ghostty ] || cat > ~/.config/ghostty/config.ghostty <<'EOF'
theme = light:Catppuccin Latte,dark:Catppuccin Mocha
font-size = 13
window-padding-x = 8
keybind = ctrl+shift+h=new_split:left
EOF
ghostty +validate-config && echo "configuration is valid"
```

```text
configuration is valid
```

The theme has two names: Ghostty uses one or the other depending on whether the desktop is in light or dark mode. `window-padding-x` leaves a margin at the sides, and `keybind` adds a shortcut that opens a pane on the left.

To apply changes to an open window, press `Ctrl+Shift+,`. Some, such as the margin, only show in new terminals.

## Choose a theme and font

Commands that start with `+` look things up without opening windows. This one filters the bundled themes:

```sh
ghostty +list-themes | grep Catppuccin
```

```text
Catppuccin Frappe (resources)
Catppuccin Latte (resources)
Catppuccin Macchiato (resources)
Catppuccin Mocha (resources)
```

`(resources)` means they ship with Ghostty. Without `| grep`, in a terminal, `ghostty +list-themes` shows an interactive preview; `Esc` closes it. For the font, `ghostty +list-fonts` lists the ones it can use; put the name in the `font-family` key.

To learn what a key does before using it:

```sh
ghostty +explain-config window-padding-x | head -n 3
```

```text
Horizontal window padding. This applies padding between the terminal cells
and the left and right window borders. The value is in points, meaning that
it will be scaled appropriately for screen DPI.
```

## Catch mistakes before reloading

`+validate-config` can also check a separate file, which you name with `--config-file`. This one has two mistakes:

```sh
mkdir -p ~/ghostty-demo
printf 'font-size = big\nfont-famly = Mono\n' > ~/ghostty-demo/trial
ghostty +validate-config --config-file="$HOME/ghostty-demo/trial" || echo "there are errors"
```

```text
…/trial:1:font-size: invalid value "big"
…/trial:2:font-famly: unknown field
there are errors
```

## Use tabs and panes

These are default shortcuts on Linux:

| Key | What it does |
|---|---|
| `Ctrl+Shift+T` | Opens a tab |
| `Ctrl+Shift+W` | Closes the tab |
| `Alt+1` to `Alt+8` | Goes to that tab |
| `Ctrl+Shift+O` | Splits and opens a pane on the right |
| `Ctrl+Shift+E` | Splits and opens a pane below |
| `Ctrl+Alt+arrows` | Moves to the pane on that side |
| `Ctrl+Shift+Enter` | Zooms the current pane; again restores it |
| `Ctrl+Shift+F` | Searches the terminal text |
| `Ctrl+Shift+C` and `Ctrl+Shift+V` | Copy and paste |
| `Ctrl+Shift+P` | Opens the command palette |

A pane closes when you leave its shell with `exit`. `ghostty +list-keybinds` shows every active shortcut, yours included.

## Common problems

**Over SSH, tmux answers `missing or unsuitable terminal: xterm-ghostty`.** The server does not know Ghostty's terminal type. `ghostty +ssh` wraps `ssh`: the first time it copies the terminal description to the server, and if it cannot, it uses `xterm-256color`. The copy is saved in `~/.terminfo` on the server.

```sh norun
ghostty +ssh ana@example.com
```

**A change does not apply.** Reload with `Ctrl+Shift+,` and open a new tab. If you also have a file named `~/.config/ghostty/config`, Ghostty reads both, and `config.ghostty` wins when they set the same key.

**`+validate-config` says the theme is `not found`.** Names are case sensitive and include spaces as `+list-themes` shows them, without the final `(resources)`.

## Next steps

- [Ghostty documentation](https://ghostty.org/docs).
- [Configuration key reference](https://ghostty.org/docs/config/reference).
- [Ghostty and SSH](https://ghostty.org/docs/help/terminfo), about the terminal type on servers.
