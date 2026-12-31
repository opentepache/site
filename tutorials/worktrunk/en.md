---
title: Work on several Git branches at once with Worktrunk
description: Give each branch its own folder, move between them by name, check their state and merge them back with a few git-wt commands.
packages: [worktrunk]
tested: {worktrunk: 0.85.1}
updated: 2026-12-30
---
Switching branches in a single folder forces you to stash or commit half-finished work. Git has worktrees for this: extra folders of the same repository, each with its own branch checked out. Worktrunk manages them by branch name, so you never type their paths.

This guide is for you if you keep more than one task open in a repository, or run several coding agents on it. You need Git and a basic idea of branches and commits. Upstream calls the program `wt`; this package names it `git-wt`, because another Debian package already owns `wt`. You will see `wt` in its help and messages: read it as `git-wt`.

## Prepare a practice repository

Create a small repository to work on. Set your name and email only if Git does not have them yet; these two lines apply to this repository alone.

```sh
mkdir -p ~/wt-demo/shop && cd ~/wt-demo/shop
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
echo "apple" > items.txt
git add items.txt && git commit -qm "Add item list"
```

A program cannot change the folder of the shell that started it. For Worktrunk to move you into a worktree, install its shell function once. This adds one line to `~/.bashrc`; `source` loads it in the current session.

```sh
git-wt config shell install bash --yes
source ~/.bashrc
```

For Zsh or Fish, write `zsh` or `fish` instead of `bash` and open a new terminal. Call `git-wt` with the hyphen: `git wt` also runs it, but then it cannot move your shell.

## Start a task in its own folder

`switch --create` makes a branch from `main`, creates a folder for it next to the repository and takes you there.

```sh
git-wt switch --create pears
pwd
echo "pear" >> items.txt
```

```text
✓ Created branch pears from main and worktree @ ~/wt-demo/shop.pears
/home/ana/wt-demo/shop.pears
```

Your home folder will have another name. To move around, use `switch` with a branch name. `^` means the main branch and `-` the previous worktree.

```sh
git-wt switch ^
git-wt switch -
```

```text
○ Switched to worktree for main @ ~/wt-demo/shop
○ Switched to worktree for pears @ ~/wt-demo/shop.pears
```

Run `git-wt switch` with no name to pick a worktree from an interactive list. Arrows move, typing filters, Enter switches and Esc cancels.

## See the state of every worktree

```sh
git-wt list
```

```text
  Branch  Status       @±        ^↕        ^…±     Remote⇅  Path           Commit    Age  Message
@ pears    !  –       +1                                    ../shop.pears  5511381   now  Add item list
^ main        ^                                             .              5511381   now  Add item list
…
```

Commit hashes differ on your machine. `@` marks where you are. In `Status`, `!` means there are modified files that are not staged, and `?` would mean new untracked files. `@±` counts the lines changed and not yet committed, and `^↕` shows how many commits a branch is ahead of or behind `main`.

## Merge the task back

When the task is done, `merge` brings the branch into `main`. It changes history and deletes things, so know what it does first: it stages all files, including untracked ones, squashes the branch into one commit, rebases it on `main`, moves `main` forward, and removes the worktree and the branch. Check `git status` before running it. A branch with one commit and nothing pending keeps your message; otherwise Worktrunk writes a generic one, such as `Squash commits from pears`.

```sh
git status --short
git add items.txt && git commit -qm "Add pears"
git-wt merge
git log --oneline
```

```text
 M items.txt
…
✓ Merged to main (1 commit, 1 file, +1)
◎ Removing pears worktree & branch in background (same commit as main, _)
○ Switched to worktree for main @ ~/wt-demo/shop
…
```

The last command lists `Add pears` above `Add item list`. Add `--no-remove` to keep the worktree, or `--no-squash` to keep your commits separate.

## Prepare each new worktree automatically

A new worktree only holds what Git tracks. Dependencies or local settings are missing. You can list commands to run in `.config/wt.toml`, inside the repository. Those under `pre-start` run when a worktree is created; those under `pre-merge` run before a merge and stop it if they fail. Here the first one writes a local settings file; listing it in `.gitignore` keeps `merge` from committing it.

```sh
mkdir -p .config
echo "local.env" > .gitignore
cat > .config/wt.toml <<'EOT'
[pre-start]
settings = "echo 'PORT=8080' > local.env"

[pre-merge]
check = "grep -q apple items.txt"
EOT
git add .config .gitignore && git commit -qm "Add worktree hooks"
git-wt config approvals add --yes
git-wt switch --create plums
cat local.env
```

```text
…
✓ Created branch plums from main and worktree @ ~/wt-demo/shop.plums
PORT=8080
```

These commands can do anything your user can. Worktrunk asks you to approve them before the first run. Here `--yes` is fine because you just wrote the file. In a repository from someone else, run `git-wt config approvals add` without `--yes` and read each command before accepting.

## Common problems

**The folder does not change.** The message says `Cannot change directory — shell integration not installed`. Run the install step above and open a new terminal. If it says `ran git wt`, write the command with the hyphen.

**The branch does not exist.** `switch` only goes to existing branches.

```sh
git-wt switch cherries
```

```text
✗ No branch named cherries
↳ To create a new branch, run wt switch --create cherries; to list branches, run wt list --branches --remotes
```

**A worktree will not be removed.** `remove` refuses to delete uncommitted work.

```sh
echo "plum" >> items.txt
git-wt switch ^
git-wt remove plums
```

```text
…
✗ Cannot remove worktree: plums has uncommitted changes
…
```

Commit the changes, or discard them with `--force`. The next command does discard them.

```sh
git-wt remove --force plums
```

```text
…
▲ Discarding uncommitted changes (--force):
   M items.txt
↳ Backup created @ refs/wt-backup/plums (…)
…
```

The message also gives the command to recover that backup.

## Next steps

- [Worktrunk documentation](https://worktrunk.dev), with hooks, settings and commit messages written by a language model.
- [The Git manual on worktrees](https://git-scm.com/docs/git-worktree), to understand what happens underneath.
