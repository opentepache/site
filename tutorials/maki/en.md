---
title: Work on your code from the terminal with maki
description: Connect maki to a model, ask it for changes in the terminal, limit what it may run and see how many tokens your sessions used.
packages: [maki]
tested: {maki: 0.8.3}
updated: 2026-12-28
---

`maki` is a coding agent: you describe a task, and a language model reads your files, edits them and
runs commands to carry it out. It works in the terminal, on the project folder where you start it.

You need one of these: an account or an API key from a model provider, or a model server on your own
computer. With an outside provider, your prompts and the parts of your code that the agent reads are
sent to that company, and the use may be billed. The first sections work without any model.

## Set up a sample project

This creates a small Git repository with a Python file and an instructions file:

```sh
mkdir -p ~/maki-demo
cd ~/maki-demo
git init -q
cat > inventory.py <<'EOF_PY'
"""Stock control."""
import json

LIMIT = 5


class Item:
    def __init__(self, name, stock):
        self.name = name
        self.stock = stock

    def is_low(self):
        return self.stock < LIMIT


def load(path):
    with open(path) as f:
        return [Item(**row) for row in json.load(f)]
EOF_PY
cat > AGENTS.md <<'EOF_MD'
# Demo rules
Use only the Python standard library.
EOF_MD
```

## See what the agent reads

To save tokens, the units that models count, `maki` can look at the outline of a file before reading
it whole. You can see that outline yourself:

```sh
maki index inventory.py
```

```text
module doc: [1]

imports: [2]
  json

consts:
  LIMIT = 5 [4]

fns:
  load(path) [16-18]

classes:
  Item [7-13]
    __init__(self, name, stock) [8-10]
    is_low(self) [12-13]
```

The numbers in brackets are line numbers. `maki` also adds the `AGENTS.md` of the project to the
instructions it sends to the model, so write there the rules you want it to follow:

```sh
maki prompt | grep -A2 'Project instructions'
```

## Connect a model

There are two common ways. The first is to sign in to a provider, or to put its key in an
environment variable such as `ANTHROPIC_API_KEY` or `OPENAI_API_KEY`. This command shows a menu of
providers:

```sh norun
maki auth login
```

`maki auth status` says which ones are ready. The list is long, so filter it by name. A red `✗` means
that there is no key or login yet:

```sh
maki auth status | grep openai
```

The second is a local server. For Ollama, set `OLLAMA_HOST` to its address; for llama.cpp,
`LLAMA_CPP_HOST`:

```sh norun
export OLLAMA_HOST=http://localhost:11434
maki models
```

`maki models` prints names in the form `provider/model`. Choose one with `-m`, or set a default in
`~/.config/maki/init.lua`:

```lua
maki.setup({
    provider = { default_model = "ollama/your-model" },
})
```

## Ask for changes

The agent can edit the files of the folder where you start it without asking first. Commit your work
before, so that you can review the changes with `git diff` and undo them. Then start `maki` and write
what you need:

```sh norun
cd ~/maki-demo
maki
```

| Key | What it does |
|---|---|
| Enter | Send the prompt |
| Ctrl+J | Add a line without sending |
| Tab | Switch between build mode and plan mode, where its editing tools can only write the plan |
| Esc twice | Stop the answer in progress |
| Ctrl+L | Choose another model |
| Ctrl+C | Clear the input, or quit if it is empty |

Type `/help` and press Enter to see all the keys.

For a single question, without the full screen, use `-p`. `-c` continues the last session of the
folder. Both use the default model unless you add `-m`:

```sh norun
maki -p "Explain what inventory.py does"
maki -c -p "Which part has no error handling?"
```

## Decide what it can run

By default, `maki` asks before running shell commands: `y` allows the command once and `n` refuses
it. You can write fixed rules in
`~/.config/maki/permissions.toml`. This example allows two Git commands and forbids `rm`. It replaces
the file, so if you already have one, add the lines by hand:

```sh
mkdir -p ~/.config/maki
cat > ~/.config/maki/permissions.toml <<'EOF_TOML'
[bash]
allow = ["git status *", "git diff *"]
deny = ["rm *"]
EOF_TOML
```

A `deny` rule applies even with `--yolo`, the option that skips the questions. With `-p` there is
nobody to answer, so whatever would need a question is refused unless a rule allows it. The rules
match the start of a command: `rm *` does not stop `find . -delete`.

## Review your sessions and use

`maki` saves each conversation. These commands list those of the current folder and add up
their tokens by month and model:

```sh
maki session list
maki usage
```

```text
No sessions found in this directory (try --global)
No usage found
…
```

Once you have used a model, the first prints the ID of each session, which you can reopen with
`maki -r` followed by that ID.

## Common problems

**It says that no provider is available.** `maki` found no key, no saved login and no default model.
A local server also needs `-m` or a default model. This is what a first try looks like:

```sh
maki -p "hello"
```

```text
✖ no provider available - set an API key (e.g. ANTHROPIC_API_KEY), run `maki auth login`, or use -m to specify a model
…
```

**`maki auth status | head` ends with a crash message.** `maki` does not handle a pipe that closes
early. Show the whole list, or filter it with `grep`.

**A newer version exists.** Update it with APT, like the rest of your system. Do not use
`maki update` or `maki rollback`: they are meant to replace the program on their own, outside APT.

## Next steps

- [Official documentation](https://maki.sh/docs/)
- [Model providers](https://maki.sh/docs/providers/)
- [Permission rules](https://maki.sh/docs/permissions/)
