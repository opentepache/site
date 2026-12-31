---
title: Find leaked passwords and tokens with betterleaks
description: Scan folders and Git history for secrets, save a report that hides them and stop a commit that contains one, all on your own machine.
packages: [betterleaks]
tested: {betterleaks: 2.0.3}
updated: 2026-12-30
---
A token or password written into a file is easy to commit and hard to take back: it stays in the Git history after you delete the line. `betterleaks` looks for text that has the shape of a secret, in folders, in repositories or in whatever you pipe into it.

This guide is for you if you write code or look after repositories and want a check before something leaves your machine. The scans below work locally. The `--validate` and `--analyze` options, which are off unless you add them, send each secret found to its provider to ask whether it still works, so do not use them without permission to do so. You need Git for the second half.

## Prepare some examples

You need something to find. The fake GitHub token below is built from two pieces, so no file of this guide holds it whole. It goes into a plain folder and into a repository, where a second commit deletes it.

```sh
mkdir -p ~/leaks-demo/app && cd ~/leaks-demo
part1='ghp_q7Rk2mXv9TzLb4Wn'
part2='Yp3Hc8Jd5Gf1Sa6Ue0Io'
printf 'API_HOST=api.example.com\nGITHUB_TOKEN=%s%s\n' "$part1" "$part2" > app/settings.env
git init -q -b main shop && cd shop
git config user.name "Ana"
git config user.email "ana@example.com"
cp ../app/settings.env .
git add settings.env && git commit -qm "Add settings"
sed -i /GITHUB_TOKEN/d settings.env
git commit -qam "Remove token"
cd ..
```

## Check a folder

`fs` reads the files of a folder as they are now. `--no-banner` leaves out the drawing shown at the start.

```sh
betterleaks fs app --no-banner
```

```text
…
┌─github-pat──○
│
│ 2 │ GITHUB_TOKEN=ghp_…
│
│   path ............ app/settings.env
│   confidence ...... HIGH
…
… WRN leaks found: 1
```

Here the token is cut short; on your screen it appears complete. `github-pat` is the name of the rule that matched, `2` is the line and `confidence` says how sure the rule is.

## Search the whole history

In the repository the line is gone from the file. `git` reads the commits, not only the current files.

```sh
betterleaks git shop --redact --no-banner
```

```text
…
│ 2 │ GITHUB_TOKEN=REDACTED
…
│   path ............ settings.env
…
│   git.message .............. Add settings
│   git.sha .................. …
…
… WRN leaks found: 1
```

`--redact` hides the secret on screen, which matters in shared logs. The `git.` lines tell you which commit added it and who wrote it.

Deleting the line or rewriting history does not make a published token safe. Revoke it at the service that issued it and create a new one.

## Save a report

`-o` writes the findings to a file ending in `.json` or `.jsonl`. Add `--redact` so the report does not become a second leak.

```sh
betterleaks git shop --redact --no-banner --silent -o report.json
grep -E '"(rule_id|path|start_line|value)"' report.json
```

```text
…
  "rule_id": "github-pat",
…
   "value": "REDACTED",
…
   "path": "settings.env",
   "start_line": 2,
…
```

`--silent` stops the findings from being printed. The command ends with status 1 when it finds something and 0 when it does not, so scripts can act on it.

## Stop a commit that contains a secret

A hook is a script that Git runs at a given moment. The one in `.git/hooks/pre-commit` runs before each commit and cancels it if it fails. This one sends the changes you have staged to `betterleaks stdin`. The extra `git diff` options keep your Git settings from changing the format.

```sh
cat > shop/.git/hooks/pre-commit <<'EOT'
#!/bin/bash
set -o pipefail
git diff --cached --no-ext-diff --no-textconv --no-color --src-prefix=a/ --dst-prefix=b/ |
  betterleaks stdin --git-diff --redact --no-banner
EOT
chmod +x shop/.git/hooks/pre-commit
cp app/settings.env shop/local.env
cd shop
git add local.env
git commit -m "Add local settings"
git log --oneline
```

```text
…
│   path ............ local.env
…
… WRN leaks found: 1
… Remove token
… Add settings
```

The new commit is not in the log. The hook lives only in your copy of the repository, and `git commit --no-verify` skips it, so treat it as a help, not as a barrier.

## Ignore a value that is not a secret

Test data can look like a secret. If you can edit the line, add the text `betterleaks:allow` to it, normally as a comment. Otherwise, save the fingerprint of the value, which is a hash that identifies it without storing it, and pass that file with `--ignore-file`. It is never read on its own.

```sh
printf '%s%s' "$part1" "$part2" | betterleaks fingerprint > .betterleaksignore
git commit -m "Add local settings" --no-verify -q
betterleaks git . --ignore-file .betterleaksignore --no-banner
```

```text
…
… INF no leaks found
```

`printf '%s'` matters here: a line break at the end, as `echo` adds, gives another fingerprint. The JSON report also holds it, in the `fingerprint` field. `--no-verify` is used only because the value is fake; to make the hook accept it too, add the same `--ignore-file` option to its last line.

## Common problems

**`multiple targets must all be existing local paths`.** You typed a command that does not exist, such as `betterleaks dir .`, so both words were read as paths. Use `fs` for folders.

**The same secret shows up in odd files.** `fs` on a repository also reads the files inside `.git`.

```sh
betterleaks fs . --redact --no-banner
```

```text
…
│   path ............ ./.git/objects/…
…
```

Use `git` for repositories.

**Your settings are not applied.** A configuration file in the folder you scan is not loaded. Pass it with `--config`.

## Next steps

- [betterleaks documentation](https://github.com/betterleaks/betterleaks/tree/main/docs), with scanning options and how to write rules.
- `betterleaks config show ids` lists the rules in use.
- [GitHub's guide on removing sensitive data](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/removing-sensitive-data-from-a-repository), for the history.
