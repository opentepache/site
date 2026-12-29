---
title: Save your project tasks with just
description: Write the commands of a project in a justfile, give them names and parameters, and run them the same way every time.
packages: [just]
tested: {just: 1.60.0}
updated: 2026-12-28
---
Every project collects commands that nobody remembers: how to build, how to package, how to start a local server. `just` stores them in a file called `justfile`, under short names that anyone on the project can list and run. Each named task is a recipe.

This guide is for you if you keep those commands in your shell history or in a note.

## Write your first justfile

Create a folder with some notes to package, and a `justfile` next to them. A line that starts with `#` above a recipe is its description. An `@` before a line stops `just` from printing the line before running it.

```sh
mkdir -p ~/just-demo/notes && cd ~/just-demo
echo "buy coffee" > notes/today.txt
cat > justfile <<'EOF'
# Say hello
greet name="world":
    @echo "Hello, {{name}}"

outdir := "dist"

# Delete the output folder
clean:
    rm -rf {{outdir}}

# Pack the notes into an archive
package: clean
    mkdir -p {{outdir}}
    tar -czf {{outdir}}/notes.tar.gz notes
EOF
just --list
```

```text
Available recipes:
    clean              # Delete the output folder
    greet name="world" # Say hello
    package            # Pack the notes into an archive
```

Running `just` with no arguments runs the first recipe in the file. It also works from any subfolder: `just` looks upward for the nearest `justfile` and runs the recipe in the folder where that file is.

```sh
just
cd notes && just greet Ana && cd ..
```

```text
Hello, world
Hello, Ana
```

## Pass values to a recipe

In `greet`, `name` is a parameter with a default value. You saw both cases above. A variable such as `outdir`, defined with `:=`, can be replaced for one run by writing `variable=value` before the recipe name.

```sh
just outdir=release package
ls release
```

```text
rm -rf release
mkdir -p release
tar -czf release/notes.tar.gz notes
notes.tar.gz
```

The `clean` recipe deletes the folder named in `outdir`, so check the value you pass. The next section shows how to see the commands first.

## Chain recipes and check before running

`package: clean` means that `clean` runs first. These prerequisites are called dependencies. The `--dry-run` option prints what would run without running it, and `--show` prints the source of a recipe.

```sh
just --dry-run outdir=build package
just --show package
```

```text
rm -rf build
mkdir -p build
tar -czf build/notes.tar.gz notes
# Pack the notes into an archive
package: clean
    mkdir -p {{ outdir }}
    tar -czf {{ outdir }}/notes.tar.gz notes
```

## Load settings from a .env file

Values that change between machines, such as a server address, can live in a file called `.env`. The line `set dotenv-load` tells `just` to read it and pass its contents to the recipes as environment variables. Settings can go anywhere in the file, so appending works. Do not commit `.env` to Git if it holds secrets.

```sh
echo 'SERVER=192.0.2.10' > .env
cat >> justfile <<'EOF'

set dotenv-load

# Show where the archive would go
target:
    @echo "Target: $SERVER"
EOF
just target
```

```text
Target: 192.0.2.10
```

## Write a recipe with several lines

Each line of a recipe runs in its own shell. A `cd` on one line has no effect on the next. When you need the lines to share state, start the recipe with a `#!` line: the whole body is then saved as a script and run at once. `set -euo pipefail` makes Bash stop at the first error.

```sh
cat >> justfile <<'EOF'

wrong:
    cd notes
    ls

right:
    #!/usr/bin/env bash
    set -euo pipefail
    cd notes
    ls
EOF
just wrong
just right
```

```text
cd notes
ls
justfile
notes
release
today.txt
```

`wrong` lists the project folder, while `right` lists `notes`. A script recipe does not print its lines before running them. For two commands, you can also join them on one line: `cd notes && ls`.

## Common problems

**A recipe name is mistyped.** `just` stops and suggests the closest one.

```sh
just packge
```

```text
error: justfile does not contain recipe `packge`
Did you mean `package`?
```

**`inconsistent leading whitespace`.** All the lines of a recipe must be indented the same way. Mixing tabs and spaces in one recipe causes this error. Set your editor to use one of them in this file.

**`parameter not set`.** The recipe uses a `$NAME` that the shell does not know. There are two usual reasons. Values defined with `:=` in the `justfile` are written as `{{outdir}}`, not `$outdir`. And a variable you set on one recipe line is gone on the next one: put both commands on the same line, as in `X=1; echo "$X"`, or turn the recipe into a script.

## Next steps

- [The `just` manual](https://just.systems/man/en/), with every setting and built-in function.
- Run `just --help` to see the options of the version you have installed.
