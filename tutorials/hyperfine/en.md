---
title: Compare how fast commands run with hyperfine
description: Measure a command many times, compare alternatives side by side, try several values and save the results as a table.
packages: [hyperfine]
tested: {hyperfine: 2.0.0}
updated: 2026-12-28
---
Timing a command once says little: the next run can differ, because other programs compete for the processor and files may or may not be cached in memory. hyperfine runs the command many times and reports the average, the spread and the memory used. It also compares several commands.

This guide is for you if you want to choose between two commands or check whether a change made your program slower. Each command runs many times, so do not measure one that deletes data, sends messages or changes anything you care about.

## Create some data to work on

```sh
mkdir -p ~/hyperfine-demo && cd ~/hyperfine-demo
seq 1 200000 | rev > numbers.txt
```

## Measure one command

Put the command in quotes so that it arrives as a single argument.

```sh
hyperfine 'sort numbers.txt'
```

```text
Benchmark 1: sort numbers.txt (42 runs)
                mean     ±       σ          min     …     max
  Wall Time     79.1 ms  ±     7.5 ms      60.5 ms  …    96.5 ms
  Memory        17.0 MiB ±     1.1 MiB     15.7 MiB …    18.7 MiB
```

Your numbers will differ, here and in the rest of the page. `mean` is the average and `σ` the standard deviation, which says how much the runs differ from each other. `Wall Time` is the time you wait, and `Memory` is the peak memory the command used. The number of runs is chosen for you.

## Compare two commands

Give several commands and hyperfine compares each one with the first. `-n` gives each a short name. On the right, it shows the change against the first as a percentage and, when the difference is large, how many times faster or slower it is.

```sh
hyperfine -n text 'sort numbers.txt' -n numeric 'sort -n numbers.txt'
```

```text
Benchmark 1: text (37 runs)
                mean     ±       σ          min     …     max
  Wall Time     76.0 ms  ±     9.9 ms      59.7 ms  …   103.0 ms
  Memory        17.5 MiB ±     1.1 MiB     15.8 MiB …    18.7 MiB

Benchmark 2: numeric (52 runs)
                mean     ±       σ          min     …     max
  Wall Time     62.3 ms  ±     5.6 ms      53.5 ms  …    75.8 ms           -17.9%
  Memory        17.5 MiB ±     1.2 MiB     15.8 MiB …    18.7 MiB            0.0%
```

When two results differ by less than their spread, do not conclude that one is faster.

## Reduce the noise

The first run of a command that reads files is often slower. `--warmup 3` runs it three times before measuring. `-r 20` asks for exactly 20 runs. If something must be reset before every run, use `--prepare`. Here it deletes the compressed file that this example creates, because `gzip` refuses to overwrite it.

```sh
hyperfine --warmup 3 -r 20 --prepare 'rm -f numbers.txt.gz' 'gzip -k numbers.txt'
```

```text
Benchmark 1: gzip -k numbers.txt (20 runs)
                mean     ±       σ          min     …     max
  Wall Time     68.0 ms  ±     5.6 ms      62.6 ms  …    89.2 ms
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB
```

## Try several values

`-L` takes a name and a list of values separated by commas. hyperfine replaces `{level}` in the command with each value and measures them all. For a range of numbers, `-P name 1 8` does the same.

```sh
hyperfine -L level 1,6,9 'gzip -{level} -c numbers.txt'
```

```text
Benchmark 1: gzip -1 -c numbers.txt (188 runs)
                mean     ±       σ          min     …     max
  Wall Time     18.9 ms  ±     3.0 ms      15.3 ms  …    34.4 ms
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB

Benchmark 2: gzip -6 -c numbers.txt (41 runs)
                mean     ±       σ          min     …     max
  Wall Time     74.3 ms  ±     3.1 ms      68.8 ms  …    82.0 ms          +292.3%  (3.9x slower)
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB            0.0%

Benchmark 3: gzip -9 -c numbers.txt (12 runs)
                mean     ±       σ          min     …     max
  Wall Time    228.7 ms  ±    10.1 ms     213.4 ms  …   250.6 ms         +1108.2%  (12.1x slower)
  Memory         3.4 MiB ±     0.0 MiB      3.4 MiB …     3.4 MiB           +1.0%
```

## Measure pipes and save a table

hyperfine runs commands directly, without a shell. To use pipes, redirections or `*`, add `-S`, and it runs them with `sh`. `--export-markdown` also writes the summary as a Markdown table, ready for a report. It overwrites the file if it exists.

```sh
hyperfine -S --export-markdown results.md 'sort numbers.txt | uniq' 'sort -u numbers.txt'
cat results.md
```

```text
| Command | Mean Wall Time [ms] | Change | Factor |
|:---|---:|---:|:---|
| `sort numbers.txt \| uniq` | 74.7 ± 7.3 |  |  |
| `sort -u numbers.txt` | 76.2 ± 10.7 | +2.1% |  |
```

The block above is the table that `cat` prints, without the usual report. To analyze each individual run with another program, use `--export-json`.

## Common problems

**`contains unquoted shell syntax`.** The command has a pipe or another shell symbol and hyperfine will not guess what you meant. Add `-S`.

```sh
hyperfine 'sort numbers.txt | uniq'
```

```text
Error: Command 'sort numbers.txt | uniq' contains unquoted shell syntax ('|').
Explicitly choose how to execute it:
  -S / --shell=default  Interpret shell syntax.
  -N / --shell=none     Run directly, passing '|' as a literal argument.
```

**The measurement stops with `terminated with non-zero exit code`.** hyperfine stops when a command fails. Run it by hand or add `--show-output` to see why. If a failure status is expected, as with a `grep` that finds nothing, add `-i`.

**A warning says the first run was significantly slower.** The files were probably not in memory yet. Repeat with `--warmup`, so that the slow run is not measured.

**Very short commands give uneven results.** When a command takes only a few milliseconds, small disturbances weigh a lot. Give it more data or do more work in each run.

## Next steps

- [The hyperfine documentation](https://github.com/sharkdp/hyperfine), with more examples.
- Run `man hyperfine` to see every option and export format.
