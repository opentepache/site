---
title: Find JavaScript and TypeScript bugs with oxlint
description: Check JavaScript and TypeScript with oxlint, apply fixes, choose rules, save them in a config file and fail a build on warnings.
packages: [oxlint]
tested: {oxlint: 1.100.0}
updated: 2026-12-28
---
oxlint is a linter: it reads your code without running it and points out what is probably a mistake, such as an unused variable or a condition that can never be true. It checks JavaScript, TypeScript and JSX, and applies rules you may know from ESLint.

This guide is for people who work on such projects. oxlint needs no Node.js and no setup to start.

## Prepare an example

Two small files with mistakes on purpose:

```sh
mkdir -p ~/oxlint-demo/src && cd ~/oxlint-demo
cat > src/app.js <<'EOF'
import { readFile } from "node:fs";

export function total(items) {
  const count = items.length;
  let sum = 0;
  for (const item of items) {
    if (!!item.price) sum += item.price;
    if (item.price == null) continue;
  }
  debugger;
  return sum;
}

export function label(value) {
  switch (value) {
    case 1:
      return "one";
    case 1:
      return "uno";
    default:
      return typeof value === "strin" ? value : "?";
  }
}
EOF
cat > src/user.ts <<'EOF'
export function names(users: any[]): string[] {
  return users.map((user) => user.name);
}
EOF
```

## Check a project

With no arguments, `oxlint` checks the current folder and skips what `.gitignore` excludes. You can also pass files or folders:

```sh
oxlint
```

```text
…
  ⚠ eslint(no-duplicate-case): Duplicate case label
    ╭─[src/app.js:16:10]
 15 │   switch (value) {
 16 │     case 1:
    ·          ┬
    ·          ╰── This label here
 17 │       return "one";
 18 │     case 1:
    ·          ┬
    ·          ╰── is duplicated here
 19 │       return "uno";
    ╰────
  help: Remove the duplicated case
…
Found 6 warnings and 0 errors.
…
```

Each report names the rule, shows the place in the code and, under `help`, suggests what to do. `--format=unix` prints one line per problem, which is used from here on.

## Apply fixes

There are three levels. `--fix` applies only changes that keep the behavior; in this example there are none. `--fix-suggestions` also applies suggestions, which may change what the program does. `--fix-dangerously` adds fixes marked as dangerous, which can break the code. There is no preview, so work on committed code or keep a copy, and read the differences afterwards:

```sh
cp -r src ../oxlint-before
oxlint --fix-suggestions --format=unix
diff -ru ../oxlint-before src
```

```text
src/app.js:4:9: Variable 'count' is declared but never used. Unused variables should start with a '_'. [Warning/eslint(no-unused-vars)]
src/app.js:16:10: Duplicate case label [Warning/eslint(no-duplicate-case)]
src/app.js:21:31: Invalid `typeof` comparison value. [Warning/eslint(valid-typeof)]

3 problems
…
-import { readFile } from "node:fs";
…
-    if (!!item.price) sum += item.price;
+    if (item.price) sum += item.price;
…
-  debugger;
…
```

What is left needs your decision: only you know which of the two `case 1` is right.

## Turn on more rules

Rules are grouped in categories. Only `correctness`, for code that is wrong or useless, is on by default. `-D` (deny) turns a category or rule into an error, `-W` into a warning and `-A` (allow) switches it off. They apply from left to right, so `-A all` followed by `-D` runs only what you name:

```sh
oxlint -D suspicious -D pedantic --format=unix
oxlint -A all -D eqeqeq -D typescript/no-explicit-any --format=unix
```

```text
src/app.js:3:9: Variable 'count' is declared but never used. Unused variables should start with a '_'. [Warning/eslint(no-unused-vars)]
src/app.js:7:20: Expected === and instead saw == [Error/eslint(eqeqeq)]
src/app.js:15:10: Duplicate case label [Warning/eslint(no-duplicate-case)]
src/app.js:20:31: Invalid `typeof` comparison value. [Warning/eslint(valid-typeof)]

4 problems
src/user.ts:1:30: Unexpected `any`. Specify a different type. [Error/typescript(no-explicit-any)]
src/app.js:7:20: Expected === and instead saw == [Error/eslint(eqeqeq)]

2 problems
```

`suspicious`, `pedantic`, `style`, `perf` and `restriction` are other categories. `pedantic` can report things that are fine. `oxlint --rules` lists every rule and its category.

## Save the choice in the project

`.oxlintrc.json` at the root keeps the rules for everyone, without options on the command line. `ignorePatterns` skips generated files. To start from a generated file instead, use `oxlint --init`.

```sh
cat > .oxlintrc.json <<'EOF'
{
  "categories": { "correctness": "error", "suspicious": "warn" },
  "rules": {
    "eqeqeq": "error",
    "typescript/no-explicit-any": "warn"
  },
  "ignorePatterns": ["dist/**"]
}
EOF
oxlint --format=unix
```

```text
src/user.ts:1:30: Unexpected `any`. Specify a different type. [Warning/typescript(no-explicit-any)]
src/app.js:3:9: Variable 'count' is declared but never used. Unused variables should start with a '_'. [Error/eslint(no-unused-vars)]
src/app.js:7:20: Expected === and instead saw == [Error/eslint(eqeqeq)]
src/app.js:15:10: Duplicate case label [Error/eslint(no-duplicate-case)]
src/app.js:20:31: Invalid `typeof` comparison value. [Error/eslint(valid-typeof)]

5 problems
```

## Fail a build on warnings

By default oxlint ends with status 0 when there are only warnings, so an automated check would pass. `--deny-warnings` changes that. Without the config file of the previous section:

```sh
rm .oxlintrc.json
oxlint --format=unix; echo "status $?"
oxlint --format=unix --deny-warnings; echo "status $?"
```

```text
…
3 problems
status 0
…
3 problems
status 1
```

In a GitHub Actions job, `--format=github` writes the problems in the format GitHub uses for its annotations. To accept one case, write a comment above it with the name of the rule:

```sh
sed -i 's|^  const count = items.length;|  // oxlint-disable-next-line no-unused-vars\n&|' src/app.js
oxlint --format=unix
```

```text
src/app.js:16:10: Duplicate case label [Warning/eslint(no-duplicate-case)]
src/app.js:21:31: Invalid `typeof` comparison value. [Warning/eslint(valid-typeof)]

2 problems
```

## Common problems

**No files are checked.** oxlint ends with status 1 if the path holds nothing it can read, or everything in it is ignored:

```sh
mkdir -p empty
oxlint empty
```

```text
No files found to lint. Please check your paths and ignore patterns.
…
```

**A rule you set does nothing.** oxlint does not warn you about it. Some rules belong to plugins that are off by default, such as React, import or Jest. Turn them on with options like `--react-plugin`, or list them in `plugins`. That list replaces the default one, so keep `typescript`, `unicorn` and `oxc` in it.

**A JavaScript config file is rejected.** The message says `JS runtime not available`. Configuration files such as `oxlint.config.ts` only work with the npm edition of oxlint, which runs on Node.js. With this package, use `.oxlintrc.json`.

## Next steps

- [oxlint documentation](https://oxc.rs/docs/guide/usage/linter), with every rule, the configuration and the editor setup.
- `oxlint --help` lists all the options.
