---
title: Write, test and cross-compile with Zig and zls
description: Run and test a Zig program, start a project, build it for Windows and ARM, compile C for another machine and get errors in your editor with zls.
packages: [zig, zls]
tested: {zig: 0.17.1, zls: 0.17.1}
updated: 2026-12-28
---
Zig is a programming language whose compiler also formats code, runs tests, builds projects and compiles for other systems. zls is a language server for Zig: the program an editor asks for errors, completions and definitions.

This guide is for people who are starting with Zig or want to try it as a C compiler. Zig has not reached version 1.0 and changes from one release to the next, so code written for another version may not compile. The examples match 0.17.1.

## Set up a sample program

One section uses `file`, which tells what kind of file a program is, and the last one uses Neovim. Install both with APT; the `sudo` is there because APT changes the system:

```sh
sudo apt-get install -y file neovim
```

Create a folder with a small program that converts temperatures. The `test` block at the end checks one result:

```sh
mkdir -p ~/zig-demo && cd ~/zig-demo
cat > temp.zig <<'EOF'
const std = @import("std");

fn toFahrenheit(c: f64) f64 {
    return c * 9 / 5 + 32;
}

pub fn main() void {
    for ([_]f64{ -40, 0, 37, 100 }) |c| {
        std.debug.print("{d} C = {d} F\n", .{ c, toFahrenheit(c) });
    }
}

test "boiling point" {
    try std.testing.expectEqual(212, toFahrenheit(100));
}
EOF
```

## Run and test a file

`run` compiles the file and starts it in one step. `test` compiles and runs only the `test` blocks:

```sh
zig run temp.zig
zig test temp.zig
```

```text
-40 C = -40 F
0 C = 32 F
37 C = 98.6 F
100 C = 212 F
1/1 temp.test.boiling point...OK
All 1 tests passed.
```

The first build of anything takes longer: Zig keeps what it compiles in `~/.cache/zig` and reuses it. `std.debug.print` writes to the error output, which is fine for examples like this one.

## Format the code

Zig has a single official style. Create a crammed file, ask which files do not follow the style and then fix it:

```sh
printf 'pub fn  add(a:u8,b:u8)u8{return a+b;}\n' > add.zig
zig fmt --check .
zig fmt add.zig
cat add.zig
```

```text
./add.zig
add.zig
pub fn add(a: u8, b: u8) u8 {
    return a + b;
}
```

`--check` only lists the files and returns a failure status, which suits a continuous integration (CI) job. Without it, `zig fmt` rewrites the file and prints its name.

## Start a project

When there is more than one file, `zig init` creates a project in the current folder, with a build script written in Zig:

```sh
mkdir -p hello && cd hello
zig init
zig build run
zig build test && echo "tests passed"
cd ..
```

```text
info: created build.zig
info: created build.zig.zon
info: created src/main.zig
info: created src/root.zig
info: see `zig build --help` for a menu of options
All your codebase are belong to us.
info: arg: ./zig-out/bin/hello
Run `zig build test` to run the tests.
tests passed
```

`src/main.zig` is the program, `src/root.zig` holds code meant to be imported and `build.zig` says how to build them. `zig build` leaves the program in `zig-out/bin`. The program writes to two different outputs, so the order of its lines can vary. `zig build --help` lists the steps and options of the project.

## Compile for another system

The `-target` option names the processor and the system, and the compiler brings what it needs for them. `-O small` optimizes for size and `-femit-bin` sets the name of the result. These commands run from the `zig-demo` folder:

```sh
zig build-exe temp.zig -O small -target x86_64-windows
zig build-exe temp.zig -O small -target aarch64-linux -femit-bin=temp-arm64
file temp.exe temp-arm64
```

```text
temp.exe:   PE32+ executable for MS Windows 6.00 (console), x86-64, 7 sections
temp-arm64: ELF 64-bit LSB executable, ARM aarch64, version 1 (SYSV), statically linked, stripped
```

You now have a Windows program and one for 64-bit ARM Linux, built without leaving your machine. `zig targets` lists the combinations. The same works for C, with `zig cc` in the place of your C compiler:

```sh
cat > hi.c <<'EOF'
#include <stdio.h>
int main(void) { puts("hi from C"); return 0; }
EOF
zig cc -target aarch64-linux-musl hi.c -o hi-arm64
file hi-arm64 | cut -d, -f1,2,4
```

```text
hi-arm64: ELF 64-bit LSB executable, ARM aarch64, statically linked
```

The `cut` command only keeps the fields that matter here. `musl` is a small C library that ends up inside the program, so it does not depend on the libraries of the machine where it runs. The first compilation for a target can take a minute.

## Get errors in your editor with zls

Editors talk to zls through the Language Server Protocol. Many have a Zig extension that starts it for you. In Neovim, the few lines of `zls.lua` are enough. The last command opens a file with a mistake without showing the editor, waits for zls and prints what it reports:

```sh
cat > zls.lua <<'EOF'
vim.api.nvim_create_autocmd("FileType", {
  pattern = "zig",
  callback = function(args)
    local root = vim.fs.root(args.buf, { "build.zig" }) or vim.fn.getcwd()
    vim.lsp.start({ name = "zls", cmd = { "zls" }, root_dir = root })
  end,
})
EOF
cat > total.zig <<'EOF'
const std = @import("std");

pub fn main() void {
    var total: u8 = 0;
    std.debug.print("{d}\n", .{total});
}
EOF
nvim -u zls.lua --headless total.zig "+sleep 6" \
  "+lua for _, d in ipairs(vim.diagnostic.get(0)) do io.write('line ', d.lnum + 1, ': ', d.message, '\n') end" +qa
```

```text
line 4: local variable is never mutated
```

To work on the file, open it with `nvim -u zls.lua total.zig`. `-u` uses that file as configuration instead of yours; to keep the setup, copy its contents into `~/.config/nvim/init.lua`. These keys use what zls knows, with the cursor on a name:

| Key | What it does |
| --- | --- |
| `K` | Shows the documentation of the name (normal mode) |
| `Ctrl+]` | Goes to its definition (normal mode) |
| `Ctrl+X` `Ctrl+O` | Completes the name you are typing (insert mode) |

Here `total` should be `const`, since nothing changes it. zls marks what it can see by reading the code, such as this one. A wrong type, for example, shows up when you compile. The [build on save guide](https://zigtools.org/zls/guides/build-on-save/) explains how to make those appear in the editor too.

## Common problems

**`unused local constant` stops the build.** In Zig, a name that is declared and not used is an error, not a warning:

```sh
printf 'pub fn main() void {\n    const x = 1;\n}\n' > unused.zig
zig run unused.zig
```

```text
unused.zig:2:11: error: unused local constant
    const x = 1;
          ^
```

Delete it, or write `_ = x;` while you are still working on the code.

**An example from the internet does not compile.** It was probably written for another version. Compare it with the documentation for the version shown by `zig version`.

**zls behaves strangely or reports errors that are not there.** Zig and zls must share the first two numbers of their version, 0.17 here. Check with `zig version` and `zls --version`.

**You want to know what zls is doing.** `zls env` prints the path of its log file and of the configuration file it found, if any.

## Next steps

- [Zig language documentation](https://ziglang.org/documentation/0.17.1/), for this version.
- [zls documentation](https://zigtools.org/zls/), with editor setup and settings.
- [Zig guides and learning material](https://ziglang.org/learn/).
