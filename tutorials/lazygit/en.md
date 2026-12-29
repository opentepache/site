---
title: Work with Git from a full-screen view with lazygit
description: Stage parts of a file, fix old commits, tidy up history and undo mistakes with lazygit, practicing on a throwaway repository.
packages: [lazygit]
tested: {lazygit: 0.69.0}
updated: 2026-12-28
---
lazygit is a full-screen program for Git that runs in the terminal. It shows your changes, branches, commits and stashes at the same time, and you act on them with single keys. This guide is for people who already make commits from the command line and want to pick changes, correct old commits and recover from mistakes without memorizing long commands.

By default, lazygit contacts GitHub about once a day to look for a newer release. The last section shows how to turn that off.

## Prepare a practice repository

Create a small repository with a few untidy commits and some uncommitted work:

```sh
mkdir -p ~/lazygit-demo && cd ~/lazygit-demo
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
printf '[server]\nport = 8080\naddress = 192.0.2.10\ntimeout = 30\nworkers = 4\n\n[cache]\nsize = 100\nexpire = 60\n\n[log]\nlevel = info\n' > app.ini
git add app.ini && git commit -qm "Add settings"
printf 'echo "starting demo"\n' > start.sh
git add start.sh && git commit -qm "stuff"
printf '# Demo\n\nRun start.sh to begn.\n' > README.md
git add README.md && git commit -qm "Add README"
sed -i 's/begn/begin/' README.md
git commit -qam "typo"
sed -i 's/port = 8080/port = 9090/; s/level = info/level = debug/' app.ini
echo "pending ideas" > notes.txt
git status --short
git log --format=%s
```

```text
 M app.ini
?? notes.txt
typo
Add README
stuff
Add settings
```

`app.ini` has two separate changes, and `notes.txt` is a file Git does not track yet. Two commits need work: one has a vague message and another only fixes a typo from the one before.

## Open it and move around

Run `lazygit` inside the repository. The first time, a welcome box appears; close it with Enter. The panels on the left are numbered, and the large area on the right shows the detail of whatever is selected.

| Key | What it does |
|---|---|
| `1` to `5` | Jump to status, files, branches, commits or stash |
| Up and down arrows | Move inside a panel |
| Enter | Go into the selected item |
| Esc | Go back or cancel |
| `?` | List the keys that work in the current panel |
| `q` | Quit |

The bottom line also reminds you of the main keys for the panel you are in.

## Commit only part of a file

In the files panel, move to `app.ini` and press Enter. The focus moves to the diff, where lazygit selects one block of changed lines at a time.

| Key | What it does |
|---|---|
| Space | Stage the selected block, so it goes into the next commit |
| `a` | Switch between selecting blocks and single lines |
| Tab | Switch between unstaged and staged changes |
| `c` | Write the message and commit what is staged |

Press Space once: the port change is now staged and the log level change stays out. Press Esc to return to the files, then `c`, type `Change port` and press Enter. The new commit appears at the top of the commits panel.

## Add a forgotten change to an old commit

Suppose the start script is missing a line. Quit with `q` and add it:

```sh
echo 'echo "stop it with Ctrl+C"' >> start.sh
```

Open `lazygit` again. In the files panel, select `start.sh` and press Space. Go to the commits panel with `4`, select the commit `stuff` and press `A` (uppercase). Confirm with Enter.

lazygit rewrites that commit so it includes the staged line. The other change in `app.ini` remains as it was. The commits above get new identifiers, so do this only with commits you have not shared yet.

## Tidy up the history

All of these keys work in the commits panel:

| Key | What it does |
|---|---|
| `r` | Change the message of the selected commit |
| `f` | Merge it into the commit below and drop its message |
| `s` | Merge it into the commit below and keep both messages |
| Ctrl+J and Ctrl+K | Move the commit down or up |

Select `typo` and press `f`. A menu opens with the fixup option already selected; press Enter. That commit disappears and its correction is now part of `Add README`.

Then select `stuff`, press `r`, delete the old text with Backspace, type `Add start script` and press Enter.

## Undo the last step

Press `z`. lazygit explains which commit it is going to return to and waits for Enter. In the example, the message goes back to `stuff`. With `Z` (uppercase) you redo what you undid.

Undo relies on the reflog, the record Git keeps of where each branch has been. It covers commits and branch changes, but it cannot bring back edits to files that you discarded, and it cannot take back something already pushed to a remote.

## Common problems

**A conflict box appears after `A`, `f` or `s`.** A later commit touches the same lines. The box offers to view the conflicts or to abort the rebase. If you are not ready to resolve them, abort with `a`. After `f` or `s`, everything goes back to how it was. After `A`, your staged changes are left in an extra commit whose message starts with `fixup!`: press `z` and Enter to remove that commit and get them back as staged changes.

**lazygit asks whether to create a repository.** You started it outside one. Answer `n`. If it then offers a list of recent repositories, choose one, or cancel with Esc and start lazygit again in the right folder.

**You do not want the daily check for new releases.** Updates come through APT, so you can disable it. Add these lines to `~/.config/lazygit/config.yml`, creating the file if it does not exist:

```yaml
update:
  days: 0
```

## Next steps

- [lazygit documentation](https://github.com/jesseduffield/lazygit/tree/v0.69.0/docs), with the settings and the full list of keys.
- [How undo works](https://github.com/jesseduffield/lazygit/blob/v0.69.0/docs/Undoing.md).
