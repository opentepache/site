---
title: Pin the tool versions of each project with aqua
description: Declare which command line tools a project needs, install those exact versions, verify the downloads and update them when you decide.
packages: [aqua]
tested: {aqua: 2.66.7}
updated: 2026-12-28
---
Two projects often need different versions of the same command line tool, and a team wants everyone to run the same one. With aqua you write the tools and versions in a file, `aqua.yaml`, that lives in the project. aqua downloads them and picks the right one according to the folder you are in.

This guide is for you if you work on several projects or share one. You need an internet connection: aqua downloads its list of known tools and the programs themselves from GitHub, where each project publishes them. Those programs are kept in your home folder, outside APT, so `apt upgrade` does not update them.

## Set up the shell

aqua puts a link for every tool in one folder, which `aqua root-dir` helps you find. Add it to the start of your `PATH`, the list of folders where the shell looks for programs:

```sh
echo 'export PATH="$(aqua root-dir)/bin:$PATH"' >> ~/.bashrc
export PATH="$(aqua root-dir)/bin:$PATH"
```

In Zsh the line is the same and goes in `~/.zshrc`. In Fish use `fish_add_path (aqua root-dir)/bin`.

## Declare and install the tools

`init` creates `aqua.yaml`. `generate -i` adds tools to it, written as `owner/repository@version`, the way they are named on GitHub. Here you add `fzf`, a fuzzy finder, and `jq`, which reads JSON:

```sh
mkdir -p ~/aqua-demo && cd ~/aqua-demo
aqua init
aqua generate -i junegunn/fzf@v0.56.0 jqlang/jq@jq-1.7.1
cat aqua.yaml
```

```text
…
registries:
- type: standard
  ref: v4.611.0 # renovate: depName=aquaproj/aqua-registry
packages:
- name: junegunn/fzf@v0.56.0
- name: jqlang/jq@jq-1.7.1
```

The `registries` section points to the standard list of tools, at the version that was current when you ran `init`, so yours may be different. Now install and check:

```sh
aqua install
jq --version
fzf --version
```

```text
…
jq-1.7.1
0.56.0 (ff16877)
```

aqua also prints progress messages while it downloads. To choose from a searchable list instead of typing names, run `aqua generate -i` with no arguments.

## Use another version in another folder

Create a second project that needs an older `jq`. This time you do not run `install`: aqua downloads a missing version the first time you run the command.

```sh
mkdir -p ~/aqua-old && cd ~/aqua-old
aqua init
aqua generate -i jqlang/jq@jq-1.6
jq --version
cd ~/aqua-demo
jq --version
```

```text
…
jq-1.6
jq-1.7.1
```

The same command gives a different version in each folder. aqua reads the nearest `aqua.yaml`, searching from the current folder upwards.

## Verify the downloads

A checksum is a fingerprint of a file. With checksums on, aqua records the one of every download and refuses a file that does not match. This adds the section to `aqua.yaml`, limited to Linux, and fills the record:

```sh
sed -i '/^registries:/i checksum:\n  enabled: true\n  require_checksum: true\n  supported_envs:\n  - linux' aqua.yaml
aqua update-checksum
ls
grep -c '"checksum"' aqua-checksums.json
```

`ls` shows the new `aqua-checksums.json` next to `aqua.yaml`, and the last line prints how many fingerprints it holds. `require_checksum` also stops the installation of anything that has no fingerprint. Save both files in Git, so your team verifies the same ones.

## Update a version

`update` rewrites `aqua.yaml`. Name a tool and a version, then record the new fingerprints:

```sh
aqua update fzf@v0.57.0
aqua update-checksum
grep fzf aqua.yaml
fzf --version
```

```text
…
- name: junegunn/fzf@v0.57.0
…
0.57.0 (0476a65)
```

Without a version, `aqua update jq` takes the latest release. Review the change in `aqua.yaml` before you save it.

## Have a tool available everywhere

For the tools you want in any folder, keep a configuration of your own and name it in the `AQUA_GLOBAL_CONFIG` variable:

```sh
mkdir -p ~/.config/aqua && cd ~/.config/aqua
aqua init
aqua generate -i jqlang/jq@jq-1.7.1
echo 'export AQUA_GLOBAL_CONFIG="$HOME/.config/aqua/aqua.yaml"' >> ~/.bashrc
export AQUA_GLOBAL_CONFIG="$HOME/.config/aqua/aqua.yaml"
cd ~
jq --version
```

```text
…
jq-1.7.1
```

A project file still wins over the global one.

## Common problems

**It says `command is not found`.** The link exists, but no `aqua.yaml` in this folder or above declares the tool, the global one does not either, and there is no other copy in your `PATH`:

```sh
cd /tmp
fzf --version
```

```text
… ERR aqua failed program=aqua version=2.66.7 env=linux/amd64 exe_name=fzf … error="command is not found"
```

Change to the project folder, or add the tool to the global file.

**It says `checksum is required`.** You added or changed a version in a project that requires checksums. Run `aqua update-checksum` and try again.

**A warning says `API rate limit exceeded`.** GitHub allows few anonymous requests per hour. Create a token with read access to public repositories and provide it in the `AQUA_GITHUB_TOKEN` variable, without writing it in any file of the project. `init` still creates `aqua.yaml`, with an older list of tools.

**The wrong program answers.** Run `aqua which jq` to see which file aqua would run. With `type jq` you can check that the shell finds aqua's link first.

## Next steps

- [aqua documentation](https://aquaproj.github.io/), with configuration, checksums and continuous integration.
- [Standard registry](https://github.com/aquaproj/aqua-registry), with the tools you can declare.
- [Source code and release notes](https://github.com/aquaproj/aqua).
