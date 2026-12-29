---
title: Find passwords and keys in your code with gitleaks
description: Scan folders and git history for secrets with gitleaks, block them before a commit, silence false positives and add your own rule.
packages: [gitleaks]
tested: {gitleaks: 8.30.1}
updated: 2026-12-28
---
A password or an API key written into a file is easy to commit by accident, and it stays in the history after you delete the line. gitleaks searches files and commits for text that looks like a secret. It works on your computer: you need git and no account.

This guide is for anyone who keeps code in git. You will scan a folder and its history, stop a commit that carries a secret, and tell gitleaks what to overlook.

## Set up a practice repository

The commands below create a small repository with a made-up key. The key is random, generated on the spot, so it opens nothing. Run the whole guide in the same terminal, because later steps reuse the `TOKEN` variable.

```sh
mkdir -p ~/gitleaks-demo && cd ~/gitleaks-demo
git init -q -b main
git config user.name "Demo"
git config user.email demo@example.com
TOKEN=$(head -c 24 /dev/urandom | base64 | tr -d '+/=')
printf 'host = "db.example.com"\napi_key = "%s"\n' "$TOKEN" > settings.py
git add settings.py
git commit -qm "Add settings"
```

## Scan a folder

`gitleaks dir` reads the files as they are now. `--verbose` shows each finding, and `--redact` hides the secret so it does not end up in your screen or your logs. `--no-banner` and `--no-color` keep the output plain.

```sh
gitleaks dir --no-banner --no-color --redact --verbose .
```

```text
Finding:     api_key = "REDACTED"
Secret:      REDACTED
RuleID:      generic-api-key
Entropy:     4.481728
File:        settings.py
Line:        2
Fingerprint: settings.py:generic-api-key:2

…
```

`RuleID` is the pattern that matched, here the generic one for keys. `Entropy` measures how random the text is. The `Fingerprint` identifies this finding and is useful further down. When there are findings, gitleaks ends with status 1, so a script or a CI job stops.

Now fix the file, as you would in a real project, and scan again:

```sh
sed -i 's/^api_key.*/api_key = os.environ["API_KEY"]/' settings.py
git commit -qam "Read the key from the environment"
gitleaks dir --no-banner --no-color .
```

```text
…
5:33AM INF no leaks found
```

## Search the history

The folder is clean, but the first commit still has the key. `gitleaks git` reads the changes of every commit, in all branches:

```sh
gitleaks git --no-banner --no-color --redact --verbose .
```

```text
Finding:     api_key = "REDACTED"
…
File:        settings.py
Line:        2
Commit:      5189f932cb785a43dcd70d3492d0aa18ee7c82dc
Author:      Demo
…
5:33AM WRN leaks found: 1
```

Your commit hashes and dates will differ. If the secret is real, revoke it and create a new one before anything else: rewriting the history does not reach the copies others already have.

For a file that another program can read, use `--report-path`. The format is JSON unless you choose another with `--report-format`, such as `csv` or `sarif`. Keep `--redact`, or the report holds the secrets in clear text.

```sh
gitleaks git --no-banner --no-color --redact --report-path report.json .
grep -E '"(RuleID|File|Commit)"' report.json
```

```text
…
  "RuleID": "generic-api-key",
  "File": "settings.py",
  "Commit": "5189f932cb785a43dcd70d3492d0aa18ee7c82dc",
```

To check only the commits of a branch, pass a git range, for example `--log-opts="main..HEAD"`.

## Stop a secret before the commit

A git hook is a script that git runs at a given moment. This one, `pre-commit`, runs gitleaks on what you have staged with `git add`. If it finds something, git does not create the commit. The command writes over any `pre-commit` hook that exists, so look first in a project of your own.

```sh
cat > .git/hooks/pre-commit <<'EOF'
#!/bin/sh
exec gitleaks git --pre-commit --staged --no-banner --no-color --redact --verbose
EOF
chmod +x .git/hooks/pre-commit
echo "api_key = \"$TOKEN\"" > test_settings.py
git add test_settings.py
git commit -m "Add test settings"
git log --oneline
```

```text
…
File:        test_settings.py
Line:        1
…
d60d817 Read the key from the environment
5189f93 Add settings
```

The log still has two commits: the third one was rejected. The hook lives in your copy of the repository only, so each person has to add it.

## Tell gitleaks what to overlook

Some findings are harmless, such as a key that exists only for tests. A `gitleaks:allow` comment on the same line makes gitleaks skip it:

```sh
sed -i 's/$/  # gitleaks:allow/' test_settings.py
git add test_settings.py
git commit -qm "Add test settings"
git log --oneline -1
```

```text
…
12c992e Add test settings
```

For the key already in the history you cannot add a comment. Put its fingerprint in a `.gitleaksignore` file at the root of the project. Read each line before you add it; here the only finding is the one we know.

```sh
gitleaks git --no-banner --no-color --redact --verbose . | grep Fingerprint
gitleaks git --no-banner --no-color --redact --verbose . | grep Fingerprint | awk '{print $2}' >> .gitleaksignore
gitleaks git --no-banner --no-color .
```

```text
…
Fingerprint: 5189f932cb785a43dcd70d3492d0aa18ee7c82dc:settings.py:generic-api-key:2
…
5:33AM INF no leaks found
```

## Add your own rule

Your company may use a token format that gitleaks does not know. A `.gitleaks.toml` file adds rules; `useDefault` keeps the ones that come with the program. `regex` is the pattern of the token and `keywords` lists a text that the file must contain before the pattern is tried.

```sh
echo "acme_$(head -c 8 /dev/urandom | od -An -tx1 | tr -d ' \n')" > deploy.txt
cat > .gitleaks.toml <<'EOF'
[extend]
useDefault = true

[[rules]]
id = "acme-token"
description = "Acme internal token"
regex = '''acme_[0-9a-f]{16}'''
keywords = ["acme_"]
EOF
gitleaks dir --no-banner --no-color --redact --verbose .
```

```text
Finding:     REDACTED
Secret:      REDACTED
RuleID:      acme-token
…
File:        deploy.txt
…
```

## Common problems

**It says `no leaks found` but scanned nothing.** `gitleaks git` needs a repository. Outside one it prints an error and still ends with status 0, so in a script check where you run it:

```sh
mkdir -p ~/no-repo && cd ~/no-repo
gitleaks git --no-banner --no-color .
cd ~/gitleaks-demo
```

```text
5:33AM ERR [git] fatal: not a git repository (or any of the parent directories): .git
…
5:33AM INF no leaks found
```

**A secret you have not committed is missing from the history scan.** `gitleaks git` reads commits. Use `gitleaks dir` for files on disk, or add `--pre-commit` to check changes you have not staged; with `--staged` as well, it checks the staged ones.

**An ignored finding comes back with `gitleaks dir`.** The fingerprint of a history finding starts with the commit hash, and the one from a folder scan does not. A line without the hash covers both scans, but it also silences that finding in every commit.

## Next steps

- [gitleaks documentation](https://github.com/gitleaks/gitleaks#readme), with the configuration format and the allowlists.
- [Default rules](https://github.com/gitleaks/gitleaks/blob/master/config/gitleaks.toml), to see what it looks for.
