---
title: First steps with Neovim 0.13
description: Edit and save files, replace text, write your own init.lua and turn on a language server in Neovim without installing any plugin.
packages: [neovim]
tested: {neovim: 0.13.0}
updated: 2026-12-28
---
Neovim is a text editor for the terminal, based on Vim. You drive it with the keyboard, and it has modes: in normal mode keys are commands, and in insert mode they type text. This guide is for you if you have just installed it and want to work on configuration files and code.

By the end you can edit and save, replace text, keep your own settings and see the errors in a Python program while you edit it. That last part uses a language server, a separate program that analyses code, which you install with APT.

## Set up a practice folder

The `NVIM_APPNAME` variable tells Neovim which configuration folder to use. With it you can practise without touching whatever you already have in `~/.config/nvim`. It only applies to the terminal where you set it.

```sh
export NVIM_APPNAME=nvim-guide
mkdir -p ~/nvim-demo && cd ~/nvim-demo
cat > server.conf <<'EOF'
host = old.example.com
port = 8080
backup = old.example.com
EOF
```

## Open, type and save

Open a file, whether or not it exists:

```sh norun
nvim notes.txt
```

| Key | What it does |
|---|---|
| `i` | Enters insert mode |
| `Esc` | Returns to normal mode |
| `u` | Undoes the last change |
| `Ctrl+r` | Redoes |
| `/text` then `Enter` | Searches; `n` jumps to the next match |
| `:w` then `Enter` | Saves |
| `:q` then `Enter` | Quits |
| `:wq` then `Enter` | Saves and quits |

Inside Neovim, `:Tutor` opens an interactive lesson where you can practise moving around.

## Replace text across a file

The `:%s/old/new/g` command replaces text: `%` covers the whole file and `g` every match on each line. Add `c` at the end and Neovim asks before each change.

You can also run it from the shell without opening the editor screen. `--headless` starts with no interface and each `-c` runs one command. This overwrites the file:

```sh
nvim --headless server.conf -c '%s/old\.example\.com/new.example.com/g' -c 'wq'
echo
cat server.conf
```

```text
"server.conf" "server.conf" 3L, 60B written
host = new.example.com
port = 8080
backup = new.example.com
```

The dot has a `\` before it because in a search a plain dot means "any character".

## Keep your settings in init.lua

`init.lua` is the file Neovim reads when it starts. It is written in the Lua language. This one numbers the lines, ignores case in searches unless you type a capital, indents with 4 spaces, remembers undo history between sessions and saves with the space bar followed by `w`:

```sh
mkdir -p ~/.config/nvim-guide
cat > ~/.config/nvim-guide/init.lua <<'EOF'
vim.g.mapleader = ' '
vim.o.number = true
vim.o.ignorecase = true
vim.o.smartcase = true
vim.o.expandtab = true
vim.o.shiftwidth = 4
vim.o.undofile = true
vim.keymap.set('n', '<leader>w', '<cmd>write<cr>')
EOF
nvim --headless +'set number? shiftwidth? ignorecase?' +q
echo
```

```text
  number  shiftwidth=4  ignorecase
```

`+` is a short form of `-c`, and the `?` sign asks for the value of an option. `:help` followed by its name explains each one.

## Work with several files

| Key or command | What it does |
|---|---|
| `:e file` | Opens another file |
| `:ls` | Lists the open files, each with a number |
| `:b 2` | Switches to file number 2 |
| `:vsplit file` | Opens it in a window beside this one |
| `Ctrl+w` then `w` | Moves to the next window |
| `:terminal` | Opens a shell inside the editor |
| `Ctrl+\` then `Ctrl+n` | Leaves terminal mode |

## Turn on a language server

Neovim already knows how to talk to language servers; you tell it which one to run and for which files. Install the Python server and the checker that finds errors, using `sudo` because this is APT:

```sh
sudo apt-get install -y python3-pylsp python3-pyflakes
```

Add its configuration to the end of `init.lua`. `cmd` is the program, `filetypes` the files it serves and `root_markers` the names that mark the top folder of a project. The first line shows each error next to its line:

```sh
cat >> ~/.config/nvim-guide/init.lua <<'EOF'
vim.diagnostic.config({ virtual_text = true })
vim.lsp.config('pylsp', {
  cmd = { 'pylsp' },
  filetypes = { 'python' },
  root_markers = { 'pyproject.toml', '.git' },
})
vim.lsp.enable('pylsp')
EOF
printf 'def double(n):\n    return n * 2\n\n\nprint(double(21))\nprint(total)\n' > main.py
```

When you open `main.py` you see the warning beside line 6. To check it from the shell, this command waits up to 20 seconds for the analysis and prints it:

```sh
nvim --headless main.py +'lua vim.wait(20000, function() return #vim.diagnostic.get(0) > 0 end) for _, d in ipairs(vim.diagnostic.get(0)) do print(d.lnum + 1, d.message) end' +q
echo
```

```text
6 undefined name 'total'
```

| Key | What it does |
|---|---|
| `]d` and `[d` | Jumps to the next or previous diagnostic |
| `K` | Shows documentation for what is under the cursor |
| `Ctrl+]` | Goes to the definition |
| `grr` | Lists references |
| `grn` | Renames it everywhere |

When you want these settings every day, copy them to the usual folder. `-n` avoids overwriting an `init.lua` that already exists:

```sh
mkdir -p ~/.config/nvim
cp -n ~/.config/nvim-guide/init.lua ~/.config/nvim/
unset NVIM_APPNAME
```

## Common problems

**`E37: No write since last change` when quitting.** You have unsaved changes. Use `:wq` to save them or `:q!` to discard them.

**You cannot paste into another program what you copied.** Plain `y` copies only inside Neovim; `"+y` copies the selection to the system clipboard. For that Neovim uses an external tool, and without one it depends on whether your terminal lets programs write to the clipboard. `:checkhealth vim.provider` tells you which tool it found. If there is none, use APT to install `wl-clipboard` on a Wayland desktop or `xclip` on X11.

**No diagnostics appear.** Run `:checkhealth vim.lsp` with the file open. It shows which servers are enabled and whether any of them attached.

**Your settings do not apply.** Check `echo $NVIM_APPNAME`. If it has a value, Neovim reads `~/.config/` followed by that name, not `~/.config/nvim`.

## Next steps

- [Neovim documentation](https://neovim.io/doc/), the same text that `:help` opens.
- [Lua guide for Neovim](https://neovim.io/doc/user/lua-guide/), to extend your `init.lua`.
