---
title: Check and format Python code with ruff and ty
description: Find mistakes, fix and format Python files with ruff, check their types with ty and keep the settings in pyproject.toml.
packages: [ruff, ty]
tested: {ruff: 0.17.8, ty: 1.5.0}
updated: 2026-12-28
---
Python does not complain about a text where a number was expected, or a result that can be `None`, until that line runs. Leftovers such as an unused variable it never mentions. Two programs from the same authors find these problems without running your code. ruff is a linter (it looks for suspicious code) and a formatter (it lays out the code in one style). ty is a type checker: it compares the types you declare with the values you pass.

This guide is for people who write Python and want the same checks on their machine and in their project. Neither program needs Python installed to run.

## Prepare an example

This file imitates a small shop and has several problems on purpose. The copy, `shop.orig`, lets you go back to the start:

```sh
mkdir -p ~/quality-demo && cd ~/quality-demo
cat > shop.py <<'EOF'
import os, sys
from typing import List, Optional


class Item:
    def __init__(self, name: str, price: float) -> None:
        self.name = name
        self.price = price


def total(items: List[Item], discount: Optional[float] = None) -> float:
    result = sum(item.price for item in items)
    unused = len(items)
    if discount != None:
        result -= result * discount
    return result


def find(items: List[Item], name: str) -> Optional[Item]:
    for item in items:
        if item.name == name:
            return item
    return None


cart = [Item('tea', 3.5), Item('bread', "2")]
print(f"Total")
print(total(cart, discount='10%'))
print(find(cart, 'tea').price)
EOF
cp shop.py shop.orig
```

## Find problems

`ruff check` reads files or whole folders; with no path it checks the current one. `--output-format=concise` prints one line per problem, instead of the default view with a fragment of code and a proposed change:

```sh
ruff check --output-format=concise shop.py
```

```text
shop.py:1:1: I001 [*] Import block is un-sorted or un-formatted
shop.py:1:8: F401 [*] `os` imported but unused
shop.py:1:12: F401 [*] `sys` imported but unused
shop.py:2:1: UP035 `typing.List` is deprecated, use `list` instead
shop.py:11:18: UP006 [*] Use `list` instead of `List` for type annotation
shop.py:11:40: UP045 [*] Use `X | None` for type annotations
shop.py:13:5: F841 Local variable `unused` is assigned to but never used
shop.py:19:17: UP006 [*] Use `list` instead of `List` for type annotation
shop.py:19:43: UP045 [*] Use `X | None` for type annotations
shop.py:27:7: F541 [*] f-string without any placeholders
Found 10 errors.
[*] 8 fixable with `--fix` (1 unsafe fix available with `--fix --unsafe-fixes`).
```

Each line has the file, line, column, rule code and message. `[*]` marks what ruff can fix by itself. To read what a rule means and why it matters:

```sh
ruff rule F841
```

## Fix what can be fixed

`--fix` rewrites your files. Look first at `--diff`, which shows the changes without writing them:

```sh
ruff check --diff shop.py
ruff check --fix --output-format=concise shop.py
```

```text
…
Would fix 9 errors (1 additional fix available with `--unsafe-fixes`).
shop.py:11:5: F841 Local variable `unused` is assigned to but never used
Found 10 errors (9 fixed, 1 remaining).
1 unsafe fix available with `--fix --unsafe-fixes`.
```

It fixes nine and not the eight announced, because once `List` is no longer used its import can go too.

The remaining fix is called unsafe: removing the assignment could change what the program does or drop a comment. ruff only applies those if you add `--unsafe-fixes`.

## Format the code

`ruff format` changes spacing, quotes and line breaks, not what the code does. `--diff` previews the result and `--check` only says whether files are already formatted, which suits an automated check:

```sh
ruff format --diff shop.py
ruff format shop.py
ruff format --check shop.py
```

```text
…
-cart = [Item('tea', 3.5), Item('bread', "2")]
+cart = [Item("tea", 3.5), Item("bread", "2")]
 print("Total")
-print(total(cart, discount='10%'))
-print(find(cart, 'tea').price)
+print(total(cart, discount="10%"))
+print(find(cart, "tea").price)

1 file would be reformatted
1 file reformatted
1 file already formatted
```

## Check the types

The code is now tidy, but it still fails when it runs. `ty check` finds where:

```sh
ty check --output-format=concise shop.py
```

```text
shop.py:22:41: error[invalid-argument-type] Argument to `Item.__init__` is incorrect: Expected `float`, found `Literal["2"]`
shop.py:24:19: error[invalid-argument-type] Argument to function `total` is incorrect: Expected `float | None`, found `Literal["10%"]`
shop.py:25:7: error[missing-union-attribute] Attribute `price` is not defined on `None` in union `Item | None`
Found 3 diagnostics
```

The first two pass text where the signature asks for a number. The third is different: `find` may return `None`, and the code uses `.price` without looking. Without `--output-format=concise`, ty also shows the line and where the expected type was declared.

## Keep the settings in the project

Both programs read `pyproject.toml`, so everyone who works on the project gets the same checks. Here `line-length` sets the longest line, `extend-select` adds a rule to the ones ruff enables by default, and the last block turns on a ty rule that is off by default, the one for variables that may not be defined:

```sh
cat > pyproject.toml <<'EOF'
[tool.ruff]
line-length = 100

[tool.ruff.lint]
extend-select = ["E711"]

[tool.ty.rules]
possibly-unresolved-reference = "error"
EOF
ruff check --output-format=concise
```

```text
shop.py:9:5: F841 Local variable `unused` is assigned to but never used
shop.py:10:20: E711 Comparison to `None` should be `cond is not None`
Found 2 errors.
2 unsafe fixes available with `--fix --unsafe-fixes`.
```

The new rule, E711, asks for `is not None`. Now correct everything by hand (here with `sed`, so you can copy it) and run the three checks:

```sh
sed -i '/unused = len/d; s/discount != None/discount is not None/' shop.py
sed -i 's/Item("bread", "2")/Item("bread", 2.0)/; s/discount="10%"/discount=0.1/' shop.py
sed -i 's/^print(find(cart, "tea").price)/tea = find(cart, "tea")\nif tea is not None:\n    print(tea.price)/' shop.py
ruff check
ruff format --check
ty check
```

```text
All checks passed!
1 file already formatted
All checks passed!
```

The three commands end with status 1 when they find something, so a script or a continuous integration job stops there.

To silence one line, add `# noqa: F841` for ruff, with the code of the rule, or `# ty: ignore[invalid-argument-type]` for ty.

## Common problems

**ty cannot resolve an import.** ty does not install anything: it looks for libraries in your Python environment.

```sh
printf 'import requests\n\nprint(requests.__version__)\n' > web.py
ty check --output-format=concise web.py
```

```text
web.py:1:8: error[import-not-found] Cannot resolve imported module `requests`
Found 1 diagnostic
```

Install the library where ty can see it. This example uses the Debian packages of Python and requests:

```sh
sudo apt-get install -y python3 python3-requests
ty check web.py
```

If your project has a virtual environment in `.venv` at its root, ty finds it. For one elsewhere, use `--python path/to/venv`.

**A rule you expected does not appear.** Only some rules are on by default. Add its code to `extend-select`; `select` replaces the default list instead of adding to it. `ruff check --show-settings` prints the settings in use and the file they come from.

**ruff reports an error that `--fix` leaves.** Not every rule has a fix, and some are unsafe. Run `ruff check --diff --unsafe-fixes` and read the change before applying it.

## Next steps

- [ruff documentation](https://docs.astral.sh/ruff/), with every rule and the editor setup.
- [ty documentation](https://docs.astral.sh/ty/), with its rules and configuration.
