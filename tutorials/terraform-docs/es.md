---
title: Documenta módulos de Terraform con terraform-docs
description: Genera las tablas de variables y salidas a partir del código, mantén el README al día y compruébalo en tus revisiones.
packages: [terraform-docs]
tested: {terraform-docs: 0.25.1}
updated: 2026-12-28
---
Un módulo de Terraform es una carpeta de archivos `.tf` que otras personas reutilizan. Para usarlo necesitan saber qué variables admite y qué valores devuelve. terraform-docs lee el código y redacta esa referencia, así no la copias a mano ni se queda atrasada.

Esta guía es para quien escribe o mantiene módulos de Terraform u OpenTofu. No necesitas tener instalado ninguno de los dos: terraform-docs solo lee los archivos.

## Prepara un módulo de ejemplo

Crea un módulo pequeño con un submódulo y un README que ya tiene algo de texto:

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

## Mira la documentación en pantalla

La ruta es la carpeta del módulo y `markdown table` elige el formato:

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

El comentario que abre `main.tf`, entre `/**` y `*/`, sirve de introducción. Las demás secciones enumeran requisitos, proveedores, módulos, recursos, entradas y salidas. Una variable es obligatoria cuando no tiene `default`.

## Insértala en el README

Con `--output-file` el resultado va a un archivo. terraform-docs lo escribe entre dos comentarios que hacen de marcas y deja el resto como estaba. Si el archivo no tiene esas marcas, las añade al final.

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

Escribe tu propio texto fuera de las marcas. Lo que haya entre ellas se sustituye en cada ejecución.

## Comprueba que está al día

`--output-check` no escribe nada: compara y falla si el archivo ya no coincide con el código. Sirve antes de un commit o en integración continua, las comprobaciones automáticas que se ejecutan con cada cambio. Aquí cambias una descripción:

```sh
sed -i 's/Address range of the network./CIDR block of the network./' variables.tf
terraform-docs markdown table --output-file README.md --output-check .
```

```text
Error: README.md is out of date
```

El estado de salida es 1, así que un script se detiene ahí. Vuelve a generar y la comprobación pasa:

```sh
terraform-docs markdown table --output-file README.md .
terraform-docs markdown table --output-file README.md --output-check .
```

```text
README.md updated successfully
README.md is up to date
```

## Obtén otros formatos

`tfvars hcl` escribe un archivo de valores para completar, con una línea por variable. Una variable sin valor por omisión recibe uno vacío:

```sh
terraform-docs tfvars hcl .
```

```text
cidr = "192.0.2.0/24"
name = ""
tags = {}
```

`json` sirve para otros programas que necesiten la lista de variables:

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

`terraform-docs --help` muestra los demás formatos.

## Guarda las opciones en el proyecto

Un archivo `.terraform-docs.yml` en la carpeta del módulo evita repetir opciones. Este pone primero las variables obligatorias (`sort`), quita de los nombres las anclas HTML (`anchor`) y documenta además cada carpeta que hay dentro de `modules` (`recursive`):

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

A partir de aquí basta con `terraform-docs .`. Añade el archivo al repositorio para que todo el equipo obtenga el mismo resultado.

## Problemas comunes

**Una variable aparece con `n/a` como descripción.** No tiene ninguna. Añade `description` o escribe un comentario en la línea anterior a la variable:

```sh
sed -i 's/^variable "tags" {/# Labels added to every resource.\n&/' variables.tf
terraform-docs . > /dev/null
grep '^| tags ' README.md
```

```text
| tags | Labels added to every resource. | `map(string)` | `{}` | no |
```

**Otro formato acaba dentro del README.** La sección `output` del archivo de configuración también vale para `tfvars` o `json`, que sustituyen entonces la documentación. Para verlos en pantalla, indica un archivo de configuración vacío:

```sh
touch empty.yml
terraform-docs tfvars hcl --config empty.yml .
```

```text
cidr = "192.0.2.0/24"
name = ""
tags = {}
```

**Aparece la ayuda en lugar de la documentación.** Sin un formato en la orden ni `formatter` en la configuración, terraform-docs no sabe qué escribir. Usa `terraform-docs markdown table .`.

**Muestra `Unclosed configuration block`.** Algún archivo `.tf` de la carpeta tiene un error de sintaxis, en este caso una llave sin cerrar. Corrige el código antes de generar.

## Para seguir

- [Documentación de terraform-docs](https://terraform-docs.io/), en inglés, con todas las claves de configuración.
- [Código fuente y notas de cada versión](https://github.com/terraform-docs/terraform-docs).
