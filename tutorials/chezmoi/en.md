---
title: Manage your dotfiles with chezmoi
description: Keep your configuration files in one Git folder, review every change before applying it, and reuse them on several computers.
packages: [chezmoi]
tested: {chezmoi: 2.75.0}
updated: 2026-12-28
---
Dotfiles are the configuration files in your home directory, such as `.gitconfig` or `.bashrc`. chezmoi keeps a copy of the ones you choose in a separate folder, called the source directory, which is a Git repository. You edit the copy, check the difference and apply it. The same repository can then set up another computer, even if a few values differ there.

This guide is for you if you have settings you would hate to lose, or if you work on more than one machine.

## Set up a practice home

To leave your real files alone, the examples run with `HOME` pointing to a new folder. It lasts until you close that terminal. The two `unset` variables could otherwise send chezmoi somewhere else.

```sh
mkdir -p ~/chezmoi-demo
export HOME=~/chezmoi-demo
unset XDG_CONFIG_HOME XDG_DATA_HOME
cd
cat > .gitconfig <<'EOF'
[user]
    name = Ana Example
    email = ana@example.com
[alias]
    st = status
EOF
```

## Put your first file under chezmoi

`init` creates the source directory and `add` copies a file into it. `managed` lists what chezmoi takes care of, and `source-path` tells you where the copy lives.

```sh
chezmoi init
chezmoi add ~/.gitconfig
chezmoi managed
chezmoi source-path ~/.gitconfig
```

```text
.gitconfig
/home/ana/chezmoi-demo/.local/share/chezmoi/dot_gitconfig
```

The path starts with your own home directory. In the source directory the leading dot becomes `dot_`, so the file is not hidden there.

## Change a file and review before applying

Normally you run `chezmoi edit ~/.gitconfig`, which opens the copy in the editor named in your `EDITOR` variable. To make the example repeatable, `sed` does the edit here. Nothing changes in your home directory yet: `diff` shows what would change, and `apply` writes it. The `-v` option prints the changes as they are made. If the output opens in a pager, press `q` to leave it.

```sh
sed -i 's/st = status/st = status --short/' "$(chezmoi source-path ~/.gitconfig)"
chezmoi diff
chezmoi apply -v
```

`diff` and `apply -v` both print this:

```text
diff --git a/.gitconfig b/.gitconfig
index ebe3c9802550d90472b6b4239fab29a89c55134a..70220100011d2649ec712f70456d592c9353aecc 100644
--- a/.gitconfig
+++ b/.gitconfig
@@ -2,4 +2,4 @@ [user]
     name = Ana Example
     email = ana@example.com
 [alias]
-    st = status
+    st = status --short
```

## Keep a change you made directly

Sometimes you, or another program, edit the file in your home directory. `status` shows it with two letters: here `MM` means the file changed since chezmoi last wrote it and `apply` would change it again. `re-add` copies the new content back to the source directory.

```sh
printf '    co = checkout\n' >> ~/.gitconfig
chezmoi status
chezmoi re-add
chezmoi status
```

```text
MM .gitconfig
```

The second `status` prints nothing, because both sides match again.

## Use a different value on each computer

A template is a file with placeholders that chezmoi fills in. Suppose your email address differs between machines. Write the local value in chezmoi's configuration file, which stays on that computer. Then turn the file into a template with `chattr +template` and replace the address with `{{ .email }}`.

```sh
mkdir -p ~/.config/chezmoi
cat > ~/.config/chezmoi/chezmoi.toml <<'EOF'
[data]
    email = "ana@example.com"
EOF
chezmoi chattr +template ~/.gitconfig
sed -i 's/email = .*/email = {{ .email }}/' "$(chezmoi source-path ~/.gitconfig)"
cat "$(chezmoi source-path ~/.gitconfig)"
```

```text
[user]
    name = Ana Example
    email = {{ .email }}
[alias]
    st = status --short
    co = checkout
```

`chezmoi cat ~/.gitconfig` prints the file with the values filled in, without writing it. `chezmoi data` lists every value you can use, including `.chezmoi.os` and `.chezmoi.hostname`.

## Take the files to another computer

Save the source directory with Git, which has to be installed. `chezmoi git --` runs Git inside that directory, wherever you are.

```sh
sudo apt-get install -y git
chezmoi git -- add -A
chezmoi git -- commit -qm "first dotfiles"
git clone -q --bare ~/.local/share/chezmoi ~/dotfiles.git
```

Here the local folder `dotfiles.git` stands in for a repository on a server. To simulate a second computer, create another home with its own email value, and let `init --apply` download the repository and write the files in one step.

```sh
mkdir -p ~/laptop/.config/chezmoi
cat > ~/laptop/.config/chezmoi/chezmoi.toml <<'EOF'
[data]
    email = "ana@work.example.com"
EOF
HOME=~/laptop chezmoi init --apply ~/dotfiles.git
grep email ~/laptop/.gitconfig
```

```text
Cloning into '/home/ana/chezmoi-demo/laptop/.local/share/chezmoi'...
done.
    email = ana@work.example.com
```

On a real computer you pass the address of your repository instead, and later `chezmoi update` pulls and applies new changes. Before you push dotfiles to a server, check that they contain no passwords or keys.

## Common problems

**`re-add` does not pick up a change.** It leaves templates alone, so that the placeholders are not overwritten with plain values. Make the change with `chezmoi edit` instead. You can see whether a file is a template because its copy ends in `.tmpl`.

**`apply` asks what to do.** When a file changed outside chezmoi, it says that the file has changed since it was last written, and offers to show the diff, overwrite or skip it. Look at the diff first: overwriting discards what you wrote by hand.

**`could not open a new TTY`.** That same question needs an interactive terminal, so it fails in scripts. Resolve the difference by hand before automating `apply`.

**You want to stop managing a file.** `chezmoi forget ~/.gitconfig` asks for confirmation, removes the copy from the source directory and leaves the file in your home.

## Next steps

- [chezmoi quick start](https://www.chezmoi.io/quick-start/), the official introduction.
- [Differences between machines](https://www.chezmoi.io/user-guide/manage-machine-to-machine-differences/), for more on templates.
