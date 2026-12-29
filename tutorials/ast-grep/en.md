---
title: Search and rewrite code by structure with ast-grep
description: Find code by its shape instead of its text, rewrite it safely with patterns and turn those patterns into lint rules with ast-grep.
packages: [ast-grep]
tested: {ast-grep: 0.51.4}
updated: 2026-12-28
---
A text search does not know whether a word is in a function call, a comment or a string. ast-grep parses the code and searches its syntax tree, the structure the compiler sees. You write a pattern that looks like the code you want, and it can also replace what it finds.

This guide is for people who maintain code and need to find or change the same construction in many places. The examples use JavaScript; ast-grep also reads TypeScript, Python, Go, Rust, Java and other languages. The command is `ast-grep`. Upstream documentation often writes `sg`, which this package does not install: on Debian, `sg` is a different program.

## Prepare an example

```sh
mkdir -p ~/astgrep-demo/src && cd ~/astgrep-demo
cat > src/app.js <<'EOF'
import { api } from "./api.js";

export async function load(user) {
  console.log("loading", user.id);
  const name = user && user.name;
  // console.log("debug")
  const hint = "use console.log(x) to debug";
  try {
    return await api.get(name);
  } catch (err) {}
}

export function save(data) {
  console.log(data);
  api.post(
    "/save",
    data
  );
  return data && data.id;
}
EOF
```

## Search for a construction

`-p` gives the pattern and `-l` the language. `$$$ARGS` stands for any number of arguments. Compare with a text search:

```sh
grep -n 'console.log' src/app.js
ast-grep -p 'console.log($$$ARGS)' -l js src
```

```text
4:  console.log("loading", user.id);
6:  // console.log("debug")
7:  const hint = "use console.log(x) to debug";
14:  console.log(data);
src/app.js
4│  console.log("loading", user.id);
14│  console.log(data);
```

`grep` also returns the comment and the string. ast-grep returns only the two real calls. If you send its output to a file or another program, each line starts with the file name instead.

## Capture the parts

A name starting with `$`, in capitals, stands for exactly one node: an argument, an expression, a name. That is why `console.log($A)` skips the call with two arguments. Layout does not matter, so a call spread over several lines matches a one-line pattern:

```sh
ast-grep -p 'console.log($A)' -l js src
ast-grep -p 'api.post($URL, $BODY)' -l js src
```

```text
src/app.js
14│  console.log(data);

src/app.js
15│  api.post(
16│    "/save",
17│    data
18│  );
```

If you use the same name twice in a pattern, both places must hold the same code. The next section relies on that.

## Rewrite code

`-r` gives the replacement, which can reuse what was captured. Without `-U` nothing is written: ast-grep shows the changes. Here `user && user.name` becomes optional chaining:

```sh
ast-grep -p '$A && $A.$B' -r '$A?.$B' -l js src
```

Read them before applying. `?.` only stops on `null` or `undefined`, while `&&` also stops on `0` or an empty string, so the two are not always equivalent. `-U` applies every change at once; `-i` asks for each one. Keep the code in version control, or a copy:

```sh
cp src/app.js ../app.js.before
ast-grep -p '$A && $A.$B' -r '$A?.$B' -l js -U src
diff ../app.js.before src/app.js
```

```text
Applied 2 changes
5c5
<   const name = user && user.name;
---
>   const name = user?.name;
19c19
<   return data && data.id;
---
>   return data?.id;
```

## Write a rule

A rule is a YAML file with a name, a message and what to match. The second one below cannot be a plain pattern: it looks for a `catch_clause` node whose body contains only braces and spaces.

```sh
mkdir -p rules
cat > rules/no-console-log.yml <<'EOF'
id: no-console-log
language: javascript
severity: warning
message: console.log left in the code
rule:
  pattern: console.log($$$ARGS)
EOF
cat > rules/no-empty-catch.yml <<'EOF'
id: no-empty-catch
language: javascript
severity: error
message: this catch block hides the error
rule:
  kind: catch_clause
  has:
    field: body
    regex: '^\{\s*\}$'
EOF
ast-grep scan -r rules/no-console-log.yml src
```

```text
warning[no-console-log]: console.log left in the code
  ┌─ src/app.js:4:3
  │
4 │   console.log("loading", user.id);
  │   ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^

…
```

## Check the whole project

A `sgconfig.yml` file at the root says where the rules live, and then `ast-grep scan` runs them all:

```sh
cat > sgconfig.yml <<'EOF'
ruleDirs:
  - rules
EOF
ast-grep scan --report-style short
```

```text
src/app.js:10:5: error[no-empty-catch]: this catch block hides the error
src/app.js:4:3: warning[no-console-log]: console.log left in the code
src/app.js:14:3: warning[no-console-log]: console.log left in the code
Error: 1 error(s) found in code.
…
```

The order of the lines can change between runs. `scan` ends with status 1 only if some rule of severity `error` matched, which makes a continuous integration job fail. `--error=no-console-log` raises a rule to that level for one run. To accept a particular line, put a comment with `ast-grep-ignore` and the rule name above it:

```sh
sed -i 's|^  console.log(data);|  // ast-grep-ignore: no-console-log\n&|' src/app.js
ast-grep scan --report-style short --error=no-console-log
```

```text
src/app.js:4:3: error[no-console-log]: console.log left in the code
src/app.js:10:5: error[no-empty-catch]: this catch block hides the error
Error: 2 error(s) found in code.
…
```

## Common problems

**The pattern cannot be parsed.** A pattern must be a complete piece of code. A `catch` on its own is not one:

```sh
ast-grep -p 'catch ($E) {}' -l js src
```

```text
Error: Cannot parse query as a valid pattern.
…
╰▻ Multiple AST nodes are detected. Please check the pattern source `catch ($E) {}`.
```

Write the whole construction, or use a rule with `kind`, as above.

**A pattern finds nothing.** Check `-l` and look at how ast-grep reads your pattern:

```sh
ast-grep -p 'console.log($$$)' -l js --debug-query=pattern
```

When it finds nothing, the search ends with status 1 and prints nothing.

**`sg` does something else.** It is the Debian program that runs a command with another group. Type `ast-grep`; if you want a shorter name, define an alias such as `alias asg=ast-grep`.

## Next steps

- [ast-grep documentation](https://ast-grep.github.io/), with the pattern syntax and the rule reference.
- [Online playground](https://ast-grep.github.io/playground.html), to try patterns in the browser.
