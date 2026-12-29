---
title: Run your GitHub Actions workflows locally with act
description: Try a workflow on your own machine before you push. Run jobs, pick an event, pass secrets and read the results, all from the terminal.
packages: [act]
tested: {act: 0.2.99}
updated: 2026-12-28
---
Changing a GitHub Actions workflow often turns into a series of commits made only to see whether it runs. act reads the workflow files of your project and runs their jobs on your machine, inside containers. You see each step and its output in the terminal, without pushing anything.

This guide is for people who already have workflows, or are writing the first one. You need Docker, which APT installs along with act as a recommended package, unless you turned that off or already have Podman. act downloads the container image the first time, so you also need a network connection. No GitHub account is needed. The command is called `act-cli`, while the project documentation calls it `act`.

## Set up a sample project

Your user has to be able to talk to Docker. If `docker ps` answers with a permission error, add yourself to the `docker` group and log in again. Members of that group can do anything root can, so only do it on your own machine.

```sh norun
sudo usermod -aG docker "$USER"
```

Now create a small project with one workflow of two jobs. The first line installs git with APT, in case you do not have it:

```sh
sudo apt-get install -y git
mkdir -p ~/act-demo/.github/workflows && cd ~/act-demo
git init -q
cat > .github/workflows/ci.yml <<'EOF'
name: CI
on:
  push:
  workflow_dispatch:
    inputs:
      name:
        description: Who to greet
        default: world

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Run tests
        run: bash test.sh

  greet:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - name: Greet
        run: echo "Hello, ${{ inputs.name || 'world' }} from $GITHUB_EVENT_NAME"
EOF
echo 'echo "2 tests passed"' > test.sh
echo '-P ubuntu-latest=node:24-bookworm-slim' > .actrc
git add .
git -c user.name=Ana -c user.email=ana@example.com commit -qm "Add CI"
```

The last file, `.actrc`, holds options that act reads on every run. Here, `-P` says which image stands in for the `ubuntu-latest` runner. The one chosen is the small official Node image, which is enough for this example and quick to download. In a project without this file, act asks the first time which image to use; the largest of its three options downloads about 17 GB.

## See which jobs there are

The `-l` option lists jobs without running them:

```sh
act-cli -l
```

```text
…
Stage  Job ID  Job name  Workflow name  Workflow file  Events                
0      test    test      CI             ci.yml         push,workflow_dispatch
1      greet   greet     CI             ci.yml         push,workflow_dispatch
```

The stage shows the order: `greet` waits for `test` because of `needs`. To go one step further without creating containers, `act-cli -n` does a dry run, which walks through the steps without executing them:

```sh
act-cli -n | grep 'Job '
```

```text
…
*DRYRUN* [CI/test] 🏁  Job succeeded
*DRYRUN* [CI/greet] 🏁  Job succeeded
```

## Run the workflow

With no arguments, act simulates a `push` event and runs every job that reacts to it:

```sh
act-cli
```

```text
…
[CI/test] ⭐ Run Main Run tests
…
[CI/test]   | 2 tests passed
[CI/test]   ✅  Success - Main Run tests [105.576637ms]
…
[CI/greet]   | Hello, world from push
…
[CI/greet] 🏁  Job succeeded
```

Lines that start with `|` are the output of your steps; the rest is act telling you what it does. The `actions/checkout` step does not download anything from GitHub: act copies the folder you are in, including changes you have not committed and leaving out what `.gitignore` lists. Other actions are downloaded from GitHub.

If a step fails, the command ends with status 1, so you can use it in a script or a Git hook.

## Choose the job and the event

`-j` runs one job, together with the jobs it needs. To simulate a different event, write its name after the command. `--input` fills in the inputs of a manual run (`workflow_dispatch`):

```sh
act-cli workflow_dispatch --input name=Ana -j greet | grep -E '\||Job '
```

```text
…
[CI/test]   | 2 tests passed
[CI/test] 🏁  Job succeeded
[CI/greet]   | Hello, Ana from workflow_dispatch
[CI/greet] 🏁  Job succeeded
```

The `grep` keeps only the step output and the result of each job.

## Pass secrets

act does not know the secrets stored in your GitHub repository. You give it your own, ideally test values. This workflow prints one so you can see what happens:

```sh
cat > .github/workflows/deploy.yml <<'EOF'
name: Deploy
on: workflow_dispatch
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - name: Check token
        env:
          DEPLOY_TOKEN: ${{ secrets.DEPLOY_TOKEN }}
        run: |
          echo "token: $DEPLOY_TOKEN"
          echo "length: ${#DEPLOY_TOKEN}"
EOF
echo '.secrets' >> .gitignore
echo 'DEPLOY_TOKEN=not-a-real-value' > .secrets
act-cli workflow_dispatch -W .github/workflows/deploy.yml | grep -E '\||Job '
```

```text
…
[Deploy/deploy]   | token: ***
[Deploy/deploy]   | length: 16
[Deploy/deploy] 🏁  Job succeeded
```

act reads the `.secrets` file on its own and hides the values in the log. The `.gitignore` line keeps that file out of your commits. `-W` picks a single workflow file.

To avoid writing a secret to disk, `-s DEPLOY_TOKEN` takes it from the environment variable with that name. Do not type the value on the command line, because it would stay in your shell history.

## Common problems

**A tool is missing: `command not found`.** The image you use is not the GitHub runner and has far fewer programs. Here is a job that calls `jq`:

```sh
cat > .github/workflows/tools.yml <<'EOF'
name: Tools
on: workflow_dispatch
jobs:
  tools:
    runs-on: ubuntu-latest
    steps:
      - run: jq --version
EOF
act-cli workflow_dispatch -W .github/workflows/tools.yml | grep -E '\||Job '
```

```text
…
Error: Job 'tools' failed
[Tools/tools]   | /var/run/act/workflow/0: line 2: jq: command not found
[Tools/tools] 🏁  Job failed
```

Install the tool in a step of the workflow, or point `-P` to a fuller image such as `catthehacker/ubuntu:act-latest`, which takes around 1.7 GB of disk.

**A secret arrives empty.** act does not stop when a secret is missing: the value is blank and the job can still succeed. Check the name in `.secrets` or in `-s`.

**Every run asks the registry for the image.** That is the default. `--pull=false` uses the copy you already have, which helps on a slow connection.

**Your notes say `act` and the shell does not find it.** The command here is `act-cli`. If you do not have another program called `act`, you can add `alias act=act-cli` to `~/.bashrc` (the same line works in `~/.zshrc`; in Fish, run `alias --save act act-cli`).

## Next steps

- [act documentation](https://nektosact.com), with event files, matrices and runner images.
- [Source code and release notes](https://github.com/nektos/act).
