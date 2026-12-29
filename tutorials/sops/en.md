---
title: Keep secrets encrypted in your repository with sops
description: Encrypt YAML and env files with sops and an age key, read and change single values, and pass secrets to a program without saving them.
packages: [sops]
tested: {sops: 3.13.3}
updated: 2026-12-28
---
Passwords and tokens often end up in a configuration file that cannot go into version control. sops encrypts the values of that file and leaves the names readable. You can commit it, see in a diff which entry changed, and decrypt it only where the private key is.

This guide uses age, a small encryption program that Debian and Ubuntu ship, so you need no cloud account. sops also works with PGP and with the key services of several cloud providers. One thing to know first: `sops --version` asks GitHub whether there is a newer release. Add `--disable-version-check` if you do not want that request.

## Create a key and a rule

Install age with APT, make a practice folder and generate a key pair:

```sh
sudo apt-get install -y age
mkdir -p ~/sops-demo && cd ~/sops-demo
mkdir -p ~/.config/sops/age
age-keygen -o ~/.config/sops/age/keys.txt
```

The file `keys.txt` holds the private key, and sops looks for it in that place on its own. Anyone who has it can read your secrets, and without it you cannot. Keep a copy somewhere safe and never commit it. If the file already exists, `age-keygen` refuses to overwrite it, and you can keep using yours.

A `.sops.yaml` file in the project says which public key to use for which files. `age-keygen -y` prints the public key that matches the private one. `path_regex` is a pattern for file names: here it covers `secrets.yaml` and `secrets.env`.

```sh
PUBLIC_KEY=$(age-keygen -y ~/.config/sops/age/keys.txt)
cat > .sops.yaml <<EOF
creation_rules:
  - path_regex: secrets\.(yaml|env)\$
    age: $PUBLIC_KEY
EOF
cat > secrets.yaml <<'EOF'
# Credentials for the demo service
db:
  host: db.example.com
  user: demo
  password: change-me-please
EOF
```

## Encrypt the file

`--in-place` replaces the file with its encrypted version. Without it, sops prints the result and leaves the file as it was.

```sh
sops encrypt --in-place secrets.yaml
grep -A 3 '^db:' secrets.yaml | cut -c 1-60
sops filestatus secrets.yaml
```

`cut` only shortens the lines for the screen. Your encrypted text will differ:

```text
db:
    host: ENC[AES256_GCM,data:roSMkppcCSBxMOfokyQ=,iv:q9+vtI
    user: ENC[AES256_GCM,data:PvR2FA==,iv:NtercU7MuJYsaUJ732
    password: ENC[AES256_GCM,data:S/o8t6F5gP1HsO+andVNqg==,i
{"encrypted":true}
```

The names `host`, `user` and `password` stay visible, so do not put secrets in names. Comments are encrypted too. At the end of the file sops adds a `sops` block: it holds the key that encrypts the values, itself locked with your public key, and a checksum of the contents.

## Read the secrets

`decrypt` prints the clear text and does not touch the file. `--extract` returns a single value, written as a path of names between brackets:

```sh
sops decrypt secrets.yaml
sops decrypt --extract '["db"]["password"]' secrets.yaml
```

```text
# Credentials for the demo service
db:
    host: db.example.com
    user: demo
    password: change-me-please
change-me-please
```

The last line is the value alone. sops adds no line break after it, so your prompt may appear stuck to it. sops rewrites YAML with four spaces of indentation.

## Change a value

To edit by hand, `sops edit` opens the decrypted file in the editor named in the `SOPS_EDITOR` or `EDITOR` variable, and encrypts it again when you close it:

```sh norun
sops edit secrets.yaml
```

For scripts, `set` changes or adds one entry. The new value is written in JSON, so text goes between double quotes. With `--value-stdin` it arrives through a pipe and does not show up in the list of running processes. With a real secret, take it from a file or another program, because `echo` with the value typed in stays in your shell history.

```sh
echo '"new-value-for-db"' | sops set --value-stdin secrets.yaml '["db"]["password"]'
sops set secrets.yaml '["db"]["port"]' 5432
sops decrypt secrets.yaml
```

```text
# Credentials for the demo service
db:
    host: db.example.com
    user: demo
    password: new-value-for-db
    port: 5432
```

## Give the secrets to a program

`exec-env` decrypts a file and runs a command with each entry as an environment variable. The clear text is never written to disk. It works with flat files, such as the `.env` format; one with nested entries, like `secrets.yaml`, is rejected:

```sh
echo 'API_TOKEN=demo-token-value' > secrets.env
sops encrypt --in-place secrets.env
sops exec-env secrets.env 'echo "The token is $API_TOKEN"'
```

```text
The token is demo-token-value
```

The single quotes matter: they let the command started by sops read the variable, not your current shell. For a program that expects a configuration file, `sops exec-file` hands it a temporary one; write `{}` in the command where the path goes.

## Give a colleague access

Each person has their own key, and you only need the public one. Here a second key stands in for a colleague. Add it to the rule, separated by a comma, and run `updatekeys` to apply the rule to a file that is already encrypted. `--yes` skips the confirmation question; leave it out to review the change first. Repeat it for `secrets.env` if that person needs it too.

```sh
age-keygen -o colleague.key
SECOND_KEY=$(age-keygen -y colleague.key)
sed -i "s/age: .*/age: $PUBLIC_KEY,$SECOND_KEY/" .sops.yaml
sops updatekeys --yes secrets.yaml
SOPS_AGE_KEY_FILE=colleague.key sops decrypt --extract '["db"]["host"]' secrets.yaml
```

The last command decrypts with the second key only:

```text
db.example.com
```

Removing a key from the rule does not undo past access: that person may have kept the values or an old copy of the file. Change the passwords themselves.

## Common problems

**`no matching creation rules found`.** The file name does not match any `path_regex` in `.sops.yaml`. Rename the file or widen the pattern.

```sh
echo 'token: demo' > other.yaml
sops encrypt other.yaml
```

```text
error loading config: no matching creation rules found
```

**`MAC mismatch`.** Someone changed the encrypted file outside sops, for example by deleting a line or while solving a merge conflict. Recover the previous version from version control and make the change with `sops edit` or `sops set`. To see it on a copy:

```sh
cp secrets.yaml broken.yaml
sed -i '/^ *user:/d' broken.yaml
sops decrypt broken.yaml 2>&1 | cut -c 1-40
```

```text
MAC mismatch. File has D1C26B84180590494
```

**`Failed to get the data key required to decrypt the SOPS file`.** sops found no private key that matches the file. Check that `keys.txt` is in `~/.config/sops/age/`, or point to another file with the `SOPS_AGE_KEY_FILE` variable.

## Next steps

- [sops documentation](https://getsops.io/docs/), with the other key types and file formats.
- [age](https://github.com/FiloSottile/age), including how to use SSH keys.
