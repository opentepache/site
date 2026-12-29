---
title: Find which AI models your machine can run with llmfit
description: Check your RAM and graphics memory, compare language models, see what each one needs and pick one before downloading gigabytes.
packages: [llmfit]
tested: {llmfit: 1.1.28}
updated: 2026-12-28
---
llmfit reads your processor, memory and graphics card, and tells you which language models (the programs behind chat assistants and coding helpers) would run on them. It helps before you download several gigabytes that may not fit.

It does not need an account. It carries its own list of models, so the commands in this guide work on that copy. Some actions do go to other services: `search` asks Hugging Face, a public model site, when it finds nothing locally, and so do downloads and list updates. The full-screen view also starts a small web page on your machine, at `127.0.0.1:8787`; add `--no-dashboard` if you do not want it.

## See what llmfit detects

```sh
llmfit --version
llmfit system
```

```text
llmfit 1.1.28
…
```

The second command lists your CPU, total and available RAM, and your GPU with its own memory, called VRAM. These two amounts decide most of the answers. A model that fits in VRAM runs on the card; one that does not is split with the RAM or runs on the CPU, and is much slower.

## Get suggestions for a task

Ask for three models for programming:

```sh
llmfit recommend -n 3 --use-case coding --csv | cut -d, -f1,6,13,14
```

`--use-case` also accepts `general`, `reasoning`, `chat`, `multimodal` and `embedding`. `--csv` gives comma-separated values, and `cut` keeps four columns: name, how well it fits, estimated tokens per second (a token is a piece of a word) and memory needed in GB. Without them, the answer is a long JSON text.

The list ranks whatever is published, including uploads by individuals. Check who publishes a model before you trust it. To limit licenses, add `--license apache-2.0,mit`.

## Compare the models you care about

Give your own list with `--models`. To get the same numbers as below on any machine, this example pretends to have a known one, chosen with `--profile`:

```sh
M="Qwen/Qwen3-8B,Qwen/Qwen3-14B,Qwen/Qwen3-32B"
llmfit --profile nvidia-rtx-4090 recommend --models "$M" --csv | cut -d, -f1,6,13,14,18
```

```text
name,fit_level,estimated_tps,memory_required_gb,best_quant
Qwen/Qwen3-14B,good,37.5,15.43,Q8_0
Qwen/Qwen3-8B,perfect,67.7,9.03,Q8_0
Qwen/Qwen3-32B,marginal,27.1,22.76,Q5_K_M
```

The last column is the quantization: how much the model is compressed. A smaller number, such as Q4 instead of Q8, takes less memory and loses some quality. `marginal` means it fits with little room to spare.

Remove `--profile nvidia-rtx-4090` to judge your own machine. You can also describe one you are thinking of buying:

```sh
llmfit --memory 8G --ram 16G recommend --models "$M" --csv | cut -d, -f1,6,13,14,18
```

`--memory` sets the VRAM and `--ram` the system memory. `llmfit hardware list` shows the ready-made profiles.

## Find out what one model needs

`plan` works the other way round: you name the model and it says what hardware it takes. The context is how much text the model holds in mind at once, counted in tokens:

```sh
llmfit plan Qwen/Qwen3-8B --quant Q4_K_M --context 8192 | sed -n '/Minimum Hardware/,/CPU Cores/p'
llmfit plan Qwen/Qwen3-8B --quant Q4_K_M --context 32768 | sed -n '/Minimum Hardware/,/CPU Cores/p'
```

```text
Minimum Hardware:
  VRAM: 5.7 GB
  RAM: 8.0 GB
  CPU Cores: 4
Minimum Hardware:
  VRAM: 9.1 GB
  RAM: 8.0 GB
  CPU Cores: 4
```

`sed` shows only that part of the report. A context four times longer needs 3.4 GB more VRAM, so ask only for what you will use.

## Browse all the models

Without a subcommand, llmfit opens a full-screen table:

```sh norun
llmfit --no-dashboard
```

| Key | What it does |
| --- | --- |
| Up and Down, or k and j | Moves through the list |
| / | Searches by name; Esc leaves the search and Ctrl + u clears it |
| Enter | Shows the details of a model |
| f | Changes which fit levels are shown |
| s | Changes the sort order |
| p | Opens the plan for the selected model |
| S | Simulates other RAM, VRAM and cores |
| h | Shows every key |
| q | Quits |

The `b` key opens a ranking of speeds measured by other people. Part of it comes with llmfit, and the rest is requested from the localmaxxing.com service when you open it.

## Common problems

**The GPU or its memory is wrong.** Detection depends on the drivers. State the amount yourself, for example `llmfit --memory 8G system`. For NVIDIA cards, check that `nvidia-smi` works.

**`Multiple models match`, or `is ambiguous`.** The name you gave to `info` or `plan` is part of many. Copy the full one, with its publisher, such as `Qwen/Qwen3-8B`.

**The real speed differs from the table.** The figures are estimates, and `llmfit info Qwen/Qwen3-8B` states an error of roughly 30 percent. Use them to compare models, not as a promise.

**A recent model is missing.** `llmfit update` downloads newer entries from Hugging Face, and `llmfit update --status` shows what you have saved.

## Next steps

- [llmfit documentation](https://github.com/AlexsJones/llmfit#readme), with every option.
- [Guide to the full-screen view](https://github.com/AlexsJones/llmfit/blob/main/docs/tui.md).
