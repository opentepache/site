---
title: Find wasted space in your container images with dive
description: Look inside a container image layer by layer, see which files waste space and stop bloated images from getting into your pipeline.
packages: [dive]
tested: {dive: 0.13.1}
updated: 2026-12-28
---
A container image is built in layers: in a Dockerfile, every instruction that changes files adds one. Deleting a file in a later layer hides it, but its content still travels with the image. dive shows what each layer adds and how much space is wasted.

To build the example you need Docker running. dive can also read an image saved in a file.

## Prepare a wasteful image

This block installs Docker with APT. Skip it if you already have it.

```sh
sudo apt-get update
sudo apt-get install -y docker.io
sudo usermod -aG docker "$(id -un)"
```

The last line lets you use Docker without `sudo`, and it grants permissions equivalent to administrator. It takes effect at the next login: log out and back in before you continue.

The example creates a 20 MB file that stands for a download, copies it to its final place and then deletes the original:

```sh
mkdir -p ~/dive-demo && cd ~/dive-demo
cat > Dockerfile <<'EOF'
FROM busybox:1.37
RUN dd if=/dev/urandom of=/tmp/download.bin bs=1M count=20
RUN mkdir /app && cp /tmp/download.bin /app/data.bin
RUN rm /tmp/download.bin
EOF
docker build -t demo:v1 .
```

## Get a verdict

With the `CI=true` variable, dive does not open its interface: it analyzes the image, applies some rules and reports whether it passes.

```sh
CI=true dive demo:v1
```

```text
…
  efficiency: 54.7639 %
  wastedBytes: 20971520 bytes (21 MB)
  userWastedPercent: 50.0000 %
Inefficient Files:
Count  Wasted Space  File Path
    2         21 MB  /tmp/download.bin
…
Result:FAIL [Total:3] [Passed:0] [Failed:2] [Warn:0] [Skipped:1]
```

`efficiency` is the share of the image that is not duplicated or deleted. `userWastedPercent` measures the waste against what your layers added, without counting the base image.

## Explore the layers

```sh norun
dive demo:v1
```

The left side lists the layers and the right side their files. Below the layers are the wasted space and the paths that cause it.

| Key | What it does |
| --- | --- |
| Up and down arrows | Choose a layer or a file |
| `Tab` | Switch between the layer list and the file tree |
| `Ctrl+A` / `Ctrl+L` | With the layer list active: changes accumulated up to the layer / of that layer only |
| `Space` | In the tree: open or close a folder |
| `Ctrl+U` | In the tree: hide or show unmodified files |
| `Ctrl+F` | Filter files by name |
| `Ctrl+C` | Quit |

Select the second layer, press `Tab` and then `Ctrl+U`: only what that layer changed remains, the file in `/tmp` and two empty folders, `proc` and `sys`, that the build leaves.

## Fix the Dockerfile and compare

The fix is that the extra file never stays in a layer. Here it is written straight to its place; with a real download, download, use and delete it within a single `RUN`.

```sh
cat > Dockerfile.v2 <<'EOF'
FROM busybox:1.37
RUN mkdir /app && dd if=/dev/urandom of=/app/data.bin bs=1M count=20
EOF
docker build -t demo:v2 -f Dockerfile.v2 .
docker images demo --format '{{.Tag}} {{.Size}}'
CI=true dive demo:v2
```

```text
v2 25.4MB
v1 46.4MB
…
Result:PASS [Total:3] [Passed:2] [Failed:0] [Warn:0] [Skipped:1]
```

## Set your own limits

A `.dive-ci` file in the folder where you run dive changes the rules. `lowestEfficiency` and `highestUserWastedPercent` are written between 0 and 1.

```sh
cat > .dive-ci <<'EOF'
rules:
  lowestEfficiency: 0.95
  highestWastedBytes: 5MB
  highestUserWastedPercent: 0.20
EOF
CI=true dive demo:v1 || echo "image rejected"
```

```text
…
Result:FAIL [Total:3] [Passed:0] [Failed:3] [Warn:0] [Skipped:0]
image rejected
```

Because dive ends with an error status, you can put that line, without the part after `||`, in your continuous integration after building the image.

## Analyze without the Docker daemon

If someone hands you an image saved with `docker save`, use `--source docker-archive`. `--json` stores the result in a file for other programs.

```sh
docker save demo:v1 -o demo.tar
dive demo.tar --source docker-archive --json report.json
grep efficiencyScore report.json
```

```text
    "efficiencyScore": 0.5476394725733437,
```

Reading the file does not need the daemon; creating it with `docker save` did.

## Common problems

**`cannot fetch image`.** If the image is not on your machine, dive tries to download it. Check the name with `docker images`. If the next message says `permission denied`, your user is not yet in the `docker` group, or you have not logged in again.

**`dive build` rejects `--ci`.** `dive build` passes its options to `docker build`. In a pipeline, build with `docker build` and then analyze with `dive`.

**The image passes, but it is still large.** dive measures duplicated or deleted files, not programs you do not need. For that, look at the size of each layer and consider a smaller base image.

## Next steps

- [dive documentation](https://github.com/wagoodman/dive), with all the keys, the rules and the configuration.
