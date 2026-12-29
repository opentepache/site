---
title: Measure a code base with scc
description: Count lines of code per language, leave out third-party folders, find the files hardest to change and export the numbers to CSV or HTML.
packages: [scc]
tested: {scc: 4.1.0}
updated: 2026-12-28
---
When you inherit a project, the first questions are how big it is, what it is written in and which parts will be hard to change. scc answers them from the terminal: it counts lines of code, comments and blank lines per language and estimates how complex each file is. One of its reports reads the Git history to show what changes most.

The command installed by this package is `scc-cli`, because in Debian the name `scc` belongs to `sc-controller`, a program for game controllers. The scc documentation says `scc`; if you do not have `sc-controller`, you can add `alias scc=scc-cli` to `~/.bashrc`.

## Set up a sample project

One section uses Git, installed here with APT; `sudo` is there because APT changes the system. The rest creates a small shop in Python and JavaScript, plus a `third_party` folder that stands for code copied from elsewhere:

```sh
sudo apt-get install -y git
mkdir -p ~/scc-demo/src ~/scc-demo/third_party && cd ~/scc-demo
cat > src/shop.py <<'EOF'
"""Order totals for a small shop."""

PRICES = {"tea": 3, "coffee": 4, "cake": 5}


def total(order, member=False):
    # Sum the price of every line of the order
    result = 0
    for name, quantity in order.items():
        if name not in PRICES:
            raise KeyError(name)
        if quantity > 10 and name != "cake":
            result += PRICES[name] * quantity * 0.9
        else:
            result += PRICES[name] * quantity
    if member:
        result *= 0.95
    return result
EOF
cat > src/report.py <<'EOF'
from shop import total


def report(orders):
    for order in orders:
        print(total(order))
EOF
cat > web.js <<'EOF'
// Show the total on the page
const output = document.querySelector("#total");

export function show(value) {
  if (value > 0) {
    output.textContent = value.toFixed(2);
  }
}
EOF
for i in $(seq 1 200); do
  echo "function f$i(a) { if (a) { return $i; } }"
done > third_party/lib.js
```

## Count the whole project

Run it in the folder you want to measure:

```sh
scc-cli
```

```text
───────────────────────────────────────────────────────────────────────────────
Language            Files       Lines    Blanks  Comments       Code Complexity
───────────────────────────────────────────────────────────────────────────────
JavaScript              2         208         1         1        206        201
Python                  2          24         5         2         17          7
───────────────────────────────────────────────────────────────────────────────
Total                   4         232         6         3        223        208
───────────────────────────────────────────────────────────────────────────────
Estimated Cost to Develop (organic) $5,589
Estimated Schedule Effort (organic) 1.92 months
Estimated People Required (organic) 0.26
───────────────────────────────────────────────────────────────────────────────
Processed 9,356 bytes, 0.009 megabytes (SI)
───────────────────────────────────────────────────────────────────────────────
```

`Lines` is the total; `Code` is what is left after taking away blank lines and comments. `Complexity` counts branches and loops in the code. It is an approximation, useful to compare files in the same language, not different languages.

The three `Estimated` lines apply COCOMO, an old model that turns lines of code into money and months. Take it as a curiosity, not as a budget.

## Leave out code that is not yours

The copied code distorts the result: it has most of the lines. Put the folders to skip in a `.sccignore` file, which uses the same syntax as `.gitignore`. `--no-cocomo` and `--no-size` hide the estimate and the size at the end:

```sh
echo 'third_party/' > .sccignore
scc-cli --no-cocomo --no-size
```

```text
───────────────────────────────────────────────────────────────────────────────
Language            Files       Lines    Blanks  Comments       Code Complexity
───────────────────────────────────────────────────────────────────────────────
Python                  2          24         5         2         17          7
JavaScript              1           8         1         1          6          1
───────────────────────────────────────────────────────────────────────────────
Total                   3          32         6         3         23          8
───────────────────────────────────────────────────────────────────────────────
```

For a single run, `--exclude-dir third_party` does the same without a file. To count only some languages, `-i py,js` takes a list of file extensions.

## Find the hardest files

`--by-file` adds a row per file, and `--sort complexity` puts the most complex first:

```sh
scc-cli --by-file --sort complexity --no-cocomo --no-size
```

```text
───────────────────────────────────────────────────────────────────────────────
Language            Files       Lines    Blanks  Comments       Code Complexity
───────────────────────────────────────────────────────────────────────────────
Python                  2          24         5         2         17          7
───────────────────────────────────────────────────────────────────────────────
src/shop.py                        18         3         2         13          6
src/report.py                       6         2         0          4          1
───────────────────────────────────────────────────────────────────────────────
JavaScript              1           8         1         1          6          1
───────────────────────────────────────────────────────────────────────────────
web.js                              8         1         1          6          1
───────────────────────────────────────────────────────────────────────────────
Total                   3          32         6         3         23          8
───────────────────────────────────────────────────────────────────────────────
```

In a real project, the first rows are good candidates for more tests or for splitting into smaller pieces.

## See what changes most often

A complex file that nobody touches causes little trouble. `--hotspots` combines complexity with how many commits changed each file. It needs a Git repository, so create one with a few commits:

```sh
git init -q -b main
git add .
git -c user.name=ana -c user.email=ana@example.com commit -qm "first version"
for i in 1 2 3; do
  echo "# change $i" >> src/shop.py
  git -c user.name=ana -c user.email=ana@example.com commit -qam "change $i"
done
scc-cli --hotspots
```

```text
───────────────────────────────────────────────────────────────────────────────
Hotspots · last 4 commits · 2026-12-29 → 2026-12-29
───────────────────────────────────────────────────────────────────────────────
File                            Lang   Cmplx  Commits   Lines±  Authrs  Hotspot
───────────────────────────────────────────────────────────────────────────────
src/shop.py                   Python       6        4       21       1    100.0
…
```

A score of 100 is the file that stands out most: here `src/shop.py`, complex and changed in every commit. The dates will be yours. `--by-author` gives a similar report per person.

## Export the numbers

`--format` changes the output and `-o` writes it to a file, which it overwrites without asking. CSV opens in a spreadsheet; `json` suits scripts. `--report` builds a web page with charts:

```sh
scc-cli --by-file --sort code --format csv -o counts.csv
head -n 3 counts.csv
scc-cli --report=report.html
```

```text
results written to counts.csv
Language,Provider,Filename,Lines,Code,Comments,Blanks,Complexity,Bytes,ULOC
Python,src/shop.py,shop.py,21,13,5,3,6,529,0
JavaScript,web.js,web.js,8,6,1,1,1,178,0
Report written to report.html
```

Open `report.html` in a browser. Like `-o`, `--report=name.html` overwrites an existing file without asking. The line counts for `shop.py` now include the three comments added by the commits.

## Common problems

**`scc: command not found`.** The command is `scc-cli`.

**A file or folder is missing from the count.** By default scc skips what `.gitignore`, `.ignore` and `.sccignore` list, and lock files such as `package-lock.json`. To see whether an ignore file is the cause, switch it off with `--no-gitignore`, `--no-ignore` or `--no-scc-ignore`, in that order. In the sample, this brings `third_party` back:

```sh
scc-cli --no-scc-ignore --no-cocomo --no-size
```

**The same code is counted twice.** `--no-duplicates` counts identical files once. `--dryness` adds the proportion of distinct lines, from 0 to 1: the lower the figure, the more repetition.

**A language does not appear.** `scc-cli --languages` lists the extensions it knows. `--count-as jsp:html` treats an extension as a language you choose.

## Next steps

- [scc documentation](https://github.com/boyter/scc), with every report and option.
- [Release notes](https://github.com/boyter/scc/releases).
