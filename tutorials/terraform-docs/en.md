---
title: Document Terraform modules with terraform-docs
description: Generate the tables of variables and outputs from your code, keep the README up to date and check it in your reviews.
packages: [terraform-docs]
tested: {terraform-docs: 0.25.1}
updated: 2026-12-28
---
A Terraform module is a folder of `.tf` files that others reuse. To use it, they need to know which variables it takes and which values it returns. terraform-docs reads the code and writes that reference for you, so you do not copy it by hand and it does not fall behind.

This guide is for you if you write or maintain modules for Terraform or OpenTofu. You do not need either of them installed: terraform-docs only reads the files.

## Prepare an example module

Create a small module with one submodule and a README that already has some text:

```sh
mkdir -p ~/tfdocs-demo/modules/bucket && cd ~/tfdocs-demo
cat > main.tf <<'EOF'
/**
 * Network for the example application.
 */

terraform {
  required_version = ">= 1.6"

  required_providers {
    random = {
      source  = "hashicorp/random"
      version = "~> 3.6"
    }
  }
}

resource "random_pet" "network" {
  prefix = var.name
}

module "logs" {
  source = "./modules/bucket"
  name   = var.name
}
EOF
cat > variables.tf <<'EOF'
variable "name" {
  type        = string
  description = "Prefix for every resource."
}

variable "cidr" {
  type        = string
  description = "Address range of the network."
  default     = "192.0.2.0/24"
}

variable "tags" {
  type    = map(string)
  default = {}
}
EOF
cat > outputs.tf <<'EOF'
output "network_name" {
  description = "Generated name of the network."
  value       = random_pet.network.id
}
EOF
cat > modules/bucket/main.tf <<'EOF'
variable "name" {
  type        = string
  description = "Name of the bucket."
}

output "bucket" {
  description = "Bucket name."
  value       = "${var.name}-logs"
}
EOF
printf '# network\n\nNotes written by hand.\n' > README.md
```

## See the documentation on screen

The path is the folder of the module, and `markdown table` chooses the format:

```sh
terraform-docs markdown table .
```

```text
Network for the example application.

## Requirements
…
## Inputs

| Name | Description | Type | Default | Required |
| ---- | ----------- | ---- | ------- | :------: |
| <a name="input_cidr"></a> [cidr](#input\_cidr) | Address range of the network. | `string` | `"192.0.2.0/24"` | no |
| <a name="input_name"></a> [name](#input\_name) | Prefix for every resource. | `string` | n/a | yes |
| <a name="input_tags"></a> [tags](#input\_tags) | n/a | `map(string)` | `{}` | no |
…
```

The comment that opens `main.tf`, between `/**` and `*/`, becomes the introduction. The other sections list requirements, providers, modules, resources, inputs and outputs. A variable is required when it has no `default`.

## Insert it into the README

With `--output-file`, the result goes into a file. terraform-docs writes it between two marker comments and leaves the rest as it was. If the file has no markers, they are added at the end.

```sh
terraform-docs markdown table --output-file README.md .
head -n 6 README.md
tail -n 1 README.md
```

```text
README.md updated successfully
# network

Notes written by hand.

<!-- BEGIN_TF_DOCS -->
Network for the example application.
<!-- END_TF_DOCS -->
```

Edit your own text outside the markers. Whatever is between them is replaced on every run.

## Check that it is up to date

`--output-check` writes nothing: it compares and fails if the file no longer matches the code. It is useful before a commit or in continuous integration, the automatic checks that run on each change. Here you change a description:

```sh
sed -i 's/Address range of the network./CIDR block of the network./' variables.tf
terraform-docs markdown table --output-file README.md --output-check .
```

```text
Error: README.md is out of date
```

The exit status is 1, so a script stops there. Generate again and the check passes:

```sh
terraform-docs markdown table --output-file README.md .
terraform-docs markdown table --output-file README.md --output-check .
```

```text
README.md updated successfully
README.md is up to date
```

## Get other formats

`tfvars hcl` writes a file of values to fill in, one line per variable. A variable with no default gets an empty value:

```sh
terraform-docs tfvars hcl .
```

```text
cidr = "192.0.2.0/24"
name = ""
tags = {}
```

`json` suits other programs that need the list of variables:

```sh
terraform-docs json . > module.json
grep -A 3 '"name": "cidr"' module.json
```

```text
      "name": "cidr",
      "type": "string",
      "description": "CIDR block of the network.",
      "default": "192.0.2.0/24",
```

`terraform-docs --help` shows the rest of the formats.

## Save the options in the project

A `.terraform-docs.yml` file in the module folder saves you from repeating options. This one puts required variables first (`sort`), removes the HTML anchors from the names (`anchor`) and also documents each folder inside `modules` (`recursive`):

```sh
cat > .terraform-docs.yml <<'EOF'
formatter: markdown table
output:
  file: README.md
  mode: inject
sort:
  by: required
settings:
  anchor: false
recursive:
  enabled: true
  path: modules
EOF
terraform-docs .
grep -E '^\| (name|cidr|tags) ' README.md
```

```text
README.md updated successfully
modules/bucket/README.md updated successfully
| name | Prefix for every resource. | `string` | n/a | yes |
| cidr | CIDR block of the network. | `string` | `"192.0.2.0/24"` | no |
| tags | n/a | `map(string)` | `{}` | no |
```

From now on `terraform-docs .` is enough. Commit the file so everyone gets the same result.

## Common problems

**A variable shows `n/a` as its description.** It has none. Add `description`, or write a comment on the line above the variable:

```sh
sed -i 's/^variable "tags" {/# Labels added to every resource.\n&/' variables.tf
terraform-docs . > /dev/null
grep '^| tags ' README.md
```

```text
| tags | Labels added to every resource. | `map(string)` | `{}` | no |
```

**Another format ends up inside the README.** The `output` section of the configuration file also applies to `tfvars` or `json`, so they replace the documentation. To see them on screen, point to an empty configuration file:

```sh
touch empty.yml
terraform-docs tfvars hcl --config empty.yml .
```

```text
cidr = "192.0.2.0/24"
name = ""
tags = {}
```

**The help text appears instead of the documentation.** Without a format on the command line or `formatter` in the configuration, terraform-docs does not know what to write. Use `terraform-docs markdown table .`.

**It reports `Unclosed configuration block`.** A `.tf` file in the folder has a syntax error, in this case a missing closing brace. Fix the code before generating.

## Next steps

- [terraform-docs documentation](https://terraform-docs.io/), with every configuration key.
- [Source code and release notes](https://github.com/terraform-docs/terraform-docs).
