---
title: Format your shell scripts with shfmt
description: Preview and apply a consistent format to shell scripts, save your style in the project and check it before you commit.
packages: [shfmt]
tested: {shfmt: 3.15.0}
updated: 2026-12-28
---
Shell scripts tend to mix indentation styles and spacing, more so when several people edit them. shfmt rewrites them in one consistent format, so reviews show real changes and not spaces. It reads POSIX shell, Bash and other dialects. It changes how the code looks and does not run it.

This guide is for you if you keep scripts in a project and want them to look alike.

## Create two untidy scripts

One script has uneven indentation. The other has no `.sh` extension, only a first line that names its shell.

```sh
mkdir -p ~/shfmt-demo/scripts && cd ~/shfmt-demo
cat > scripts/backup.sh <<'EOF'
#!/usr/bin/env bash
if [ -z "$1" ];then
      echo "missing folder">&2
  exit 1
fi
for f in "$1"/*; do
case $f in
*.log) continue;;
*) echo "$f";   ;;
esac
done
function count {   ls "$1"|wc -l ; }
EOF
printf '#!/bin/sh\necho   hello\n' > scripts/greet
```

## See what would change

The `-d` option prints a diff and leaves the files as they are. Given a folder, shfmt looks for shell scripts inside it, by extension or by that first line.

```sh
shfmt -d scripts
```

```text
diff scripts/backup.sh.orig scripts/backup.sh
--- scripts/backup.sh.orig
+++ scripts/backup.sh
@@ -1,12 +1,12 @@
 #!/usr/bin/env bash
-if [ -z "$1" ];then
-      echo "missing folder">&2
-  exit 1
+if [ -z "$1" ]; then
+	echo "missing folder" >&2
+	exit 1
 fi
 for f in "$1"/*; do
-case $f in
-*.log) continue;;
-*) echo "$f";   ;;
-esac
+	case $f in
+	*.log) continue ;;
+	*) echo "$f" ;;
+	esac
 done
-function count {   ls "$1"|wc -l ; }
+function count { ls "$1" | wc -l; }
diff scripts/greet.orig scripts/greet
--- scripts/greet.orig
+++ scripts/greet
@@ -1,2 +1,2 @@
 #!/bin/sh
-echo   hello
+echo hello
```

## Save your style in the project

By default shfmt indents with tabs. To try another style, `-i 2` indents with two spaces and `-ci` also indents the branches of `case`. Instead of typing them every time, write them in an `.editorconfig` file, which many editors read too. The `root = true` line stops the search in parent folders, and `[scripts/**]` applies the settings to everything inside `scripts`.

```sh
cat > .editorconfig <<'EOF'
root = true

[scripts/**]
indent_style = space
indent_size = 2
case_indent = true
EOF
shfmt -d scripts/backup.sh
```

```text
diff scripts/backup.sh.orig scripts/backup.sh
--- scripts/backup.sh.orig
+++ scripts/backup.sh
@@ -1,12 +1,12 @@
 #!/usr/bin/env bash
-if [ -z "$1" ];then
-      echo "missing folder">&2
+if [ -z "$1" ]; then
+  echo "missing folder" >&2
   exit 1
 fi
 for f in "$1"/*; do
-case $f in
-*.log) continue;;
-*) echo "$f";   ;;
-esac
+  case $f in
+    *.log) continue ;;
+    *) echo "$f" ;;
+  esac
 done
-function count {   ls "$1"|wc -l ; }
+function count { ls "$1" | wc -l; }
```

## Apply the format

The `-w` option writes the result into the files, replacing their contents. Review the diff first, and have your work committed if the folder uses Git, so you can go back.

```sh
shfmt -w scripts
cat scripts/backup.sh
```

```text
#!/usr/bin/env bash
if [ -z "$1" ]; then
  echo "missing folder" >&2
  exit 1
fi
for f in "$1"/*; do
  case $f in
    *.log) continue ;;
    *) echo "$f" ;;
  esac
done
function count { ls "$1" | wc -l; }
```

## Check the format automatically

The `-l` option lists the files that differ. It ends with a failure status when there is at least one, and with success when there is none, which is what a continuous integration job or a Git hook needs.

```sh
printf 'echo    bye\n' > scripts/bye.sh
shfmt -l scripts || echo "some files need formatting"
shfmt -w scripts
shfmt -l scripts && echo "all formatted"
```

```text
scripts/bye.sh
some files need formatting
all formatted
```

To check this before each commit, create the file `.git/hooks/pre-commit` with two lines, `#!/bin/sh` and `shfmt -d scripts`, and make it executable with `chmod +x`. Git then stops the commit when something is not formatted. The hook checks the files as they are on disk.

## Common problems

**The `.editorconfig` file is ignored.** If you pass any option about parsing or style, such as `-i`, `-ci`, `-ln` or `-s`, shfmt stops reading `.editorconfig` altogether. Choose one place for the style. `-d`, `-w` and `-l` do not have this effect.

**A syntax error stops the format.** shfmt has to understand a script before it can rewrite it. It reports the line and column and leaves the file alone.

```sh
printf '#!/bin/sh\nif true; then\n  echo\n' > broken.sh
shfmt -d broken.sh
```

```text
broken.sh:2:1: `if` statement must end with `fi`
```

**Bash syntax in a `sh` script.** With `#!/bin/sh` the script is read as POSIX shell, so Bash features such as arrays are errors. Change the first line to Bash if that is the shell you meant.

**The script still has bugs.** shfmt formats; it does not look for mistakes such as unquoted variables. A linter like ShellCheck does that.

## Next steps

- [The shfmt manual](https://github.com/mvdan/sh/blob/v3.15.0/cmd/shfmt/shfmt.1.scd), with every option and `.editorconfig` property.
- [EditorConfig](https://editorconfig.org/), to learn how the file is read.
