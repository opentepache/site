---
title: Compare code by its structure with difftastic
description: See what really changed between two files or commits, ignoring reformatting, and use difftastic from Git when you review your work.
packages: [difftastic]
tested: {difftastic: 0.72.0}
updated: 2026-12-28
---
A normal comparison works line by line. If you change the indentation or split a long line, it reports many differences even though the program says the same thing. difftastic reads each file according to its language and marks only the parts that changed in meaning. The command it installs is `difft`.

This guide is for anyone who reviews code or configuration before committing it. difftastic is for reading changes: its output is not a patch, so it cannot be applied to other files.

## Prepare two versions

Create a folder with two versions of a small Python function. The second one adds a tax and skips negative prices:

```sh
mkdir -p ~/difft-demo && cd ~/difft-demo
cat > before.py <<'EOF'
def total(prices):
    result = 0
    for price in prices:
        result += price
    return result
EOF
cat > after.py <<'EOF'
def total(prices, tax=0.16):
    result = 0
    for price in prices:
        if price > 0:
            result += price
    return result * (1 + tax)
EOF
```

## Compare two files

Start with the usual `diff`:

```sh
diff before.py after.py
```

```text
1c1
< def total(prices):
---
> def total(prices, tax=0.16):
4,5c4,6
<         result += price
<     return result
---
>         if price > 0:
>             result += price
>     return result * (1 + tax)
```

Now give the same files to `difft`, the old one first:

```sh
difft before.py after.py
```

```text
after.py --- Python
1 1 def total(prices, tax=0.16):
2 2     result = 0
3 3     for price in prices:
. 4         if price > 0:
4 5             result += price
5 6     return result * (1 + tax)
```

The two numbers on the left are the line in the old version and in the new one; a dot means the line has no counterpart. `diff` rewrites the whole body of the loop, while difftastic shows that `result += price` is the same line, now inside an `if`. In a terminal, the changed parts are also colored.

## Ignore reformatting

These two JSON files hold the same data, written in different ways:

```sh
echo '{"name": "demo", "ports": [8080, 8443], "debug": false}' > one.json
cat > two.json <<'EOF'
{
  "name": "demo",
  "ports": [
    8080,
    8443
  ],
  "debug": false
}
EOF
difft one.json two.json
```

```text
two.json --- JSON
No syntactic changes.
```

In a script, `--check-only` answers only whether something changed, without computing the detail, and `--exit-code` turns that answer into the exit status: 0 if nothing changed, 1 if something did.

```sh
difft --check-only --exit-code one.json two.json; echo $?
difft --check-only --exit-code before.py after.py; echo $?
```

```text
two.json --- JSON
No syntactic changes.

0
after.py --- Python
Has syntactic changes.

1
```

Comments count as changes. With `--ignore-comments` they are left out:

```sh
printf 'def a():\n    # round down\n    return 1\n' > c1.py
printf 'def a():\n    # round up\n    return 1\n' > c2.py
difft --ignore-comments c1.py c2.py
```

```text
c2.py --- Python
No syntactic changes.
```

## Review your work in Git

Git can hand the comparison to another program with the `diff.external` setting. The `-c` option applies it to a single command, so your configuration stays as it is:

```sh
git init -q -b main repo && cd repo
git config user.name "Ana"
git config user.email "ana@example.com"
cp ../before.py shop.py
git add shop.py && git commit -qm "Add total"
cp ../after.py shop.py
git -c diff.external=difft diff
```

```text
shop.py --- Python
1 1 def total(prices, tax=0.16):
2 2     result = 0
3 3     for price in prices:
. 4         if price > 0:
4 5             result += price
5 6     return result * (1 + tax)
```

To read past commits the same way, `log` also needs `--ext-diff`, which allows the external program. Here `-p` shows the changes, `-1` limits the output to the last commit and `--format=%s` prints only its message:

```sh
git commit -qam "Add tax"
git -c diff.external=difft log -p -1 --ext-diff --format=%s
```

```text
Add tax

shop.py --- Python
1 1 def total(prices, tax=0.16):
2 2     result = 0
3 3     for price in prices:
. 4         if price > 0:
4 5             result += price
5 6     return result * (1 + tax)
```

If you use it often, save an alias. This one applies to the current repository only; add `--global` after `config` to have it everywhere. `git dft HEAD~1` then shows what changed since the previous commit.

```sh
git config alias.dft '!git -c diff.external=difft diff'
git dft HEAD~1
```

## Change how it looks

By default difftastic uses two columns when there are changes on both sides. `--display=inline` puts everything in one column, which fits narrow terminals better:

```sh
cd ..
difft --display=inline c1.py c2.py
```

```text
c2.py --- Python
1    def a():
2        # round down
   2     # round up
   3     return 1
```

`--context` sets how many unchanged lines appear around each change. To keep a choice for the whole session, use the matching environment variable, such as `export DFT_DISPLAY=inline`.

It can also read a file that has unresolved merge conflicts. Given only that file, it compares the two sides:

```sh
cat > conflict.py <<'EOF'
def greet(name):
<<<<<<< ours
    return "hello " + name
=======
    return f"hello, {name}"
>>>>>>> theirs
EOF
difft conflict.py
```

Below the header, a note names the two sides: here `ours` is shown as the old version and `theirs` as the new one.

## Common problems

**A file is compared as plain text.** The header says `Text` when difftastic does not recognize the extension. Tell it which language to use with `--override`, giving a pattern and a name:

```sh
echo 'x = 1' > s1.conf
echo 'x  =  2' > s2.conf
difft --override='*.conf:toml' s1.conf s2.conf
```

The header now says `TOML`. `difft --list-languages` prints the available names.

**A patch saved from `git diff` does not apply.** If you set `diff.external` permanently, `git diff` writes the difftastic view, not a patch. Add `--no-ext-diff` to get the normal format.

**Colors disappear when you pipe the output.** By default they are used only when writing to a terminal. Force them with `--color=always` and read the result with `less -R`, which displays colors.

## Next steps

- [Difftastic manual](https://difftastic.wilfred.me.uk/), with the Git and Mercurial settings and the list of languages.
- [Source code and release notes](https://github.com/Wilfred/difftastic).
