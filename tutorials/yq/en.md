---
title: Read and change YAML files with yq
description: Query, edit, convert and merge YAML files from the terminal, with examples you can copy and check against their real output.
packages: [yq]
tested: {yq: 4.55.1}
updated: 2026-12-28
---
YAML is the format of many configuration files. Editing them by hand works until a script has to read one value or change it on every run. yq does that from the terminal: you write a short expression that says which part of the file you want, and yq prints it or changes it.

This guide is for people who work with configuration files and want to stop using `grep` and `sed` on them. The yq described here is the one by Mike Farah. Debian and Ubuntu have a different program with the same name, so examples found for one do not always work with the other.

## Set up a sample file

Create a folder with a small file to practise on:

```sh
mkdir -p ~/yq-demo && cd ~/yq-demo
cat > app.yaml <<'EOF'
# Settings for the demo service
name: demo
replicas: 2
image:
  repo: registry.example.com/demo
  tag: "1.4.0"

servers:
  - name: web-1
    address: 192.0.2.10
    enabled: true
  - name: web-2
    address: 192.0.2.11
    enabled: false
EOF
```

## Read values

An expression is a path through the file. It starts with a dot, and each further dot goes one level down. Square brackets after a list, `[]`, walk through all its items. The `|` sign passes the result on to the next step, and `length` counts items.

```sh
yq '.image.tag' app.yaml
yq '.servers[].name' app.yaml
yq '.servers | length' app.yaml
```

```text
1.4.0
web-1
web-2
2
```

To keep only the items that meet a condition, use `select`. This prints the address of the enabled servers:

```sh
yq '.servers[] | select(.enabled == true) | .address' app.yaml
```

```text
192.0.2.10
```

Put the expression between single quotes. That way the shell does not interpret characters such as `|`, `[` or `*`.

## Change a value

By default yq prints the whole result and leaves the file untouched. You can use that to preview a change with `diff`, which compares the file with what yq would write:

```sh
yq '.replicas = 3' app.yaml | diff app.yaml -
```

```text
3c3
< replicas: 2
---
> replicas: 3
7d6
< 
```

Besides the value, the preview shows that a blank line goes away. yq keeps comments, but blank lines can be lost when it writes a file.

The `-i` option (in place) overwrites the file, so preview first or keep it under version control. To use a value held in a variable, `strenv` reads it as text, without pasting it into the expression:

```sh
yq -i '.replicas = 3' app.yaml
TAG=1.5.0 yq -i '.image.tag = strenv(TAG)' app.yaml
yq '.replicas, .image.tag' app.yaml
```

```text
3
1.5.0
```

## Add and remove list items

`+=` appends to a list and `del` removes whatever the expression selects. Both commands below change `app.yaml`: the first adds a server and the second removes the disabled ones.

```sh
yq -i '.servers += [{"name": "web-3", "address": "192.0.2.12", "enabled": true}]' app.yaml
yq -i 'del(.servers[] | select(.enabled == false))' app.yaml
yq '.servers[].name' app.yaml
```

```text
web-1
web-3
```

## Convert between formats

`-o` sets the output format. JSON is handy for other programs, and CSV for a spreadsheet when the data is a list of items with the same fields.

```sh
yq -o=json '.image' app.yaml
yq -o=csv '.servers' app.yaml
```

```text
{
  "repo": "registry.example.com/demo",
  "tag": "1.5.0"
}
name,address,enabled
web-1,192.0.2.10,true
web-3,192.0.2.12,true
```

The other direction uses `-p`, which sets the input format:

```sh
echo '{"service": {"ports": [8080, 8443]}}' > ports.json
yq -p=json -o=yaml ports.json
```

```text
service:
  ports:
    - 8080
    - 8443
```

yq can guess the input format from the file extension, so `-p` is optional here. `-o=yaml` is not: `yq ports.json` prints JSON again. Set `-p` when the data comes from another command, where there is no extension to look at.

yq also handles XML, TOML and other formats. `yq --help` lists them next to these two options.

## Merge two files

A common case is a base file and a second one with only what differs in production. `load` reads the second file, and `*=` merges it over the first: maps are combined key by key and the values of the second file win. Lists are not combined: the one in the second file replaces the first. The result goes to a new file here, so both originals stay as they are.

```sh
cat > prod.yaml <<'EOF'
replicas: 5
image:
  tag: "2.0.0"
EOF
yq '. *= load("prod.yaml")' app.yaml > final.yaml
yq '.replicas, .image' final.yaml
```

```text
5
repo: registry.example.com/demo
tag: "2.0.0"
```

## Common problems

**A key with dots in its name comes back as `null`.** yq reads each dot as a step down. Write the key between brackets and double quotes:

```sh
echo '"app.kubernetes.io/name": demo' > labels.yaml
yq '.["app.kubernetes.io/name"]' labels.yaml
```

```text
demo
```

**A missing value prints `null` and the script carries on.** With `-e`, yq reports an error and returns a failure status when nothing matches, or when the result is `null` or `false`. Here `> /dev/null` hides the value, because only the check matters:

```sh
yq '.image.version' app.yaml
yq -e '.image.version' app.yaml > /dev/null || echo "no version field"
```

```text
null
Error: no matches found
no version field
```

**An expression copied from elsewhere fails.** Check which program you are running with `yq --version`. The one in this guide mentions `mikefarah` in its answer. Its package has the same name as the one in Debian and Ubuntu, so it takes its place: you cannot have both installed.

## Next steps

- [yq documentation](https://mikefarah.gitbook.io/yq/), with every operator and examples of each.
- [Source code and release notes](https://github.com/mikefarah/yq).
