---
title: Manage files in panels with superfile
description: Open several folders side by side in the terminal, then copy, rename, compress and delete files, with a preview of the selected one.
packages: [superfile]
tested: {superfile: 1.6.1}
updated: 2026-12-28
---
superfile is a file manager for the terminal. It splits the screen into a sidebar with shortcuts, one or more file panels, a preview of the selected file and, at the bottom, the running tasks, the file details and the clipboard. It suits people who move files between folders and want to see both at once. The program is started with `spf`.

By default, when you quit, superfile asks GitHub, at most once a day, whether there is a newer version. The setup below turns that off, since APT already handles your updates.

## Set up

These commands create a settings file that disables the version check. If you already have one, it is left as it is, and you can edit the `auto_check_update` line yourself. The second line tells superfile to use its defaults for everything else; without it, an error about missing fields appears when you quit.

```sh
mkdir -p ~/.config/superfile
[ -f ~/.config/superfile/config.toml ] || cat > ~/.config/superfile/config.toml <<'EOF'
auto_check_update = false
ignore_missing_fields = true
EOF
```

Then create a folder to practise on:

```sh
mkdir -p ~/spf-demo/docs ~/spf-demo/backup
cd ~/spf-demo
cat > docs/plan.txt <<'EOF'
Week 1: collect the files
EOF
cat > todo.txt <<'EOF'
- sort the photos
EOF
find . -type f | sort
```

```text
./docs/plan.txt
./todo.txt
```

## Move around

Open superfile in the current folder. The first time, it shows a welcome message that closes when you press a key.

```sh norun
spf
```

| Key | What it does |
| --- | --- |
| Up and Down, or k and j | Move the cursor |
| Enter or l | Enter the folder |
| h or Backspace | Go to the parent folder |
| / | Search by name in the current folder; `Enter` ends the typing |
| . | Show or hide hidden files |
| ? | List the keys |
| q or Esc | Quit |

## Copy between two folders

Press `N` (capital) to open a second panel on the same folder, and `Tab` to jump between panels. In one of them, enter `backup`. Go back to the other, put the cursor on `todo.txt`, press `Ctrl+C`, switch panels again and press `Ctrl+V`. The clipboard box at the bottom shows what you copied.

| Key | What it does |
| --- | --- |
| N | New panel in the current folder |
| Tab | Go to the next panel |
| w | Close the panel |
| Ctrl+C | Copy |
| Ctrl+X | Cut |
| Ctrl+V | Paste |

## Create, rename and delete

| Key | What it does |
| --- | --- |
| Ctrl+N | Create a file; a name ending in `/` creates a folder |
| Ctrl+R | Rename |
| Ctrl+D | Move to the trash, after confirming with `Enter` |
| D | Delete for good |
| e | Open the file in your editor |

Deleting with `D` cannot be undone. Read the confirmation box before pressing `Enter`. With `e`, superfile uses the editor set in the `EDITOR` variable, or `nano` if there is none.

## Select several files and compress them

Press `v` to enter selection mode. `J` and `K` (capitals) mark files while moving down and up, and `A` marks all of them. Copy, cut and delete then act on everything marked. Press `Ctrl+A` to compress the selection into a ZIP archive, and `v` again to leave the mode. To extract an archive, put the cursor on it and press `Ctrl+E`.

## Stay in the last folder when you quit

A program cannot change the folder of your shell. This Bash function takes care of it: superfile notes down the folder where you were, and the function moves there. It only happens when you quit with `Q` (capital).

```sh
cat >> ~/.bashrc <<'EOF'
spf() {
    local last
    command spf "$@"
    last="$(command spf path-list --lastdir-file)"
    if [ -f "$last" ]; then
        . "$last"
        rm -f -- "$last"
    fi
}
EOF
source ~/.bashrc
```

The same function works in Zsh. For Fish, see the official documentation.

## Common problems

**Icons appear as boxes.** They come from a Nerd Font. Install one on the computer where your terminal runs, or add `nerdfont = false` to the settings file.

**`Ctrl+V` types text instead of pasting files.** Some terminals keep that key for their own clipboard. `Ctrl+W` also pastes in superfile.

**You want different keys.** They are listed in `hotkeys.toml`, which you can edit. To see where it and the other files are, run:

```sh
spf path-list
```

## Next steps

- [superfile tutorial](https://superfile.dev/getting-started/tutorial/), with the rest of the features.
- [Source code and release notes](https://github.com/yorukot/superfile).
