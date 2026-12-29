---
title: Organize OpenTofu environments with Terragrunt
description: Split your infrastructure into units, see their order, check settings before running and select only what a change touches.
packages: [terragrunt]
tested: {terragrunt: 1.2.4}
updated: 2026-12-28
---
Terragrunt is a layer on top of OpenTofu and Terraform, the tools that create infrastructure from configuration files. It lets you keep one folder per environment and per piece, share the common settings and run several of them in the right order. This guide is for you if you already use one of those tools and your copies of the configuration are starting to drift apart.

Terragrunt calls each folder with a `terragrunt.hcl` file a unit. You can follow everything before “Plan and apply several units” with Terragrunt alone. To plan and apply you also need OpenTofu or Terraform, which you have to get separately: neither Debian nor this package includes them.

## Prepare an example project

The project has one module and two environments, each with a network and an application that depends on it. The module only declares variables and an output, so it creates no real resources.

```sh
mkdir -p ~/tg-demo/modules/service && cd ~/tg-demo
cat > modules/service/main.tf <<'EOT'
variable "name" {
  type = string
}

variable "environment" {
  type = string
}

variable "network_id" {
  type    = string
  default = ""
}

output "id" {
  value = "${var.environment}-${var.name}"
}
EOT
mkdir -p live/dev/network live/dev/app live/prod/network live/prod/app
cat > live/root.hcl <<'EOT'
locals {
  environment = split("/", path_relative_to_include())[0]
}

inputs = {
  environment = local.environment
}
EOT
for env in dev prod; do
cat > live/$env/network/terragrunt.hcl <<'EOT'
include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../modules//service"
}

inputs = {
  name = "network"
}
EOT
cat > live/$env/app/terragrunt.hcl <<'EOT'
include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../../modules//service"
}

dependency "network" {
  config_path = "../network"

  mock_outputs = {
    id = "mock-network"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

inputs = {
  name       = "app"
  network_id = dependency.network.outputs.id
}
EOT
done
cd live
```

Each unit pulls in `root.hcl` with `include`, and that file takes the environment name from the folder. The `inputs` become the variables of the module. The `dependency` block reads the outputs of another unit.

## See the units and their order

`find` lists the units. With `--dag` it sorts them by dependencies, so what has to be created first comes first. `list --tree --dag` draws the same relationship as a tree.

```sh
terragrunt find --dag
terragrunt list --tree --dag
```

```text
dev/network
prod/network
dev/app
prod/app
.
├── dev/network
│   ╰── dev/app
╰── prod/network
    ╰── prod/app
```

## Check what a unit receives

`render` prints the configuration of a unit after the includes and variables are resolved. Run it inside the unit folder. `--log-level error` hides the progress messages.

```sh
cd dev/app
terragrunt render --log-level error
cd ../..
```

```text
terraform {
  source = "../../../modules//service"
}
dependency "network" {
  config_path = "../network"
  mock_outputs = {
    id = "mock-network"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}
inputs = {
  environment = "dev"
  name        = "app"
  network_id  = "mock-network"
}
```

The network has not been created, so it has no outputs yet and Terragrunt uses `mock_outputs`, the stand-in values. The `mock_outputs_allowed_terraform_commands` line keeps `apply` from using a made-up value: of the commands that run OpenTofu or Terraform, it allows only `validate` and `plan`. `render` shows the stand-in values either way.

## Catch mistakes before running

`hcl fmt` puts the files in the standard format. With `--check` it changes nothing and fails if something is not formatted; `--diff` shows what it would change. This example removes some spaces on purpose and then fixes the file:

```sh
sed -i 's/name = "network"/name="network"/' dev/network/terragrunt.hcl
terragrunt hcl fmt --check --diff
terragrunt hcl fmt
```

The check shows this difference, followed by the error message:

```text
…
 inputs = {
-  name="network"
+  name = "network"
 }
…
```

`hcl validate --inputs` compares the `inputs` of a unit with the variables of its module. Here you misspell one in the production network:

```sh
sed -i 's/name = "network"/nme = "network"/' prod/network/terragrunt.hcl
cd prod/network
terragrunt hcl validate --inputs --log-format bare
```

```text
…
WARN[0000] The following inputs passed in by terragrunt are unused:

WARN[0000] 	- nme
…
ERRO[0000] The following required inputs are missing:

ERRO[0000] 	- name
…
```

`--log-format bare` shortens each line and removes the colors. Restore the name and go back to `live`:

```sh
sed -i 's/nme = "network"/name = "network"/' terragrunt.hcl
cd ../..
```

## Select only what changed

Terragrunt can compare two Git branches and keep the affected units. Install Git if you do not have it:

```sh
sudo apt-get install -y git
```

Save the project in a `main` branch. The `.gitignore` file leaves out `.terragrunt-cache`, the folder where Terragrunt copies the modules. Then change the development network on another branch:

```sh
cd ~/tg-demo
echo '.terragrunt-cache/' > .gitignore
git init -q -b main && git add .
git -c user.name=Ana -c user.email=ana@example.com commit -qm "Initial project"
git switch -q -c rename-network
sed -i 's/"network"$/"net"/' live/dev/network/terragrunt.hcl
git -c user.name=Ana -c user.email=ana@example.com commit -qam "Rename network"
cd live
terragrunt find --filter-affected
```

```text
live/dev/network
```

`--filter-affected` compares the default branch with your current commit. It takes the name from the `init.defaultBranch` setting in Git, or `main` if you have not set it. To include the units that depend on the changed one, write the comparison yourself with `--filter` and put `...` before it:

```sh
terragrunt find --filter '...[main...HEAD]'
```

```text
live/dev/app
live/dev/network
```

## Plan and apply several units

With OpenTofu or Terraform installed, `run --all` runs the same order in every unit below the current folder, respecting the dependencies. `--filter` narrows the selection, here to the development environment:

```sh norun
terragrunt run --all --filter './dev/**' plan
```

Review the plan before applying. `apply` creates or changes real infrastructure, and with `--all` Terragrunt asks once and then applies each unit without asking again:

```sh norun
terragrunt run --all --filter './dev/**' apply
```

For a single unit, enter its folder and use `terragrunt plan` or `terragrunt apply`.

## Common problems

**The message says `terraform` and `tofu` are missing from your `PATH`.** Commands that run the infrastructure tool need one of the two installed. `find`, `list`, `render` and `hcl`, as used here, do not.

**Terragrunt cannot find `root.hcl`.** The `find_in_parent_folders` function searches upwards from the unit. The error includes `ParentFileNotFoundError` when no parent folder has the file, usually because the unit was copied outside the tree.

**A warning says a dependency has no outputs.** It is expected until you apply that dependency. If the unit has no `mock_outputs`, `render` also reports that the `outputs` attribute does not exist.

**`--filter-affected` fails with `Not a valid object name`.** The branch named in `init.defaultBranch` does not exist in this repository. Name yours in the comparison:

```sh
terragrunt find --filter '[main...HEAD]'
```

```text
live/dev/network
```

## Next steps

- [Terragrunt documentation](https://docs.terragrunt.com/), with the reference for blocks and commands.
- [Source code and release notes](https://github.com/gruntwork-io/terragrunt).
