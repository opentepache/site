---
title: Manage DigitalOcean from the terminal with doctl
description: Check an app spec, connect your account, list resources with the columns you want and create or delete a server from the terminal.
packages: [doctl]
tested: {doctl: 2.20.0}
updated: 2026-12-28
---
doctl is the command line client for DigitalOcean, a cloud provider. With it you create servers, deploy applications and look at what you have running without opening the web panel, and you can put those steps in a script.

This guide is for you if you are starting to use it. You can check an app definition without an account. For everything else you need a DigitalOcean account and an internet connection: commands send your requests to DigitalOcean, and the resources you create are billed to you.

## Prepare an example

App Platform is the DigitalOcean service that builds and runs an application from a repository. It is described in a file called a spec. Create one in a new folder:

```sh
mkdir -p ~/doctl-demo && cd ~/doctl-demo
cat > app.yaml <<'EOF'
name: web-demo
region: fra
services:
  - name: web
    git:
      repo_clone_url: https://example.com/demo.git
      branch: main
    instance_count: 1
    http_port: 8080
EOF
```

## Check a spec without an account

`apps spec validate` with `--schema-only` checks that the fields exist and have the right type. It does not contact DigitalOcean, so it works before you sign in. If the file is correct, it prints it back with the keys sorted:

```sh
doctl version
doctl apps spec validate app.yaml --schema-only
```

```text
doctl version 2.20.0-release
API endpoint: https://api.digitalocean.com/
name: web-demo
region: fra
services:
- git:
    branch: main
    repo_clone_url: https://example.com/demo.git
  http_port: 8080
  instance_count: 1
  name: web
```

A misspelled key is reported with its name:

```sh
sed 's/http_port/http_prot/' app.yaml > typo.yaml
doctl apps spec validate typo.yaml --schema-only
```

```text
Error: parsing app spec: json: unknown field "http_prot"
→ run doctl apps spec validate --help
```

This check does not confirm that the repository exists or that the values make sense to the service.

## Connect your account

Create an API token in the control panel of DigitalOcean. A token is a long password for programs: give it only the permissions you need and do not paste it into a command, where it would stay in the shell history. `auth init` asks for it and hides what you type.

A context is a saved account under a name you choose, here `work`. `switch` makes it the default, and `account get` confirms that the token works:

```sh norun
doctl auth init --context work
doctl auth switch --context work
doctl auth list
doctl account get
```

The token is saved as plain text in `~/.config/doctl/config.yaml`, readable only by your user. Do not copy that file into a repository. To sign in through the browser instead of creating a token, use `doctl auth login --context work` in place of `auth init`.

## List what you have

Servers are called Droplets. `--format` chooses the columns, `--no-header` removes the titles so another program can read the lines, and `-o json` returns every field:

```sh norun
doctl compute droplet list
doctl compute droplet list --format ID,Name,PublicIPv4,Status
doctl compute droplet list --format Name,PublicIPv4 --no-header
doctl compute droplet list -o json
```

Other resources are used in a similar way: the name of the resource and then an action, such as `doctl kubernetes cluster list` or `doctl databases list`. Add `--help` at any level to see what comes next.

## Create and delete a Droplet

A Droplet needs a size and an image, and it is worth choosing the region and an SSH key. These commands list the valid values:

```sh norun
doctl compute region list
doctl compute size list --format Slug,Memory,VCPUs,PriceMonthly
doctl compute image list-distribution --format Slug,Name
doctl compute ssh-key list
```

Creating a Droplet starts a charge that lasts until you delete it, not until you turn it off. Replace `12345678` with the ID or fingerprint of your key. `--wait` holds the terminal until the server is ready:

```sh norun
doctl compute droplet create demo-1 --region fra1 --size s-1vcpu-1gb \
  --image debian-13-x64 --ssh-keys 12345678 --wait
```

Deleting destroys the server and its disk, and cannot be undone. Look at the list first. doctl asks you to confirm before it does it:

```sh norun
doctl compute droplet delete demo-1
```

`--force` skips the question. Keep it for scripts that you have already tried.

## Deploy the application

`propose` asks DigitalOcean to check the spec and estimate the monthly cost without creating anything. `create` does create the app, and it can be billed. Change `repo_clone_url` to your own repository first:

```sh norun
doctl apps propose --spec app.yaml
doctl apps create --spec app.yaml --wait
```

For a private repository, or one on GitHub or GitLab connected to your account, the spec uses other fields. The documentation linked below describes them.

## Common problems

**It says that an access token is required.** You have not signed in, or the current context has no token:

```sh
doctl compute droplet list
```

```text
Error: Unable to initialize DigitalOcean API client: access token is required. (hint: run 'doctl auth init')
```

Run `doctl auth init`, or check the selected context with `doctl auth list`.

**A script cannot answer the questions.** The token prompt of `auth init` and the confirmation of `delete` need a terminal. In a script, take the token from the secret store of your system, put it in the `DIGITALOCEAN_ACCESS_TOKEN` variable and add `--context default` to each command. With any other context, such as `work`, doctl ignores the variable and uses the saved token. Add `--force` only to the deletions you want.

**The command works on another account than you expected.** The default context decides. Check it with `doctl auth list`, or add `--context` with the name to a single command.

## Next steps

- [doctl documentation](https://docs.digitalocean.com/reference/doctl/), with the reference for every command.
- [App spec reference](https://docs.digitalocean.com/products/app-platform/reference/app-spec/).
- [Source code and release notes](https://github.com/digitalocean/doctl).
