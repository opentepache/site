---
title: Send files between two computers with croc
description: Send files, folders and text from one computer to another with croc, using a one-time code and end-to-end encryption, or your own relay.
packages: [croc]
tested: {croc: 11.7.5}
updated: 2026-12-28
---
croc moves files from one computer to another, even when both are behind home routers. The sender gets a code, the receiver types it, and the data travels encrypted from end to end. You need no account.

By default the two computers meet at a public relay run by the croc project, a server that passes the encrypted data along. From 128 MiB up, croc may instead connect them directly or through the public servers of Tailscale, another company. It also looks up a notice from the project when it starts and checks for a newer release at most once a day. The practice below turns the release check off and uses a relay on your own computer, which skips the notice too.

## The short version, with two computers

With croc installed on both, run this on the computer that has the file. It prints a code made of words and waits:

```sh norun
croc send report.txt
```

On the other computer, in the folder where you want the file, give it that code:

```sh norun
CROC_SECRET=code-shown-by-the-sender croc
```

The code goes in the `CROC_SECRET` variable and not after `croc`, because what you write after a program name is visible to other users of the computer. You can also run `croc` alone and type the code when it asks. Share it through a channel you trust: whoever has it can receive the file.

## Set up a practice run

To try the rest on one computer, these commands start a relay in the background and set the same code for both sides. `CROC_RELAY` and `CROC_RELAY6` point croc to that relay, and `RELAY_PID` lets you stop it later.

```sh
mkdir -p ~/croc-demo/outbox ~/croc-demo/inbox && cd ~/croc-demo
echo "hello from the sender" > outbox/report.txt
export CROC_NO_UPDATE_CHECK=1
export CROC_RELAY=localhost:9009 CROC_RELAY6=""
export CROC_SECRET=demo-$(head -c 6 /dev/urandom | od -An -tx1 | tr -d ' \n')
croc relay > relay.log 2>&1 &
RELAY_PID=$!
sleep 2
```

## Send a file

The sender runs in the background, writing to `send.log`, and the receiver runs in the foreground. `--yes` accepts the file without asking, and `--out` sets the destination folder. `wait $!` waits until the sender ends.

```sh
croc send outbox/report.txt > send.log 2>&1 &
sleep 3
croc --yes --out inbox
wait $!
cat inbox/report.txt
```

```text
…
Receiving 'report.txt' (22 B)
…
hello from the sender
```

With two computers, leave out `--yes` to see the name and size before you accept.

## Decide what happens with existing files

When the destination already has a different file with that name, croc asks before touching it, even with `--yes`. The question says `Resume`, and answering `y` replaces the file. `--rename` keeps both:

```sh
echo "second version" > outbox/report.txt
croc send outbox/report.txt > send.log 2>&1 &
sleep 3
croc --yes --rename --out inbox
wait $!
find inbox -type f | sort
```

```text
…
Receiving 'report.txt' as 'report (1).txt'
…
inbox/report (1).txt
inbox/report.txt
```

`--overwrite` replaces the old one. The previous contents are lost:

```sh
croc send outbox/report.txt > send.log 2>&1 &
sleep 3
croc --yes --overwrite --out inbox
wait $!
cat inbox/report.txt
```

```text
…
second version
```

## Send folders, text and command output

Give a folder name and croc sends everything inside:

```sh
mkdir outbox/photos
echo "one" > outbox/photos/a.txt
echo "two" > outbox/photos/b.txt
croc send outbox/photos > send.log 2>&1 &
sleep 3
croc --yes --out inbox
wait $!
find inbox/photos -type f | sort
```

```text
…
inbox/photos/a.txt
inbox/photos/b.txt
```

For a short message, such as an address or a command, use `--text`. It appears on the receiver's screen:

```sh
croc send --text "meet at five" > send.log 2>&1 &
sleep 3
croc --yes
wait $!
```

```text
…
meet at five
```

croc also sends what arrives through a pipe. On the receiving side, `--stdout` writes it to the output instead of a file, so you can redirect it:

```sh
echo "status: all good" | croc send > send.log 2>&1 &
sleep 3
(cd inbox && croc --yes --stdout > piped.txt)
wait $!
cat inbox/piped.txt
```

```text
…
status: all good
```

## Use your own relay

To keep transfers off servers run by others, run `croc relay` on a server both computers can reach, with TCP ports 9009 to 9013 open. Set a password, because the default one is public. Here it is read from a file that you create with the same contents on each machine:

```sh norun
# On the server
CROC_PASS="$(cat ~/relay-password)" croc relay

# On both computers
export CROC_RELAY=relay.example.com:9009
export CROC_PASS="$(cat ~/relay-password)"

# On the computer that sends
croc send --transport relay report.txt
```

`--transport relay` makes the data go through your relay whatever its size. Without it, large files may still go through Tailscale. The sender's screen shows the relay password as part of the suggested command, so do not share a screenshot of it.

The relay only passes encrypted data, but it sees the addresses of those who connect.

## Common problems

**Receiving with the code after `croc` is refused.** The sender's screen suggests a command with the code at the end, a form that Linux and macOS versions reject. The parentheses and `unset` try it without touching your practice variable:

```sh
(unset CROC_SECRET; croc demo-code-1234)
```

```text
For security, croc does not accept receive codes on the UNIX
command line because they can appear in the process list.
…
```

Use `CROC_SECRET` instead, adding `--relay` with the address if you use your own.

**`code is too short`.** A code you choose needs at least six characters. A longer, random one is harder to guess. `< /dev/null` gives the command an empty input; add it in scripts, where `croc send` can otherwise read the lines that follow:

```sh
CROC_SECRET=abc croc send outbox/report.txt < /dev/null
```

```text
code is too short (must be at least 6 characters)
```

**The receiver keeps looking for the sender and fails.** Check that the sender is still running, that the code is identical and that both use the same relay and password.

When you finish practising, stop the relay:

```sh
kill $RELAY_PID
```

## Next steps

- [croc documentation](https://github.com/schollz/croc#readme), with browser transfers, stored uploads and shared terminals.
- [Release notes](https://github.com/schollz/croc/releases).
