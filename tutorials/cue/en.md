---
title: Validate and generate configuration with CUE
description: Check YAML and JSON files against rules, fill in default values and generate configuration from a single source.
packages: [cue]
tested: {cue: 0.18.1}
updated: 2026-12-30
---
A configuration file can be valid YAML and still be wrong: a port out of range, a number written as text, a setting nobody reads. CUE is a language where you write the rules that data must follow. Its `cue` command checks your files against them and can also produce JSON, YAML or TOML.

This guide is for you if you maintain configuration files and want mistakes to show up before they reach the program that reads them.

## Create data and rules

The data is a YAML file. The rules, called a schema, go in a `.cue` file. A name that starts with `#` is a definition: a shape that data has to fit. `string` and `int` are types (text and whole number), and `>1024` is a limit. `&` combines conditions that must all hold, and `|` separates the allowed options.

```sh
mkdir -p ~/cue-demo && cd ~/cue-demo
cat > service.yaml <<'EOF'
name: web
port: 8080
replicas: 2
env: production
EOF
cat > schema.cue <<'EOF'
#Service: {
    name:     string
    port:     int & >1024 & <65536
    replicas: int & >=1 & <=10
    env:      "staging" | "production"
}
EOF
```

## Validate a YAML file

`cue vet` checks the data, and `-d` chooses the definition to compare it with. It prints nothing when everything is right, so the example adds a message:

```sh
cue vet -d '#Service' schema.cue service.yaml && echo "valid"
```

```text
valid
```

The same works with JSON and TOML files, and you can list several data files in one command.

## Read the errors

This file has three mistakes:

```sh
cat > broken.yaml <<'EOF'
name: web
port: 80
replicas: "2"
env: production
timeout: 30
EOF
cue vet -d '#Service' schema.cue broken.yaml
```

```text
replicas: conflicting values "2" and int (mismatched types string and int):
    ./broken.yaml:3:11
    ./schema.cue:4:15
timeout: field not allowed:
    ./broken.yaml:5:1
port: invalid value 80 (out of bound >1024):
    ./schema.cue:3:21
    ./broken.yaml:2:7
```

Each error names the field and the places involved, as file, line and column. The field `timeout` is rejected because a definition is closed: it accepts only the fields it declares, which catches misspelled names. If extra fields are expected, add `...` on its own line inside the definition.

## Generate configuration with defaults

A value marked with `*` is the default. The text between `\(` and `)` inserts another field. The line with `[string]~(key,_)` applies `#Service` to every entry of `services`. `key` holds the name of the entry, which goes into `name`.

```sh
cat > services.cue <<'EOF'
#Service: {
    name:     string
    port:     *8080 | int & >1024 & <65536
    replicas: *1 | int & >=1 & <=10
    env:      *"staging" | "production"
    url:      "http://\(name).example.com:\(port)"
}

services: [string]~(key,_): #Service & {name: key}

services: web: {env: "production", replicas: 3}
services: api: port: 9000
EOF
cue export services.cue --out yaml
```

```text
services:
  web:
    name: web
    port: 8080
    replicas: 3
    env: production
    url: http://web.example.com:8080
  api:
    name: api
    port: 9000
    replicas: 1
    env: staging
    url: http://api.example.com:9000
```

You only wrote what differs from the usual values. `cue export` fails if a field of the result is left without a definite value, so it does not produce half-finished files.

## Export part of the result to a file

`-e` selects one expression, `--out` picks the format and `-o` writes to a file, choosing the format from its extension:

```sh
cue export services.cue -e services.api --out toml
cue export services.cue -o services.json
head -n 5 services.json
```

```text
env = 'staging'
name = 'api'
port = 9000
replicas = 1
url = 'http://api.example.com:9000'
{
    "services": {
        "web": {
            "name": "web",
            "port": 8080,
```

## Start from a file you already have

`cue import` converts JSON or YAML into CUE, which you can then edit to replace fixed values with rules:

```sh
cat > worker.json <<'EOF'
{"name": "worker", "port": 7000, "tags": ["batch", "nightly"]}
EOF
cue import worker.json
cat worker.cue
```

```text
name: "worker"
port: 7000
tags: ["batch", "nightly"]
```

It creates a new file next to the original and leaves the original as it is. If the `.cue` file already exists, `cue import` skips it, unless you add `-f` to overwrite it.

## Keep your CUE files tidy

`cue fmt` rewrites files in the standard format. With `--check --diff` it only shows the changes and ends with an error status, which is useful in automated jobs:

```sh
printf 'limits:   {cpu:2}\n' > limits.cue
cue fmt --check --diff limits.cue
cue fmt limits.cue
cat limits.cue
```

```text
diff limits.cue.orig limits.cue
--- limits.cue.orig
+++ limits.cue
@@ -1,1 +1,1 @@
-limits:   {cpu:2}
+limits: {cpu: 2}

limits: {cpu: 2}
```

## Common problems

**The message says `incomplete value`.** A required field is missing from the data, so the result has no definite value:

```sh
printf 'name: web\nport: 8080\n' > partial.yaml
cue vet -d '#Service' schema.cue partial.yaml
```

```text
env: incomplete value "staging" | "production":
    ./schema.cue:5:15
replicas: incomplete value >=1 & <=10 & int:
    ./schema.cue:4:15
```

Add the fields to the file, or give them a default in the schema.

**The export does not overwrite a file.** `cue export -o` protects existing files:

```sh
cue export services.cue -o services.json
```

```text
error writing "services.json": file already exists
```

Add `-f` to replace it, after checking that you no longer need its contents.

**An older example fails with `old-style alias syntax (=) is not allowed`.** Version 0.18 changed how a pattern gets the name of a field. Where an example says `[Name=string]`, write `[string]~(Name,_)`. The old form still works inside a CUE module whose `cue.mod/module.cue` declares an earlier language version.

## Next steps

- [CUE documentation](https://cuelang.org/docs/)
- [Guided tour of the language](https://cuelang.org/docs/tour/)
