---
title: Share a folder over HTTP with dufs
description: Serve a folder to a browser or to curl, search it, download it as a zip, receive uploads and ask for a password before anyone can change it.
packages: [dufs]
tested: {dufs: 0.49.0}
updated: 2026-12-30
---
Sometimes you need to pass files to another computer or a phone and do not want to set up a shared drive. dufs turns a folder into a small web server: the other side opens an address in a browser, or uses `curl`, and sees the files. It runs until you stop it.

Know this before the first run. Without options, dufs serves the current folder on port 5000 and on every network interface, so anyone who can reach your machine can read those files. It cannot change them unless you allow it. The examples add `-b 127.0.0.1`, which accepts connections only from your own computer.

## Prepare a folder

The first line installs `curl`, to talk to the server, and `unzip`, used further on. Then comes a folder with two sample files.

```sh
sudo apt-get install -y curl unzip
mkdir -p ~/dufs-demo/share/photos && cd ~/dufs-demo
echo "Meeting at 10" > share/notes.txt
echo "not a real photo" > share/photos/beach.jpg
```

## Share it

Give the folder to serve. The `&` keeps the server in the background, and its messages go to `dufs.log`.

```sh
dufs -b 127.0.0.1 share >dufs.log 2>&1 &
sleep 1
curl -s 'http://127.0.0.1:5000/?simple'
curl -s http://127.0.0.1:5000/notes.txt
```

```text
photos/
notes.txt
Meeting at 10
```

`?simple` asks for a plain list of names. In a browser, `http://127.0.0.1:5000` shows the same folder as a page where you can click to open files.

## Search and download whole folders

Searching and downloading a folder as one file are off by default. Stop the server and start it again with both. `kill %1` ends the program you left in the background:

```sh
kill %1; wait
dufs -b 127.0.0.1 --allow-search --allow-archive share >dufs.log 2>&1 &
sleep 1
curl -s 'http://127.0.0.1:5000/?q=beach&simple'
```

```text
photos/beach.jpg
```

Add `?zip` to the address of a folder to get it compressed. `unzip -Z1` lists what arrived:

```sh
curl -s -o photos.zip 'http://127.0.0.1:5000/photos?zip'
unzip -Z1 photos.zip
```

```text
beach.jpg
```

## Receive files

`--allow-upload` lets visitors add files and folders, from the browser page or with `curl -T`. Here `-w` prints the status code of the answer; 201 means created.

```sh
kill %1; wait
dufs -b 127.0.0.1 --allow-upload share >dufs.log 2>&1 &
sleep 1
echo "from the other side" > report.txt
curl -s -w '%{http_code}\n' -T report.txt http://127.0.0.1:5000/inbox/report.txt
cat share/inbox/report.txt
```

```text
201
from the other side
```

The `inbox` folder did not exist; dufs created it. Uploading cannot replace a file that is already there:

```sh
curl -s -w ' %{http_code}\n' -T report.txt http://127.0.0.1:5000/notes.txt
```

```text
Forbidden: delete is disabled 403
```

Deleting needs `--allow-delete`, and replacing needs it together with `--allow-upload`. The option `-A` allows everything at once. With either one, a visitor can destroy files with no confirmation and no trash to recover them from.

## Ask for a password

An access rule has the form `user:password@/path:rw`, where `rw` means read and write. The rule `@/` lets anyone read without a password. Rules go in a configuration file, so that the password does not appear in the list of running processes. This one is random:

```sh
kill %1; wait
PASS=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
cat > dufs.yaml <<EOF
serve-path: share
bind: 127.0.0.1
allow-upload: true
auth:
  - "ana:$PASS@/:rw"
  - "@/"
EOF
chmod 600 dufs.yaml
dufs -c dufs.yaml >dufs.log 2>&1 &
sleep 1
```

`chmod 600` makes the file readable only by you. Now an upload needs the user and password (`-u`), while reading stays open:

```sh
curl -s -o /dev/null -w '%{http_code}\n' -T report.txt http://127.0.0.1:5000/second.txt
curl -s -w '%{http_code}\n' -u "ana:$PASS" -T report.txt http://127.0.0.1:5000/second.txt
curl -s http://127.0.0.1:5000/second.txt
```

```text
401
201
from the other side
```

Remove the `@/` line if reading should need the password too.

## Open it to your network

To reach the server from another device, leave out `-b` (or the `bind` line) and use the address of your computer. Do it on a network you trust. Plain HTTP is not encrypted, so others on the path can see the files. For an encrypted connection, give a certificate and its key with `--tls-cert` and `--tls-key`.

## Common problems

**`Address in use`.** Another program, perhaps an earlier dufs, holds the port. Choose another with `-p`:

```sh
dufs -b 127.0.0.1 share || echo "status $?"
```

```text
Error: Failed to bind `127.0.0.1:5000`

Caused by:
    Address in use (os error 98)
status 1
```

**The search shows the whole folder.** Without `--allow-search`, dufs ignores `?q=` and returns the normal list.

**403 when uploading or deleting.** That permission is off. The answer says which one, such as `upload is disabled`.

When you finish, stop the server:

```sh
kill %1
```

## Next steps

- [dufs README](https://github.com/sigoden/dufs), with the access rules, the HTTP API and WebDAV.
- `dufs --help` lists the options, including `--hidden` to keep files out of the listing and `--log-file` to save the log.
