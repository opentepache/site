---
title: Update all your tools with one command using topgrade
description: See what would be updated before anything changes, choose which parts to run, add your own tasks and keep those choices in a file.
packages: [topgrade]
tested: {topgrade: 18.0.0}
updated: 2026-12-30
---
A working machine gets software from several places: APT, Flatpak, language package managers, editor plugins. `topgrade` looks for the ones you have and runs the update command of each, one after another.

This guide is for you if you keep your own machine up to date from the terminal. Note that these are real updates: they can also pull Git repositories of settings and upgrade plugins. Start with the preview below. You need `sudo` rights for the system packages, but run `topgrade` as your normal user: it calls `sudo` itself when a step needs it. This package does not update itself; new versions arrive through APT.

## Preview the update

`--dry-run` prints the commands without running them.

```sh
topgrade --dry-run
```

```text
―― 02:56:32 - System update ――
Dry running: /usr/bin/sudo /usr/bin/apt update
Dry running: /usr/bin/sudo /usr/bin/apt dist-upgrade
―― 02:56:32 - Summary ――
System update: OK
config-update: OK
```

Each block is a step. Your list depends on what you have installed. `config-update` is meant for other distributions and does nothing on Debian or Ubuntu. `apt dist-upgrade` upgrades everything and, when needed, also installs or removes packages, so read what APT proposes before you accept.

To learn why something is missing, add `--show-skipped`. Here we keep two lines of a long list.

```sh
topgrade --dry-run --show-skipped | grep -E '^(Snap|Flatpak):'
```

```text
Snap: SKIPPED: Cannot find "snap" in PATH
Flatpak: SKIPPED: Cannot find "flatpak" in PATH
```

## Run only what you want

`--only` limits the run to the steps you name. `system` is the step for your distribution packages. Running `topgrade --only system` asks you to confirm, as APT does. If you answer no, the step counts as failed; the question that follows is explained under common problems. The `--yes system` option answers yes for that step; the next command therefore installs all pending updates without asking.

```sh
topgrade --only system --yes system
```

```text
…
System update: OK
```

The opposite is `--disable`, which runs everything except the steps you list. To update everything, run `topgrade` with no options. The step names appear in `topgrade --help`.

## Keep your choices and add your own tasks

Settings live in `~/.config/topgrade.toml`, and `topgrade --edit-config` opens it in your editor. To try settings without touching yours, this example uses a separate folder: the `XDG_CONFIG_HOME` variable tells `topgrade` to read the file there.

The file below leaves out the system step and adds a task of your own, a backup of a notes folder.

```sh
mkdir -p ~/topgrade-demo ~/notes
echo "buy coffee" > ~/notes/today.txt
cat > ~/topgrade-demo/topgrade.toml <<'EOT'
[misc]
disable = ["system"]

[commands]
"Back up notes" = "tar -czf ~/notes.tar.gz -C ~ notes"
EOT
XDG_CONFIG_HOME=~/topgrade-demo topgrade --dry-run
```

```text
―― 02:57:19 - Back up notes ――
Dry running: … -c 'tar -czf ~/notes.tar.gz -C ~ notes'
―― 02:57:19 - Summary ――
config-update: OK
Back up notes: OK
```

Your tasks are shell commands, so add only commands you understand. Now run that task alone. It overwrites `~/notes.tar.gz` if the file exists.

```sh
XDG_CONFIG_HOME=~/topgrade-demo topgrade --only custom_commands
ls ~/notes.tar.gz
```

```text
…
Back up notes: OK
/home/ana/notes.tar.gz
```

Your home folder will have another name. When the settings suit you, copy the sections you want into your own file.

## Clean up after updating

`--cleanup` also removes leftovers. Preview it first, because it can delete packages that APT considers no longer needed.

```sh
topgrade --only system --cleanup --dry-run
```

```text
…
Dry running: /usr/bin/sudo /usr/bin/apt clean
Dry running: /usr/bin/sudo /usr/bin/apt autoremove
…
```

`apt clean` empties the folder of downloaded packages. `apt autoremove` lists what it would remove and asks before doing it, unless you also add `--yes`.

## Common problems

**It warns about root.** If you start it with `sudo`, you get `Topgrade should not be run as root` and a question. Answer `n` and run it without `sudo`.

**A step fails and it waits.** In a terminal it asks `Retry? (y)es/(N)o/(s)hell/(q)uit`. Press `n` to continue with the other steps. For unattended runs, `--no-ask-retry` skips the question.

```sh
printf '[commands]\n"Fails" = "false"\n' > ~/topgrade-demo/topgrade.toml
XDG_CONFIG_HOME=~/topgrade-demo topgrade --only custom_commands --no-ask-retry
```

```text
…
Fails: FAILED
```

The command then ends with status 1.

**A step name is rejected.** A typing mistake stops the run before anything happens.

```sh
topgrade --only systme
```

```text
error: invalid value 'systme' for '--only <STEP>...'
…
  tip: a similar value exists: 'system'
…
```

## Next steps

- [topgrade documentation](https://github.com/topgrade-rs/topgrade), with the steps and how to configure them.
- `topgrade --config-reference` prints every setting with a comment.
