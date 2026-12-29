---
title: Manage files in the terminal with yazi
description: Browse folders with previews, copy, rename and delete files, search by name or content, and keep your place when you quit yazi.
packages: [yazi]
tested: {yazi: 26.9.1}
updated: 2026-12-28
---
Yazi is a file manager that runs in the terminal. It shows three columns: the parent folder, the current one and a preview of whatever the cursor is on. You move with the keyboard and act on files without typing their paths.

This guide is for people who spend time in a terminal, on their own computer or over SSH, and want to see what they are moving or deleting. To search, yazi relies on two other programs, fd and ripgrep, which you add in the next section.

## Set up a sample folder

Install the two search programs with APT. `sudo` is needed because this installs system software:

```sh
sudo apt-get install -y fd-find ripgrep
```

Create a few files to practise on:

```sh
mkdir -p ~/yazi-demo/docs ~/yazi-demo/photos ~/yazi-demo/src
cd ~/yazi-demo
cat > README.md <<'EOF'
# Demo project
EOF
cat > docs/notes.txt <<'EOF'
meeting on Monday
EOF
cat > src/main.py <<'EOF'
print("hello")
EOF
find . -type f | sort
```

```text
./README.md
./docs/notes.txt
./src/main.py
```

## Move around

Start yazi in the sample folder:

```sh norun
yazi ~/yazi-demo
```

The bottom line shows the size, name and permissions of the current item.

| Key | What it does |
| --- | --- |
| Up and Down, or k and j | Move the cursor |
| Right or l | Enter the folder |
| Left or h | Go to the parent folder |
| J and K | Scroll the preview down and up |
| . | Show or hide hidden files |
| F1 or ~ | List all the keys |
| q | Quit |

## Stay in the last folder when you quit

A program cannot change the folder of the shell that started it. To get around that, yazi can write its last folder to a file, and a small shell function reads it. This adds the function, named `y`, to your Bash settings:

```sh
cat >> ~/.bashrc <<'EOF'
y() {
    local last dir
    last="$(mktemp)"
    command yazi "$@" --cwd-file="$last"
    IFS= read -r -d '' dir < "$last"
    [ -d "$dir" ] && builtin cd -- "$dir"
    command rm -f -- "$last"
}
EOF
source ~/.bashrc
```

Now start it with `y`. When you quit with `q`, your terminal stays in the folder you were looking at. When you quit with `Q`, it stays where it was.

```sh norun
y
```

Zsh takes the same function in `~/.zshrc`. Fish needs a different syntax, shown in the official documentation.

## Copy, rename and delete

Press `Space` on each file you want to mark. If nothing is marked, the action applies to the item under the cursor.

| Key | What it does |
| --- | --- |
| Space | Mark or unmark |
| y | Copy |
| x | Cut |
| p | Paste into the current folder |
| r | Rename |
| a | Create a file; a name ending in `/` creates a folder |
| d | Move to the trash, after confirming with `y` |
| D | Delete for good, after confirming |

`D` does not go through the trash, so check the list in the confirmation box first. To recover something you removed with `d`, press `g` and then `t` to open the trash, put the cursor on it, press `O` and choose `Restore selected files`. `H` takes you back to the folder you came from.

## Find files

There are two kinds of search. The first works on the list you are looking at. The second walks through the subfolders too.

| Key | What it does |
| --- | --- |
| f | Show only the names that match what you type |
| / | Jump to a matching name; `n` goes to the next one |
| s | Search by name in all subfolders |
| S | Search inside file contents |
| Esc | Leave the search or the filter |

In the sample folder, press `s`, type `main` and press `Enter`: `src/main.py` appears. With `S` and the word `meeting` you get `docs/notes.txt`.

## Open a file

`Enter` opens the file under the cursor. Text files open in the editor named by the `EDITOR` variable, or in `vi` if it is not set. To choose yours, set it in `~/.bashrc`, for example with `export EDITOR=nano`. When you close the editor you are back in yazi.

## Common problems

**Icons show up as boxes or odd symbols.** Yazi draws them with characters from a Nerd Font. Install one of those fonts on the computer where your terminal runs, and select it in the terminal settings.

**`s` or `S` do nothing.** Without fd and ripgrep, the search ends with no results and no message. Check that `fd-find` and `ripgrep` are installed, as in the setup section.

**Images are not previewed, or look coarse.** It depends on the terminal, which needs a way to draw images; the documentation lists the ones that work. Some previews also need extra programs, for example `ffmpeg` for videos and `poppler-utils` for PDF documents.

**A file you know is there does not show.** Its name probably starts with a dot. Press `.` to show hidden files.

## Next steps

- [Yazi documentation](https://yazi-rs.github.io/docs/quick-start), with the keys and the settings.
- [Terminals that show images](https://yazi-rs.github.io/docs/image-preview), and the settings tmux needs.
- [Source code and release notes](https://github.com/sxyazi/yazi).
