---
title: Check GitHub Actions workflows with actionlint and zizmor
description: Find mistakes and security problems in your GitHub Actions workflows before pushing them, and fix the most common ones from the terminal.
packages: [actionlint, zizmor]
tested: {actionlint: 1.7.12, zizmor: 1.33.1}
updated: 2026-12-28
---
A workflow with a typo only fails after you push it, and one that is open to abuse may not fail at all. Two tools read the files under `.github/workflows` without running them. actionlint looks for mistakes: unknown keys, broken expressions, jobs that depend on jobs that do not exist. zizmor looks for security problems.

This guide is for people who write or review workflows. You need git and, for one step, a network connection. No GitHub account is needed.

About your data: both tools work on your machine. zizmor can also ask the GitHub API for extra checks, and it does so when `GH_TOKEN`, `GITHUB_TOKEN` or `ZIZMOR_GITHUB_TOKEN` is set in your environment. The `--offline` option used here prevents that.

## Set up a workflow with mistakes

The first line makes sure that git and ShellCheck, which one of the checks uses, are installed with APT. The file has several problems on purpose:

```sh
sudo apt-get install -y git shellcheck
mkdir -p ~/checks-demo/.github/workflows && cd ~/checks-demo
git init -q
cat > .github/workflows/ci.yml <<'EOF'
name: CI
on:
  push:
    branch: main
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Show title
        run: echo "${{ github.event.pull_request.title }}"
      - name: List files
        run: |
          for f in $(ls *.md); do echo $f; done

  report:
    needs: tests
    runs-on: ubuntu-latest
    steps:
      - run: echo "done"
EOF
```

## Find mistakes with actionlint

Run it from anywhere inside the project and it finds the workflows on its own. `-oneline` prints one error per line:

```sh
actionlint -oneline
```

```text
.github/workflows/ci.yml:4:5: unexpected key "branch" for "push" section. expected one of "branches", … [syntax-check]
.github/workflows/ci.yml:13:24: "github.event.pull_request.title" is potentially untrusted. … [expression]
.github/workflows/ci.yml:15:9: shellcheck reported issue in this script: SC2035:info:1:15: Use ./*glob* or -- *glob* so names with dashes won't become options [shellcheck]
.github/workflows/ci.yml:15:9: shellcheck reported issue in this script: SC2045:error:1:10: Iterating over ls output is fragile. Use globs [shellcheck]
.github/workflows/ci.yml:15:9: shellcheck reported issue in this script: SC2086:info:1:30: Double quote to prevent globbing and word splitting [shellcheck]
.github/workflows/ci.yml:18:3: job "report" needs job "tests" which does not exist in this workflow [job-needs]
```

Each line gives the file, line and column, the problem and, in brackets, the kind of check. Those marked `shellcheck` come from ShellCheck, a separate checker for shell scripts that actionlint applies to `run` steps.

Fix the misspelled key, the job name and the loop. Then run actionlint again, this time without `-oneline`, to see the offending line:

```sh
sed -i 's/branch: main/branches: [main]/; s/needs: tests/needs: test/' .github/workflows/ci.yml
sed -i 's/for f in .*/for f in *.md; do echo "$f"; done/' .github/workflows/ci.yml
actionlint
```

```text
.github/workflows/ci.yml:13:24: "github.event.pull_request.title" is potentially untrusted. … [expression]
   |
13 |         run: echo "${{ github.event.pull_request.title }}"
   |                        ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
```

The title of a pull request is written by whoever opens it. GitHub pastes it into the script before running it, so a crafted title becomes commands.

## Look for security problems with zizmor

Give zizmor the project folder. `-q` hides its progress messages:

```sh
zizmor --offline -q .
```

```text
…
error[template-injection]: code injection via template expansion
  --> ./.github/workflows/ci.yml:13:24
   |
13 |         run: echo "${{ github.event.pull_request.title }}"
   |         ---            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ may expand into attacker-controllable code
   |         |
   |         this run block
   |
   = note: audit confidence → High
   = note: this finding has an auto-fix
   = help: audit documentation → https://docs.zizmor.sh/audits/#template-injection

error[unpinned-uses]: unpinned action reference
  --> ./.github/workflows/ci.yml:11:15
   |
11 |       - uses: actions/checkout@v7
   |               ^^^^^^^^^^^^^^^^^^^ action is not pinned to a hash (required by blanket policy)
   |
   = note: audit confidence → High
   = help: audit documentation → https://docs.zizmor.sh/audits/#unpinned-uses

9 findings (3 suppressed, 2 unsafe fixes): 0 informational, 1 low, 3 medium, 2 high
```

The output starts with findings about permissions and credentials, cut here. Each finding has a name, a place, a confidence level and a link that explains it. In the last line, *suppressed* findings are those that only stricter modes such as `--pedantic` show.

## Let zizmor fix what it can

Some findings have an automatic fix. zizmor edits your files to apply it, in a feature it still marks as experimental, so record their current state first, here with `git add`. A plain `--fix` applies only the fixes considered safe. The two available here are marked unsafe, meaning they could change how the workflow behaves, so they need `--fix=all`. `git diff` then shows what changed:

```sh
git add .
zizmor --offline -q --fix=all .
git diff
```

```text
…
       - uses: actions/checkout@v7
+        with:
+          persist-credentials: false
       - name: Show title
-        run: echo "${{ github.event.pull_request.title }}"
+        run: echo "${GITHUB_EVENT_PULL_REQUEST_TITLE}"
+        env:
+          GITHUB_EVENT_PULL_REQUEST_TITLE: ${{ github.event.pull_request.title }}
…
```

The title now reaches the script through an environment variable, so the shell treats it as text. `persist-credentials: false` stops the checkout step from leaving the Git token available to later steps. Read every change before committing it: a later step that pushes to the repository would need that token.

## Finish the rest by hand

Two things remain. A tag such as `v7` can be moved to other code, while a commit hash always points to the same one. Ask the action's repository which commit a tag stands for. Here `v7.0.1` is the release that `v7` pointed to when this was tested:

```sh
git ls-remote https://github.com/actions/checkout refs/tags/v7.0.1
```

```text
3d3c42e5aac5ba805825da76410c181273ba90b1	refs/tags/v7.0.1
```

In some repositories the tag has a hash of its own, different from the commit. To rule that out, add `'refs/tags/v7.0.1^{}'` to the end of the command: if a second line appears, use the hash on that one.

The other is `permissions`, which limits what the workflow token can do. Reading the code is enough here:

```sh
sed -i 's|checkout@v7$|checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1|' .github/workflows/ci.yml
sed -i 's/^jobs:/permissions:\n  contents: read\n\njobs:/' .github/workflows/ci.yml
zizmor --offline -q . && actionlint
```

```text
No findings to report. Good job! (3 suppressed)
```

actionlint prints nothing when there is nothing to report.

## Accept a finding and write down why

Sometimes you know a finding does not apply. `pull_request_target` runs with more rights than `pull_request`, and zizmor flags it even when the job is harmless:

```sh
cat > .github/workflows/label.yml <<'EOF'
name: Label
on:
  pull_request_target:

permissions: {}

jobs:
  hello:
    runs-on: ubuntu-latest
    steps:
      - run: echo "New pull request"
EOF
zizmor --offline -q .
```

```text
error[dangerous-triggers]: use of fundamentally insecure workflow trigger
 --> ./.github/workflows/label.yml:3:3
  |
3 |   pull_request_target:
  |   ^^^^^^^^^^^^^^^^^^^ pull_request_target is almost always used insecurely
…
```

A `zizmor: ignore[...]` comment on the flagged line silences that one finding. Add the reason, for whoever reads it later:

```sh
sed -i 's/  pull_request_target:/& # zizmor: ignore[dangerous-triggers] no fork code runs/' .github/workflows/label.yml
zizmor --offline -q .
```

```text
No findings to report. Good job! (1 ignored, 5 suppressed)
```

## Common problems

**actionlint says `no project was found`.** It looks for `.github/workflows` in a Git repository, from the current folder upwards. Move into the project, or pass the files as arguments: `actionlint ci.yml`.

**Your own runner label is unknown.** actionlint only knows the labels of GitHub runners:

```sh
cat > .github/workflows/gpu.yml <<'EOF'
name: GPU
on: push
jobs:
  train:
    runs-on: gpu-large
    steps:
      - run: echo "training"
EOF
actionlint -oneline
```

```text
.github/workflows/gpu.yml:5:14: label "gpu-large" is unknown. available labels are "windows-latest", … [runner-label]
```

Declare yours in `.github/actionlint.yaml`:

```sh
cat > .github/actionlint.yaml <<'EOF'
self-hosted-runner:
  labels:
    - gpu-large
EOF
actionlint && echo "no errors"
```

```text
no errors
```

**A script stops because zizmor returns 11, 12, 13 or 14.** Those statuses mean there are findings, and tell the highest severity: informational, low, medium or high. `--min-severity high` reports only the serious ones, and `--no-exit-codes` makes findings return 0.

## Next steps

- [zizmor documentation](https://docs.zizmor.sh/), with every audit and how to configure it.
- [Checks made by actionlint](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md).
- [GitHub advice on secure workflows](https://docs.github.com/en/actions/reference/security/secure-use).
