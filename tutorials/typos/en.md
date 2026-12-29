---
title: Find and fix spelling mistakes in code with typos
description: Check a whole project for misspelled words, preview the corrections, teach typos your own terms and apply the fixes from the terminal.
packages: [typos]
tested: {typos: 1.53.0}
updated: 2026-12-28
---
A misspelled word in a comment is harmless. In a function name, an error message or the documentation, it spreads: others copy it, and searches for the right word miss it. typos checks the files of a project for common misspellings and can fix them.

It works differently from the spell checker of a text editor. Instead of marking every word that is missing from a dictionary, it looks for known misspellings, also inside names such as `recieveMessage`. That keeps false alarms low, and it also means some mistakes will pass unnoticed. It checks English only. This guide is for anyone who writes code or documentation in a project.

## Set up a sample project

Create a folder with a few mistakes on purpose. The `vendor` folder stands for code copied from elsewhere:

```sh
mkdir -p ~/typos-demo/src ~/typos-demo/vendor && cd ~/typos-demo
cat > README.md <<'EOF'
# Demo project

This tool will recieve a file and seperate its fields.
EOF
cat > src/app.py <<'EOF'
def parse_adress(line):
    return line.split(",")

def recieveMessage(msg):
    nd = msg.get("nd")
    return nd
EOF
echo "teh original text" > vendor/notes.txt
```

## Check a project

With no arguments, `typos` checks the current folder. `--format brief` prints one line per finding, with file, line and column, and `--sort` keeps the files in the same order every time:

```sh
typos --sort --format brief
```

```text
./README.md:3:16: error: `recieve` should be `receive`
./README.md:3:35: error: `seperate` should be `separate`
./src/app.py:1:11: error: `adress` should be `address`
./src/app.py:4:5: error: `recieve` should be `receive`
./src/app.py:5:5: error: `nd` should be `and`
./src/app.py:5:19: error: `nd` should be `and`
./src/app.py:6:12: error: `nd` should be `and`
./vendor/notes.txt:1:1: error: `teh` should be `the`
```

Leave out `--format brief` to see each mistake underlined in its line. In a Git repository, files listed in `.gitignore` are skipped.

## Preview the corrections

Do not apply fixes blindly. `--diff` shows what would change inside the files without touching them:

```sh
typos --sort --diff src
```

```text
--- src/app.py	original
+++ src/app.py	fixed
@@ -1 +1 @@
-def parse_adress(line):
+def parse_address(line):
@@ -4,3 +4,3 @@
-def recieveMessage(msg):
-    nd = msg.get("nd")
-    return nd
+def receiveMessage(msg):
+    and = msg.get("and")
+    return and
```

Two corrections are right and three would break the program: `nd` is a key in the data here, and `and` is a reserved word in Python.

## Teach it your words

A file called `_typos.toml` in the project root holds its settings. Under `extend-words`, a word that maps to itself is accepted as correct. `extend-exclude` lists paths that typos should not read:

```sh
cat > _typos.toml <<'EOF'
[default.extend-words]
nd = "nd"

[files]
extend-exclude = ["vendor/"]
EOF
typos --sort --format brief
```

```text
./README.md:3:16: error: `recieve` should be `receive`
./README.md:3:35: error: `seperate` should be `separate`
./src/app.py:1:11: error: `adress` should be `address`
./src/app.py:4:5: error: `recieve` should be `receive`
```

Commit this file so the whole team gets the same result. When the word to accept is a full name, such as a function from a library, use `[default.extend-identifiers]` instead: it accepts that name and nothing else.

## Apply the fixes

`-w` (write changes) edits the files, and also renames those with a mistake in their name. Do it with your work committed, or at least saved somewhere else, so you can review the changes and undo them:

```sh
typos -w
cat README.md src/app.py
typos && echo "no typos left"
```

```text
# Demo project

This tool will receive a file and separate its fields.
def parse_address(line):
    return line.split(",")

def receiveMessage(msg):
    nd = msg.get("nd")
    return nd
no typos left
```

The key `nd` stays as it was. A renamed function has to be renamed everywhere it is used, so run your tests afterwards, especially if some caller lives outside the folder you fixed.

## Check a single text

A lone `-` reads from the keyboard or a pipe. This checks a commit message before you use it:

```sh
echo "Fix teh parser and update the adress field" | typos --format brief -
```

```text
-:1:5: error: `teh` should be `the`
-:1:31: error: `adress` should be `address`
```

## Common problems

**`-w` leaves some mistakes in place.** When a misspelling has more than one possible correction, typos reports it and lets you choose:

```sh
echo "wich one" > question.txt
typos --format brief -w question.txt
```

```text
question.txt:1:1: error: `wich` should be `which`, `witch`
```

**A check in CI passes although there are mistakes.** `--diff` ends with status 0 when every finding has a single correction. For an automatic check, run `typos` without it, which ends with status 2 when it finds something:

```sh
echo "teh" > question.txt
typos --diff question.txt > /dev/null; echo "with --diff: $?"
typos question.txt > /dev/null; echo "without it: $?"
```

```text
with --diff: 0
without it: 2
```

**`-w` renamed a file.** typos also checks file names, and `-w` corrects them. If a file with the correct name already exists, it is overwritten. `--diff` does not announce renames, but a run without options does:

```sh
rm question.txt
touch src/recieve.py
typos src
```

```text
error: `recieve` should be `receive`
  ╭▸ 
1 │ src/recieve.py
  ╰╴    ━━━━━━━
```

To fix only the contents and leave the names alone, add `--no-check-filenames`:

```sh
typos -w --no-check-filenames src
ls src
```

```text
app.py
recieve.py
```

**Hidden files are not checked.** Files and folders that start with a dot, such as `.github`, are skipped by default. `--hidden` includes them:

```sh
mkdir -p .github && echo "teh" > .github/notes.md
typos --format brief --hidden .github
```

```text
.github/notes.md:1:1: error: `teh` should be `the`
```

## Next steps

- [Configuration reference](https://github.com/crate-ci/typos/blob/main/docs/reference.md), with every setting of `_typos.toml`.
- [Project page and GitHub Action](https://github.com/crate-ci/typos).
