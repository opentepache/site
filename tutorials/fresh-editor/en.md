---
title: Edit in the terminal with Fresh and familiar keys
description: Open, search and replace, use several cursors, the file explorer and Python error marks with the Fresh terminal editor.
packages: [fresh-editor]
tested: {fresh-editor: 0.5.13}
updated: 2026-12-28
---
Fresh is a text editor for the terminal with shortcuts like those of a desktop editor: `Ctrl+S` saves, `Ctrl+Z` undoes and the mouse works. It has no modes, so what you type appears where the cursor is. This guide is for you if you want to edit files and code in a terminal without learning Vim commands.

One thing to know first. Unless you change it, Fresh checks daily for a new version and sends basic anonymous usage data, such as its version, your operating system and your terminal type. The setup below turns that off; updates reach you through APT.

## Set up the files and settings

Make a folder with two practice files:

```sh
mkdir -p ~/fresh-demo && cd ~/fresh-demo
cat > app.conf <<'EOF'
color = blue
size = 10
border = blue
EOF
cat > main.py <<'EOF'
def double(n):
    return n * 2


print(double(21))
print(total)
EOF
```

Then write the settings file. `check_for_updates` set to `false` turns off the check and the data sending. The `lsp` block asks for the Python server, covered further down, to start by itself. If you already have that file, the command leaves it alone; add the keys by hand:

```sh
mkdir -p ~/.config/fresh
[ -e ~/.config/fresh/config.json ] || cat > ~/.config/fresh/config.json <<'EOF'
{
  "check_for_updates": false,
  "lsp": {
    "python": { "command": "pylsp", "enabled": true, "auto_start": true }
  }
}
EOF
fresh --cmd config show | grep '"check_for_updates"'
```

```text
  "check_for_updates": false,
```

## Open, edit and save

```sh norun
fresh app.conf
```

Type straight away. These are the basic keys:

| Key | What it does |
|---|---|
| `Ctrl+S` | Saves |
| `Ctrl+Z` | Undoes |
| `Ctrl+O` | Opens a file |
| `Ctrl+G` | Goes to a line number |
| `F1` | Opens the manual |
| `Ctrl+Q` | Quits; with unsaved changes, asks what to do |

## Find commands and files

`Ctrl+P` opens the palette, a search box over the editor. It starts with `>`, which searches commands: type part of a name, such as `split` or `terminal`, and choose with the arrows and `Enter`.

If you delete the `>` with `Backspace`, the same box searches the files in the folder. Typing `main` is enough to open `main.py`. Many commands show their shortcut beside them.

Fresh takes its language from your system. The command names in this guide are the English ones.

## Replace and edit in several places

In `app.conf`, press `Ctrl+R`, type `blue`, press `Enter`, type `green` and press `Enter` again. Fresh changes both matches and says so in the bottom bar. `Ctrl+Z` undoes it.

To decide one by one, use `Ctrl+Alt+R`. At each match answer `y` to change it, `n` to skip it, `a` to change all that remain or `c` to cancel.

Multiple cursors let you type in several places at once. Put the cursor on `blue` and press `Ctrl+D` twice: the first press selects the word and the second adds the next one. What you type replaces both. `Esc` leaves a single cursor.

## Use the explorer, panes and terminal

Open a whole folder with a dot:

```sh norun
fresh .
```

| Key or palette command | What it does |
|---|---|
| `Ctrl+B` | Shows or hides the file explorer |
| `Ctrl+E` | Switches between the explorer and the text |
| `Split Horizontal` or `Split Vertical` | Splits the view in two |
| `Alt+]` | Moves to the next pane |
| `Open Terminal Below` | Opens a shell in a bottom pane |
| `Ctrl+Space` | Leaves the terminal so the editor keys work again |

## See Python errors while you edit

A language server is a program that analyses code and reports to the editor. Install the Python one and the checker that finds errors; `sudo` is needed because this is APT:

```sh
sudo apt-get install -y python3-pylsp python3-pyflakes
```

Open the practice file:

```sh norun
fresh main.py
```

After a few seconds the bottom bar shows `LSP (on)` and `E:1`, and line 6 has a mark: `total` is not defined.

| Key | What it does |
|---|---|
| `F8` | Jumps to the next error and shows its message |
| `F12` | Goes to the definition of the name under the cursor |
| `F2` | Renames it everywhere |

The settings from the setup start this server. For other languages, install their server and add a similar entry under `lsp`.

## Common problems

**Your settings have no effect.** If `config.json` has a syntax error, Fresh starts with its default values, including the version check and the data sending. `fresh --cmd config show` prints the values in use and `fresh --cmd config paths` the file it reads. Look for a missing comma or brace.

**The bar says `LSP (off)` or `LSP (error)`.** With `off`, the server was not started: check that your `config.json` has `auto_start` set to `true`. With `error`, it could not start: check that `python3-pylsp` is installed.

**`Ctrl+P` lists commands and you wanted a file.** Delete the `>` with `Backspace`.

**A plugin gets in the way.** `fresh --safe` starts without plugins and without `init.ts`, the file where you can add your own code. Your `config.json` still applies.

## Next steps

- [Fresh documentation](https://getfresh.dev/docs).
- [Source code and release notes](https://github.com/sinelaw/fresh).
