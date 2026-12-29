---
title: Find bugs in Go code with golangci-lint
description: Check a Go project, limit the report to new code, pick your linters, silence a warning with a reason and keep the files formatted.
packages: [golangci-lint]
tested: {golangci-lint: 2.16.0}
updated: 2026-12-28
---
A Go program can compile and still ignore an error, keep a variable that does nothing or carry code that nobody calls. A linter reads the source and points at those places without running it. golangci-lint runs many linters in one pass and gives you a single report.

This guide is for people who write Go and want that check on their own machine. golangci-lint needs the Go toolchain to read a project, and one section uses Git.

## Set up a sample project

Install Go and Git with APT. The `sudo` is there because APT changes the system:

```sh
sudo apt-get install -y golang-go git
```

Create a small module with a few mistakes on purpose. The last line runs `gofmt`, which comes with Go, to indent the file the standard way:

```sh
mkdir -p ~/lint-demo && cd ~/lint-demo
cat > go.mod <<'EOF'
module example.com/demo

go 1.24
EOF
cat > main.go <<'EOF'
package main

import (
    "fmt"
    "os"
    "strings"
)

type config struct {
    name   string
    legacy bool
}

func load(path string) config {
    f, _ := os.Open(path)
    defer f.Close()
    name := "demo"
    name = strings.TrimSpace("  service  ")
    return config{name: name}
}

func main() {
    c := load("app.conf")
    os.Setenv("APP_NAME", c.name)
    fmt.Println(c.name)
}
EOF
gofmt -w main.go
```

## Check the whole project

Run this from the folder that holds `go.mod`:

```sh
golangci-lint run
```

```text
main.go:16:15: Error return value of `f.Close` is not checked (errcheck)
	defer f.Close()
	             ^
main.go:24:11: Error return value of `os.Setenv` is not checked (errcheck)
	os.Setenv("APP_NAME", c.name)
	         ^
main.go:17:2: ineffectual assignment to name (ineffassign)
	name := "demo"
	^
main.go:11:2: field legacy is unused (unused)
	legacy bool
	^
4 issues:
* errcheck: 2
* ineffassign: 1
* unused: 1
```

Each warning gives the file, the line, the column and, in parentheses, the linter that found it. With no configuration file, five linters run: `errcheck`, `govet`, `ineffassign`, `staticcheck` and `unused`. The command returns exit status 1 when there are warnings, so a continuous integration (CI) job fails and a script can tell.

## Report only what you just wrote

An old project can have hundreds of warnings. You can leave them for later and look only at what changed since a Git commit. First save the current state, then add a function:

```sh
git init -q
git add .
git -c user.name=ana -c user.email=ana@example.com commit -qm "first version"
cat >> main.go <<'EOF'

func save(path string) {
    os.Remove(path)
}
EOF
gofmt -w main.go
golangci-lint run --new-from-rev=HEAD
```

```text
main.go:29:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(path)
	         ^
main.go:28:6: func save is unused (unused)
func save(path string) {
     ^
2 issues:
* errcheck: 1
* unused: 1
```

`--new-from-rev=HEAD` keeps only the warnings on lines that differ from the last commit. In a branch, you can give it the name of your main branch instead.

## Choose the linters

Settings live in a `.golangci.yml` file at the root of the project. This one adds `revive`, a linter about style and conventions, to the default ones:

```sh
cat > .golangci.yml <<'EOF'
version: "2"
linters:
  enable:
    - revive
EOF
golangci-lint config verify
golangci-lint run --enable-only=revive
```

```text
main.go:1:1: package-comments: should have a package comment (revive)
package main
^
1 issues:
* revive: 1
```

`config verify` checks the file against its schema and prints nothing when it is valid. `--enable-only` runs just the linters you name, which helps when you try a new one. `golangci-lint linters` shows which linters are on and which others exist.

## Silence one warning

Sometimes a warning is correct and you still want the code as it is. A `//nolint` comment at the end of the line silences it. Name the linter and add the reason, so the next reader knows why:

```sh
sed -i 's|defer f.Close()|defer f.Close() //nolint:errcheck // read only|' main.go
golangci-lint run --enable-only=errcheck
```

```text
main.go:24:11: Error return value of `os.Setenv` is not checked (errcheck)
	os.Setenv("APP_NAME", c.name)
	         ^
main.go:29:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(path)
	         ^
2 issues:
* errcheck: 2
```

The warning about `f.Close` is gone and the other two remain.

## Format the files

The `fmt` command rewrites code with the formatters listed in the configuration, or in the standard `gofmt` style if there are none. Listing `gofmt` has another effect: `run` also reports badly formatted files. Add it and create a file with uneven spacing:

```sh
cat >> .golangci.yml <<'EOF'
formatters:
  enable:
    - gofmt
EOF
printf 'package main\n\nfunc add(a, b int) int {\n\treturn a+b\n}\n' > util.go
golangci-lint fmt --diff
```

```text
diff util.go.orig util.go
--- util.go.orig
+++ util.go
@@ -1,5 +1,5 @@
 package main
 
 func add(a, b int) int {
-	return a+b
+	return a + b
 }
```

`--diff` shows the changes without touching anything. Without it, `golangci-lint fmt` overwrites the files, so commit your work first:

```sh
golangci-lint fmt
cat util.go
```

```text
package main

func add(a, b int) int {
	return a + b
}
```

## Common problems

**Some warnings are missing.** By default the report shows at most 3 warnings with the same text and 50 per linter. To see all of them:

```sh
golangci-lint run --max-same-issues=0 --max-issues-per-linter=0
```

**It says `0 issues` after an error about the main module.** The message `directory prefix . does not contain main module` means there is no `go.mod` in that folder or above it, so nothing was checked. Move into the project, or create the module with `go mod init`.

**`go command required, not found`.** golangci-lint calls `go` to load the packages. Check that `go version` works in the same terminal.

**`unsupported version of the configuration`.** The project has a `.golangci.yml` written for version 1. `golangci-lint migrate` converts it and keeps the old one as `.golangci.bck.yml`. Comments are not carried over, so copy the ones you need.

## Next steps

- [golangci-lint documentation](https://golangci-lint.run/docs/), with every linter and its settings.
- [Source code and release notes](https://github.com/golangci/golangci-lint).
