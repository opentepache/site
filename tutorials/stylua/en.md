---
title: Format your Lua code with StyLua
description: Preview and apply one consistent style to your Lua files, set your preferences and check the format before you commit.
packages: [stylua]
tested: {stylua: 2.7.0}
updated: 2026-12-30
---
Lua files edited over time, or by several people, end up with mixed indentation, spacing and quotes. StyLua rewrites them in a single format, so your reviews show changes in behavior rather than in spaces. It reorganizes the text of the code and does not run it.

This guide is for you if you write Lua, for a program or for the settings of an editor, and want every file to look the same.

## Create some untidy files

One file is your own code. The other stands for a library you copied into the project and do not want to touch.

```sh
mkdir -p ~/stylua-demo/lua ~/stylua-demo/vendor && cd ~/stylua-demo
cat > lua/cart.lua <<'EOF'
local prices = {apple=3,banana=2,
      cherry = 5}
local function total(basket)
    local sum=0
  for name,qty in pairs(basket) do sum=sum+prices[name]*qty end
  return sum
end
print('total: '..total{apple=2,cherry=1})
EOF
printf 'local   x = {  1,2 }\nreturn x\n' > vendor/dep.lua
```

## See what would change

The option `--check` compares each file with its formatted version and leaves it as it is. With `--output-format unified`, the difference is shown in the usual patch format:

```sh
stylua --check --output-format unified lua
```

```text
--- old
+++ new
@@ -1,8 +1,9 @@
-local prices = {apple=3,banana=2,
-      cherry = 5}
+local prices = { apple = 3, banana = 2, cherry = 5 }
 local function total(basket)
-    local sum=0
-  for name,qty in pairs(basket) do sum=sum+prices[name]*qty end
-  return sum
+	local sum = 0
+	for name, qty in pairs(basket) do
+		sum = sum + prices[name] * qty
+	end
+	return sum
 end
-print('total: '..total{apple=2,cherry=1})
+print("total: " .. total({ apple = 2, cherry = 1 }))
```

Lines starting with `-` are what you have now, and lines starting with `+` are what StyLua would write. The command ends with an error status when something differs.

## Apply the format

Without `--check`, StyLua writes the result over each file you give it. Review the difference first, and in a Git project commit your work before formatting, so you can go back.

```sh
stylua lua
```

The defaults are tabs for indentation, lines of up to 120 columns, double quotes and parentheses in every function call. To see which files are still unformatted, use the `summary` format. Here `.` means the current folder and its subfolders:

```sh
stylua --check --output-format summary .
```

```text
! Checking formatting...
./vendor/dep.lua
✕ Code style issues found in 1 file above.
```

## Set your own style

Write your preferences in a `stylua.toml` file at the root of the project. These four lines choose two spaces, single quotes, and keep the parentheses of calls as you typed them:

```sh
cat > stylua.toml <<'EOF'
indent_type = "Spaces"
indent_width = 2
quote_style = "AutoPreferSingle"
call_parentheses = "Input"
EOF
stylua lua
cat lua/cart.lua
```

```text
local prices = { apple = 3, banana = 2, cherry = 5 }
local function total(basket)
  local sum = 0
  for name, qty in pairs(basket) do
    sum = sum + prices[name] * qty
  end
  return sum
end
print('total: ' .. total({ apple = 2, cherry = 1 }))
```

The parentheses that the first run added stay, because `Input` keeps what is in the file at that moment. Single quotes are a preference: StyLua still uses double quotes when that avoids escaping characters. If the project has no `stylua.toml`, StyLua takes settings from `.editorconfig` when there is one.

## Leave parts untouched

A table written as a grid is easier to read that way. The comment `-- stylua: ignore` protects the statement that follows it:

```sh
cat > lua/matrix.lua <<'EOF'
-- stylua: ignore
local identity = {
  { 1, 0, 0 },
  { 0, 1, 0 },
  { 0, 0, 1 },
}
local  other={1,2}
return identity, other
EOF
stylua lua/matrix.lua
cat lua/matrix.lua
```

```text
-- stylua: ignore
local identity = {
  { 1, 0, 0 },
  { 0, 1, 0 },
  { 0, 0, 1 },
}
local other = { 1, 2 }
return identity, other
```

To skip whole files or folders, list them in `.styluaignore`, with the same patterns as `.gitignore`:

```sh
echo 'vendor/' > .styluaignore
stylua --check . && echo "ok"
```

```text
ok
```

## Check the format automatically

`stylua --check .` is all a continuous integration job needs: it succeeds when every file is formatted and fails otherwise. To run it before each commit, create `.git/hooks/pre-commit` with two lines, `#!/bin/sh` and `stylua --check .`, and make it executable with `chmod +x`. The hook checks every Lua file in the project, not only the ones in the commit.

## Common problems

**Your settings are ignored inside a subfolder.** StyLua looks for `stylua.toml` from the folder of each file up to the folder where you run it, and no higher. If you run it in a subfolder, it does not see the file at the root. Run it from the root of the project, or add `--search-parent-directories`:

```sh
cd ~/stylua-demo/lua
stylua --check --output-format summary .
stylua --check --search-parent-directories . && echo "ok"
cd ..
```

```text
! Checking formatting...
./cart.lua
✕ Code style issues found in 1 file above.
ok
```

**A file in `.styluaignore` gets formatted anyway.** Folder scans skip it, but a file that you name directly is formatted. Editors and Git hooks often pass file names, so add `--respect-ignores` there:

```sh
stylua --respect-ignores vendor/dep.lua
cat vendor/dep.lua
```

```text
local   x = {  1,2 }
return x
```

**A file cannot be formatted.** StyLua needs to understand the code before rewriting it. A syntax error is reported with its line and column, and the file stays as it was:

```sh
printf 'if x then\n  print(1)\n' > broken.lua
stylua broken.lua
```

```text
error: could not format file broken.lua: error parsing: unexpected token `` (3:1 to 3:1), expected `end` to conclude `if`
```

## Next steps

- [StyLua documentation and options](https://github.com/JohnnyMorganz/StyLua#readme)
