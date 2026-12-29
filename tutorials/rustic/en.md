---
title: Back up your files with rustic and restore them
description: Make encrypted, deduplicated backups with rustic, compare snapshots, get a lost file back and remove old copies on a schedule you choose.
packages: [rustic]
tested: {rustic: 0.12.0}
updated: 2026-12-28
---
rustic keeps copies of your folders in a repository, a directory with its own format. The contents are encrypted with your password. Data that did not change is stored once, so a new copy takes little space. Each copy is called a snapshot, and you can go back to any of them.

This guide is for people who want backups they can script, from a laptop or a server. It uses a repository in a local folder, so you need no account. It uses the same repository format as restic.

## Set up a sample folder and a profile

The commands below create some files, a random password and a profile. A profile is a small configuration file: it says where the repository is, where the password is and what to back up, so you do not type it every time.

```sh
mkdir -p ~/rustic-demo/docs/notes && cd ~/rustic-demo
echo "first version" > docs/notes/todo.txt
echo "annual report" > docs/report.txt
(umask 077; head -c 24 /dev/urandom | base64 > password.txt)
cat > demo.toml <<EOF
[repository]
repository = "$PWD/repo"
password-file = "$PWD/password.txt"

[[backup.snapshots]]
sources = ["docs"]
EOF
```

`umask 077` makes the password file readable by you only. If you lose the password, nothing can open the backups: keep a copy of the password somewhere else. A repository on the same disk as the files does not protect against a disk failure. For real use, put it on another disk or machine.

## Make the first backup

`-P demo` loads `demo.toml` from the current folder. rustic also looks for profiles in `~/.config/rustic/`, which works from any folder. `init` creates the repository, once. `backup` saves the sources listed in the profile.

```sh
rustic -P demo init
rustic -P demo backup
```

```text
…
[INFO] repository 12fab1e1 successfully created.
…
[INFO] Files:       2 new, 0 changed, 0 unchanged
[INFO] Dirs:        3 new, 0 changed, 0 unchanged
…
[INFO] backup of docs done.
```

## See what each snapshot holds

Change something, back up again and list the snapshots. `--log-level warn` hides the progress messages.

```sh
echo "second version" > docs/notes/todo.txt
echo "new file" > docs/new.txt
rustic -P demo --log-level warn backup
rustic -P demo --log-level warn snapshots
```

```text
…
| ID       | Time                | Host         | Label | Tags | Paths | Files | Dirs | Size |
|----------|---------------------|--------------|-------|------|-------|-------|------|------|
| a8e7945e | 2026-12-29 05:44:20 | bda1c822f661 |       |      | docs  |     2 |    3 | 28 B |
| b7369187 | 2026-12-29 05:44:21 | bda1c822f661 |       |      | docs  |     3 |    3 | 38 B |
…
```

Your IDs, dates and host name will differ. `latest` means the newest snapshot and `latest~1` the one before. `diff` compares two of them: `+` marks a new file and `M` a modified one.

```sh
rustic -P demo --log-level warn diff latest~1 latest
```

```text
+    "docs/new.txt"
M    "docs/notes/todo.txt"
Files   : 1 =, 1 +, 0 -, 1 M, 0 U
…
```

To list the files of one snapshot, use `rustic -P demo ls latest`.

## Get a file back

Delete a file as if by accident. A restore overwrites files that differ from the snapshot, so run it with `--dry-run` first: it reports what it would do and changes nothing.

```sh
rm docs/report.txt
rustic -P demo --log-level warn restore --dry-run latest:docs docs
```

The part after the colon is a path inside the snapshot, and the last argument is the destination.

```text
…
Files:  1 to restore, 2 unchanged, 0 verified, 0 to modify, 0 additional
Dirs:   0 to restore, 1 to modify, 0 additional
```

Run it without `--dry-run`:

```sh
rustic -P demo --log-level warn restore latest:docs docs
cat docs/report.txt
```

```text
…
restore done.
annual report
```

To look at an old version without writing it anywhere, `dump` prints one file:

```sh
rustic -P demo --log-level warn dump latest~1:docs/notes/todo.txt
```

```text
first version
```

## Remove old snapshots

`forget` removes snapshots according to rules, and `--keep-last 1` keeps only the newest one. It cannot be undone, so preview it:

```sh
rustic -P demo --log-level warn forget --keep-last 1 --dry-run
```

```text
…
| ID       | Time                | Host         | Label | Tags | Paths | Action | Reason |
|----------|---------------------|--------------|-------|------|-------|--------|--------|
| b7369187 | 2026-12-29 05:44:21 | bda1c822f661 |       |      | docs  | keep   | last   |
| a8e7945e | 2026-12-29 05:44:20 | bda1c822f661 |       |      | docs  | remove |        |
[INFO] would have removed 1 snapshots.
```

`--prune` also discards the data that no snapshot uses any more. rustic does not delete it at once: it marks it, and a later prune removes it after 23 hours.

```sh
rustic -P demo --log-level warn forget --keep-last 1 --prune
rustic -P demo --log-level warn snapshots
```

```text
…
1 snapshot(s)
…
```

Day to day, rules such as `--keep-daily 7 --keep-weekly 4` are more useful: they keep recent copies by day and by week. You can write them in the profile under `[forget]`, as `keep-daily = 7`.

## Check the repository

`check` verifies that the structure of the repository is consistent. Run it from time to time, and try a restore too. `--read-data` also reads all the stored data, which takes longer.

```sh
rustic -P demo check && echo "check passed"
```

```text
…
check passed
```

## Common problems

**`Node ... not found in tree`.** The path after the colon does not exist in the snapshot. It has to be written as `ls` shows it, here starting with `docs`:

```sh
rustic -P demo --log-level warn dump latest:notes/todo.txt
```

```text
error: `rustic_core` experienced an error related to `internal operations`.

Message:
Node `notes` not found in tree.
…
```

**`No repository given`.** rustic did not find the profile. A warning above the error lists the places it looked in. Change to the right folder or move the file to `~/.config/rustic/`.

**The profile backs up another folder, or nothing.** A relative source such as `docs` depends on where you run rustic. If the folder is not there, rustic warns you and saves an empty snapshot. In scheduled jobs, write full paths.

## Next steps

- [rustic documentation](https://rustic.cli.rs/docs/), with remote repositories and scheduled backups.
- [Example profiles](https://github.com/rustic-rs/rustic/tree/main/config).
