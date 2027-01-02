---
title: Find copied code in your project with jscpd
description: Locate repeated fragments, catch copies with renamed variables and stop new duplication from getting into your project.
packages: [jscpd]
tested: {jscpd: 5.5.0}
updated: 2026-12-30
---
Copying a block of code is quick, but later a fix has to be made in every copy, and it is common to miss one. jscpd reads your files, finds fragments that repeat and tells you where each one is. It works with many languages and reads the code without running it.

This guide is for you if you maintain a project and want to know what is duplicated before you reorganize it, or want to keep the amount from growing.

## Create a small project

Three files are enough. Two of them have the same function under a different name. The third one does the same work with other variable names.

```sh
mkdir -p ~/jscpd-demo/src && cd ~/jscpd-demo
cat > src/invoices.js <<'EOF'
export function summarizeInvoices(records) {
  let total = 0;
  let count = 0;
  for (const record of records) {
    if (record.cancelled) {
      continue;
    }
    total += record.amount;
    count += 1;
  }
  const average = count > 0 ? total / count : 0;
  return { total, count, average };
}
EOF
sed 's/summarizeInvoices/summarizeOrders/' src/invoices.js > src/orders.js
cat > src/refunds.js <<'EOF'
export function summarizeRefunds(refunds) {
  let sum = 0;
  let items = 0;
  for (const refund of refunds) {
    if (refund.cancelled) {
      continue;
    }
    sum += refund.amount;
    items += 1;
  }
  const mean = items > 0 ? sum / items : 0;
  return { sum, items, mean };
}
EOF
```

## Find the repeated fragments

Pass the folder you want to check:

```sh
jscpd src
```

The report starts with one entry for each pair of copies:

```text
Clone found (javascript)
 - invoices.js [1:34 - 13:2] (13 lines, 66 tokens)
   orders.js [1:32 - 13:2]
…
Found 1 clones.
```

Each position is a line and a column. The match starts after the function name, which is the only thing that differs. A token is a word or symbol of the language, such as `let`, `total` or `+=`. Below the list, a table shows how many lines and tokens are duplicated, and the percentage they represent.

By default, a fragment counts when it has at least 5 lines and 50 tokens. The options `-l` and `-k` change those two minimums. In an interactive terminal, jscpd also prints a few promotional lines at the end; `--no-tips` removes them.

## Catch copies with renamed variables

`refunds.js` did not appear, because its names are different. The option `--ignore-identifiers` compares the shape of the code and accepts other names, as long as each name corresponds to one name on the other side:

```sh
jscpd --ignore-identifiers src
```

```text
Clone found (javascript, renamed)
 - invoices.js [1:1 - 13:2] (13 lines, 69 tokens)
   orders.js [1:1 - 13:2]
Clone found (javascript, renamed)
 - invoices.js [1:1 - 13:2] (13 lines, 69 tokens)
   refunds.js [1:1 - 13:2]
…
Found 2 clones.
```

These results deserve a look before you merge anything: two functions can have the same shape and still mean different things.

## Save the settings and set a limit

Instead of repeating options, write them in a `.jscpd.json` file at the root of the project. Here `path` says what to check, `ignore` leaves test files out, and `threshold` is the highest percentage of duplicated lines you accept:

```sh
cat > .jscpd.json <<'EOF'
{
  "path": ["src"],
  "ignore": ["**/*.test.js"],
  "threshold": 10
}
EOF
jscpd --silent
```

```text
Using config from .jscpd.json
Duplications detection: Found 1 exact clones with 13(33.33%) duplicated lines in 3 (1 formats) files.
ERROR: jscpd found too many duplicates (33.3%) over threshold (10.0%)
```

`--silent` reduces the report to one line. When the limit is exceeded, jscpd ends with an error status, so a continuous integration job or a Git hook stops there.

## Reject only new copies

An existing project often has duplication that you cannot remove today. A baseline is a file that records the copies you already have:

```sh
jscpd --silent --threshold 100 --baseline .jscpd-baseline.json --update-baseline
```

The option `--threshold 100` overrides the limit from the file for this run. Commit `.jscpd-baseline.json`. From then on, compare against it:

```sh
cp src/refunds.js src/credits.js
jscpd --threshold 100 --baseline .jscpd-baseline.json --fail-on-new-clones --new-only
```

```text
…
Clone found (javascript) [NEW]
 - credits.js [1:1 - 13:2] (13 lines, 69 tokens)
   refunds.js [1:1 - 13:2]
…
ERROR: jscpd found 1 new clones not in the baseline (allowed: 0)
```

`--fail-on-new-clones` ends with an error when there is a copy that the baseline does not have, and `--new-only` hides the old ones from the list.

## Get a report to read later

The `html` reporter writes a page you can open in a browser, and `json` writes data for other programs. `--output` names the folder:

```sh
jscpd --reporters html,json --output report --threshold 100
ls report
```

```text
…
jscpd-report.html
jscpd-report.json
```

## Common problems

**A copy you can see is not reported.** It is probably shorter than the minimums. Lower them, for example `jscpd -l 3 -k 25`. Very low values report many matches that are not worth changing.

**The scan says it analyzed no files.** jscpd skips files that are too small for the minimums, and those that do not match your filters:

```sh
jscpd --silent --min-lines 20 --threshold 100
```

```text
…
Warning: jscpd analyzed no files: check the paths and the --format, --ignore and --pattern filters
```

Add `--fail-on-empty` in automated jobs so that this case counts as an error.

**A repetition is intentional.** Write `// jscpd:ignore-start` before the fragment and `// jscpd:ignore-end` after it, with the comment syntax of your language. jscpd leaves that part out.

## Next steps

- [jscpd documentation](https://jscpd.dev)
- [Source code and full option reference](https://github.com/kucherenko/jscpd)
