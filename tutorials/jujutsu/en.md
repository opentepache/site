---
title: Version your work with Jujutsu and jjui
description: "Use jj on a Git repository: work without a staging area, fix earlier changes, undo any operation, push to Git and do it all from jjui."
packages: [jujutsu, jjui]
tested: {jujutsu: 0.48.0, jjui: 0.10.14}
updated: 2026-12-28
---
Jujutsu is a version control system that can store its history in a Git repository, so you can use it on your projects while everyone else keeps using Git. Its command is `jj`. jjui is a full-screen interface for `jj`.

This guide is for people who know the basics of Git. Two ideas differ. There is no staging area: the files you are editing already belong to a change, called the working copy and written `@`. And every operation is recorded, so it can be undone. In `jj`, a branch name that you publish is called a bookmark.

## Prepare a repository

Create a Git repository with one commit and let `jj` start using it. The variables `JJ_USER` and `JJ_EMAIL` set the author for this terminal session only:

```sh
mkdir -p ~/jj-demo && cd ~/jj-demo
export JJ_USER="Ana" JJ_EMAIL="ana@example.com"
git init -q -b main
echo "# Demo" > README.md
git add README.md
git -c user.name="$JJ_USER" -c user.email="$JJ_EMAIL" commit -qm "Add README"
jj git init
```

The folder now holds both `.git` and `.jj`. For real work, set your name once with `jj config set --user user.name "Your Name"`, and do the same with `user.email`.

## Work without staging

Create a file and ask for the state:

```sh
echo "port = 8080" > app.ini
jj st
```

```text
Working copy changes:
A app.ini
Working copy  (@) : qvmqmpzu b21f7adb (no description set)
Parent commit (@-): zyttrmnr f7517dac main | Add README
```

The file is already part of `@`, with no `add` step. The first identifier on each line belongs to the change and stays the same while you edit it; the second belongs to the commit and changes with the content. Yours will differ from these.

Give the change a description with `describe`. Then `new` closes it and starts the next one on top:

```sh
jj describe -m "Add settings"
jj new -m "Add start script"
echo 'echo starting' > start.sh
jj log -T 'description.first_line() ++ "\n"'
```

```text
@  Add start script
○  Add settings
○  Add README
◆
```

The `-T` option chooses what `log` prints, here only the description of each change. Run plain `jj log` to also see identifiers, author and date. `@` marks where you are, and `◆` is the empty starting point that every `jj` repository has.

## Fix an earlier change

You are on the start script, but the settings file needs another line. `squash` moves the changes of `app.ini` from `@` into its parent, which `@-` refers to:

```sh
echo "timeout = 30" >> app.ini
jj squash app.ini
jj diff -r @- --git
```

```text
diff --git a/app.ini b/app.ini
new file mode 100644
index 0000000000..5f80d1b49a
--- /dev/null
+++ b/app.ini
@@ -0,0 +1,2 @@
+port = 8080
+timeout = 30
```

The changes above are rebased automatically. To work directly inside an older change, use `jj edit` with its identifier; the files then show that version, and your edits become part of it.

## Undo any operation

`abandon` discards a change. Try it on the settings and see how the file disappears:

```sh
jj abandon @-
jj log -T 'description.first_line() ++ "\n"'
ls
```

```text
@  Add start script
○  Add README
◆
README.md  start.sh
```

`undo` takes back the last operation, whatever it was:

```sh
jj undo
jj log -T 'description.first_line() ++ "\n"'
ls
```

```text
@  Add start script
○  Add settings
○  Add README
◆
README.md  app.ini  start.sh
```

The history of operations, with their identifiers, is available too:

```sh
jj op log -n 3
```

## Send work to a Git remote

To share changes you give one a bookmark and push it. Here the remote is a local folder, so nothing leaves your computer:

```sh
git init -q --bare ../jj-remote.git
jj git remote add origin ../jj-remote.git
jj new
jj bookmark create demo-work -r @-
jj git push --bookmark demo-work
```

`jj new` leaves you on an empty change, and `-r @-` puts the bookmark on the one you just finished. Unlike a Git branch, a bookmark does not move when you create changes. Move it with `jj bookmark set demo-work -r @-` and push again. To bring what others pushed, use `jj git fetch`.

## Do the same from jjui

Leave one change pending, then run `jjui` in the same folder:

```sh
echo 'echo ready' >> start.sh
jj st
```

| Key | What it does |
|---|---|
| Up and down arrows, or `k` and `j` | Select a change |
| `l` | List the files of the selected change; Esc goes back |
| `d` | Show its differences; Esc goes back |
| Enter | Edit its description in place; Ctrl+S saves and Esc cancels |
| `n` | New change on top of the selected one |
| `e` | Make the selected change the working copy |
| `S` | Move its changes into another one |
| `u` and `U` | Undo and redo, with a confirmation |
| `@` | Jump to the working copy |
| Ctrl+R | Reload after editing files elsewhere |
| `?` | Show all the keys |
| `q` | Quit |

To move the pending line into the script's change, select the change marked `@`, press `S`, check that the target marked `into` is `Add start script`, and press Enter. If you regret it, `u` and Enter bring it back.

To rename a change, move onto it, press Enter, rewrite the text and press Ctrl+S.

## Common problems

**Git says you are not on any branch.** That is expected: `jj` leaves Git without a current branch. Use `jj` for the daily work and bookmarks to publish.

**A file you did not want is in the change.** `jj` tracks new files on its own. Add it to `.gitignore` first and then stop tracking it; the file stays on disk:

```sh
echo "ready" > local.env
jj st
echo local.env > .gitignore
jj file untrack local.env
jj st
```

**A command answers that a commit is immutable.** It belongs to shared history, such as the main branch of the remote or a tag. Make a new change on top with `jj new` instead of rewriting it.

**`jj git push` rejects a change because it has no author.** You created it before setting your name and email. Set them as shown at the beginning, then update the current change:

```sh
jj metaedit --update-author
```

In the practice repository it answers `Nothing changed.`, because the author was already set.

## Next steps

- [Jujutsu documentation](https://docs.jj-vcs.dev/latest/), with a full tutorial and a guide for Git users.
- [jjui documentation](https://idursun.github.io/jjui/).
