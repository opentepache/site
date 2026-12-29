---
title: Check your code before each commit with prek
description: Set up Git hooks with prek that fix whitespace, validate YAML and check shell scripts every time you commit, using local tools.
packages: [prek]
tested: {prek: 0.6.2}
updated: 2026-12-28
---
A Git hook is a program that Git runs at a given moment, for instance right before saving a commit. prek manages those hooks from one file in the repository, so that whitespace, broken YAML or a risky line in a script are caught before they enter the history. It reads the configuration of `pre-commit`, another hook manager, and also has its own format, `prek.toml`.

This guide is for anyone who works with Git and wants the same checks on every commit. The examples use hooks built into prek and ShellCheck, a program that reviews shell scripts, installed with APT. Nothing else is downloaded.

## Prepare a repository

Install ShellCheck from your distribution, which needs `sudo`, and create an empty repository:

```sh
sudo apt-get install -y shellcheck
mkdir -p ~/prek-demo && cd ~/prek-demo
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
```

## Choose the hooks

The file lists hook sources. `builtin` hooks come inside prek. `local` hooks are defined by you: here `language = "system"` means "run the program already installed", and `types = ["shell"]` passes it shell scripts only.

```sh
cat > prek.toml <<'EOF'
[[repos]]
repo = "builtin"
hooks = [
  { id = "trailing-whitespace" },
  { id = "end-of-file-fixer" },
  { id = "check-yaml" },
]

[[repos]]
repo = "local"
hooks = [
  { id = "shellcheck", name = "shellcheck", entry = "shellcheck", language = "system", types = ["shell"] },
]
EOF
prek validate-config prek.toml
```

```text
success: All configs are valid
```

## Turn them on and commit

`install` writes the script that Git will call before each commit. It applies to this clone only, so each person runs it once:

```sh
prek install
```

```text
Installed Git hook at `.git/hooks/pre-commit`
```

Now create a script with an unquoted variable and a YAML file with trailing spaces and no final newline:

```sh
printf '#!/bin/bash\nrm $1\n' > clean.sh
printf 'name: demo   \nport: 8080' > app.yaml
git add .
git commit -m "Add settings"
```

```text
trim trailing whitespace.................................................Failed
- hook id: trailing-whitespace
- description: Trims trailing whitespace
- exit code: 1
- files were modified by this hook

  Fixing app.yaml
fix end of files.........................................................Failed
- hook id: end-of-file-fixer
- description: Ensures that a file is either empty, or ends with one newline
- exit code: 1
- files were modified by this hook

  Fixing app.yaml
check yaml...............................................................Passed
shellcheck...............................................................Failed
- hook id: shellcheck
- exit code: 1

  In clean.sh line 2:
  rm $1
     ^-- SC2086 (info): Double quote to prevent globbing and word splitting.

  Did you mean: 
  rm "$1"

  For more information:
    https://www.shellcheck.net/wiki/SC2086 -- Double quote to prevent globbing ...
```

The commit is not created. The first two hooks fixed `app.yaml` themselves, and report it as a failure so that you can look at the change. ShellCheck only explains what is wrong, and you fix it.

Correct the script, add the files again so the fixes are included, and commit:

```sh
printf '#!/bin/bash\nrm -- "$1"\n' > clean.sh
git add .
git commit -q -m "Add settings"
```

```text
trim trailing whitespace.................................................Passed
fix end of files.........................................................Passed
check yaml...............................................................Passed
shellcheck...............................................................Passed
```

## Run the checks by hand

Without arguments, `prek run` checks the files you have added to the commit. `--all-files` checks every tracked file, which is useful the first time on an existing project. A hook name limits the run to that hook:

```sh
prek run --all-files
prek run shellcheck --all-files
```

You can test a file as soon as you add it, without waiting for the commit. This one is broken:

```sh
printf 'x: [1\n' > new.yaml
git add new.yaml
prek run check-yaml
```

```text
check yaml...............................................................Failed
- hook id: check-yaml
- description: Checks YAML files for parseable syntax
- exit code: 1

  new.yaml: Failed to yaml decode (unclosed bracket '[' at line 1, column 4)
```

## Skip a check once

The `SKIP` variable takes the names of hooks to leave out, separated by commas. The others still run:

```sh
SKIP=check-yaml git commit -q -m "WIP"
```

`git commit --no-verify` skips all of them. Use either only when you know why the check fails, because the file stays wrong.

## Add hooks from other repositories

prek can also fetch hooks published by others. You give the address and a fixed version in `rev`:

```toml
[[repos]]
repo = "https://github.com/pre-commit/pre-commit-hooks"
rev = "v6.0.0"
hooks = [{ id = "check-merge-conflict" }]
```

Running those hooks downloads code from that repository and executes it on your computer. If a hook needs a language such as Python, prek can download that too, outside APT, into `~/.cache/prek`. Add only sources you trust. `prek update` moves each `rev` to a newer version; review the change before committing it.

## Common problems

**A new file is not checked.** By default prek looks at the files added to Git. Here `draft.yaml` is broken, but not added yet:

```sh
printf 'y: [2\n' > draft.yaml
prek run check-yaml
```

```text
check yaml...........................................(no files to check)Skipped
```

**The commit still fails after a hook fixed a file.** The fix is in your folder but not in the commit. Run `git add` again.

**prek cannot update itself.** Updates come through APT, so this command ends with an error:

```sh
prek self update
```

```text
error: Self-update is only available for prek binaries installed via the standalone installation scripts.
hint: If you installed prek with pip, brew, or another package manager, update prek with `pip install --upgrade`, `brew upgrade`, or similar.
```

**You want to remove the hook.** This deletes the script that `install` wrote and keeps your configuration:

```sh
prek uninstall
```

```text
Uninstalled `pre-commit`
```

## Next steps

- [prek documentation](https://prek.j178.dev/), with the full configuration.
- [Built-in hooks](https://prek.j178.dev/built-in-hooks/) and their options.
