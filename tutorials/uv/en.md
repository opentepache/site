---
title: Manage Python projects and tools with uv
description: Create a Python project, add dependencies, reproduce its environment, run scripts and tools and install other Python versions with uv.
packages: [uv]
tested: {uv: 0.14.0}
updated: 2026-12-28
---
uv creates Python projects, installs their libraries, runs command-line programs written in Python and downloads Python itself. It does the work you may know from pip, venv, pipx and pyenv, and keeps an exact record of what it installed.

This guide is for people who write or run Python. You do not need Python installed: when none is available, uv downloads one. That means it needs a network connection and fetches files from two places: Python from the servers of Astral, the company behind uv, and libraries and tools from PyPI, the public index of Python packages.

## Create a project

`uv init` makes a folder with a `pyproject.toml`, where the project is described, a starting module and a command with the project's name. `uv run` executes that command inside the project's own environment:

```sh
mkdir -p ~/uv-demo && cd ~/uv-demo
uv init weather
cd weather
cat src/weather/__init__.py
uv run weather
```

```text
Downloading cpython-3.15.3-linux-x86_64-gnu (download) (32.6MiB)
 Downloaded cpython-3.15.3-linux-x86_64-gnu (download)
Initialized project `weather` at `/home/ana/uv-demo/weather`
def main() -> None:
    print("Hello from weather!")
Using CPython 3.15.3
Creating virtual environment at: .venv
…
Hello from weather!
```

The environment is the `.venv` folder: a private set of libraries for this project. You never need to activate it if you go through `uv run`. The Python version you get may be a different one.

## Add libraries

`uv add` writes the library into `pyproject.toml` and installs it. `--dev` marks one you only need while developing, such as a test runner. `uv tree` shows what depends on what:

```sh
uv add requests
cat > src/weather/__init__.py <<'EOF'
import requests


def main() -> None:
    print("requests", requests.__version__)
EOF
uv run weather
uv add --dev pytest
uv tree
```

```text
…
requests 2.34.2
…
weather v0.1.0
├── requests v2.34.2
│   ├── certifi v2026.11.20
│   ├── charset-normalizer v3.5.3
│   ├── idna v3.22
│   └── urllib3 v2.8.1
└── pytest v9.2.0 (group: dev)
    ├── iniconfig v2.3.1
    ├── packaging v26.4
    ├── pluggy v1.7.0
    └── pygments v2.21.1
```

`uv remove` takes a library out; add `--dev` if it was added that way.

## Reproduce the environment

`uv.lock` records the exact version of every library. Commit it with your code, and do not edit it by hand. The environment can then be rebuilt at any time. This deletes `.venv`, which holds only what uv installed, and creates it again:

```sh
rm -rf .venv
uv sync
uv lock --check
```

`uv lock --check` fails if `pyproject.toml` changed and the lock file did not, which is useful in an automated check.

## Run a single script

A script does not need a project. `uv add --script` writes its requirements as comments at the top of the file, and `uv run` prepares them before running it:

```sh
cd ~/uv-demo
cat > hello.py <<'EOF'
from rich import print

print("[green]ready[/green]")
EOF
uv add --script hello.py rich
head -6 hello.py
uv run hello.py
```

```text
…
# /// script
# requires-python = ">=3.15"
# dependencies = [
#     "rich>=15.0.0",
# ]
# ///
…
ready
```

You can send that file to someone else and `uv run` works the same way.

## Use command-line tools

`uvx` downloads a tool and runs it once, without adding it to any project. `uv tool install` keeps it, each tool in its own environment. Their commands go to `~/.local/bin`, so that folder must be in your `PATH`:

```sh
uvx cowsay -t "hello from uvx"
uv tool install httpie
export PATH="$HOME/.local/bin:$PATH"
http --version
uv tool list
```

```text
  ______________
| hello from uvx |
  ==============
…
Installed 3 executables: http, httpie, https
…
3.2.4
httpie v3.2.4
- http
- httpie
- https
```

The `export` line lasts until you close the terminal. To make it permanent, open a new terminal and run `uv tool update-shell`, which edits your shell's configuration files. In the current one it changes nothing, because the folder is already in `PATH`. Remove a tool with `uv tool uninstall httpie`.

## Install another Python

`uv python install` downloads a version next to the ones you have, without touching the system's Python. `--python` chooses it for one run:

```sh
uv python install 3.12
uv run --python 3.12 python --version
uv python list --only-installed
```

```text
…
Python 3.12.16
cpython-3.15.3-linux-x86_64-gnu     /home/ana/.local/share/uv/python/cpython-3.15-linux-x86_64-gnu/bin/python3.15
cpython-3.12.16-linux-x86_64-gnu    /home/ana/.local/bin/python3.12 -> /home/ana/.local/share/uv/python/cpython-3.12-linux-x86_64-gnu/bin/python3.12
cpython-3.12.16-linux-x86_64-gnu    /home/ana/.local/share/uv/python/cpython-3.12-linux-x86_64-gnu/bin/python3.12
```

Inside a project, `requires-python` in `pyproject.toml` limits which versions you can pick, so run this from the folder above.

## Common problems

**`uv pip install` finds no environment.** `uv pip` imitates pip and, outside a project, refuses to install into the system's Python:

```sh
uv pip install six
```

```text
error: No virtual environment found; run `uv venv` to create an environment, or pass `--system` to install into a non-virtual environment
```

Create one in the current folder first:

```sh
uv venv
uv pip install six
```

**`uv self update` does not work.** The package is updated by APT, with the rest of the system:

```sh
uv self update
```

```text
error: Self-update is only available for uv binaries installed via the standalone installation scripts.
…
```

**The disk fills up.** uv keeps downloads in a cache to avoid fetching them twice. `uv cache dir` shows where it is, `uv cache prune` removes unused entries and `uv cache clean` empties it.

## Next steps

- [uv documentation](https://docs.astral.sh/uv/), with guides for projects, scripts and tools.
- `uv help` followed by a command prints its full manual, for example `uv help add`.
