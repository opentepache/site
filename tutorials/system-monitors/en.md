---
title: Watch your system and stop processes with btm and btop
description: See CPU, memory, disk and network in the terminal, find a process by name or PID, stop it safely and keep your preferred layout.
packages: [btm, btop]
tested: {btm: 0.16.1, btop: 1.4.8}
updated: 2026-12-28
---
btm (the command of the bottom project) and btop show what your machine is doing right now: processor, memory, disks, network and the list of running programs. A running program is called a process, and each one has a number, its PID.

This guide is for anyone who works on a computer or a server over the terminal and wants to know what is using it. Both tools do a similar job, so you can try the two and keep the one you prefer. Neither needs an account.

## Prepare a process to practice with

To practice stopping a process without risk, start one that does nothing for fifteen minutes. The `&` sends it to the background, and `$!` holds its PID:

```sh
mkdir -p ~/monitor-demo
cd ~/monitor-demo
sleep 900 &
echo "PID: $!"
```

The shell prints the job number and the PID, which will be different on your machine. Write it down.

Check the versions you have:

```sh
btm --version
btop --version | head -n 1
```

```text
bottom 0.16.1
btop version: 1.4.8+87bb161
```

In a terminal, the second line may show up in bold.

## Read the screen with btm

Open btm:

```sh norun
btm
```

You see boxes for CPU, memory, temperatures, disks, network and processes. The graphs keep the last minute in view. Network speeds are in bits per second.

| Key | What it does |
| --- | --- |
| Shift + arrows | Moves to another box |
| Up and Down | Moves through a list |
| e | Enlarges the selected box; Esc goes back |
| c and m | Sort processes by CPU or by memory |
| t | Shows processes as a tree, each one under its parent |
| f | Freezes the screen, and unfreezes it |
| ? | Shows the help |
| q | Quits |

## Find a process and stop it

With the process box selected, which is how btm starts, press `e` to give it the whole screen. Then press `/` and type `sleep`. Only the matching processes remain.

A name can match several processes. To pick exactly one, type `pid=` followed by the number you wrote down, then press `Esc` to close the search box. The filter stays.

Press `d` twice. btm opens a list of signals, the messages the system can send to a process, and asks you to confirm. The one already chosen is 15 (TERM), which asks the program to exit. Press `Enter` to send it, or `Esc` to back out. Use 9 (KILL) only when a program ignores TERM, because it gets no chance to save anything.

Read the name and the PID in that box before you confirm. You can only stop your own processes unless you run the monitor with `sudo`.

If you only want to look, for example on a server that others depend on, start btm so that it cannot send signals:

```sh norun
btm --read_only
```

## Do the same with btop

```sh norun
btop
```

btop puts CPU on top, memory, disks and network on the left, and processes on the right. To repeat the exercise, start another `sleep 900 &` first.

| Key | What it does |
| --- | --- |
| f | Filters processes; type a name or a PID, then press Enter |
| Delete | Clears the filter |
| Up and Down | Selects a process |
| Left and Right | Changes the column used for sorting |
| r | Reverses the order |
| e | Shows processes as a tree |
| Enter | Shows the details of the selected process |
| t | Sends TERM to the selected process, after asking |
| k | Sends KILL, after asking |
| 1 to 4 | Hide or show the CPU, memory, network and process boxes |
| o | Opens the options, including the color theme |
| h | Shows the help |
| q | Quits |

btop saves your choices when you quit, in `~/.config/btop/btop.conf`. If you leave it in tree view, it opens that way next time.

## Keep your btm settings

btm creates `~/.config/bottom/bottom.toml` the first time it runs, with every setting commented out. To experiment without touching it, write a small file of your own. This one refreshes every two seconds, starts in tree view and shows fewer columns:

```sh
cat > ~/monitor-demo/bottom.toml <<'EOF'
[flags]
rate = "2s"

[processes]
default_tree = true
columns = ["PID", "Name", "CPU%", "Mem%", "User"]
EOF
```

Point btm to it with `-C`:

```sh norun
btm -C ~/monitor-demo/bottom.toml
```

To make the settings permanent, put those lines in `~/.config/bottom/bottom.toml`.

## Common problems

**btop says `Terminal size too small`.** With its usual boxes it needs 80 columns by 24 rows. Enlarge the window, or use `btm -b`, a plain view without graphs that fits in less.

**btop says `No UTF-8 locale detected`.** This happens in sessions with no language settings, such as some SSH connections. Run it as `LANG=C.UTF-8 btop`.

**The graphs look like squares or odd symbols.** The terminal font lacks the Braille characters used to draw them. Pick another font, or start btm with `-m` to draw with dots.

**The search in btm finds nothing for a PID.** A bare number is compared with process names. Write `pid=1234`.

## Next steps

- [bottom documentation](https://bottom.pages.dev/stable/), with search syntax and every setting.
- [btop on GitHub](https://github.com/aristocratos/btop), with themes and configuration.
