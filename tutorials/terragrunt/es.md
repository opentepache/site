---
title: Organiza entornos de OpenTofu con Terragrunt
description: Divide tu infraestructura en unidades, mira en qué orden van, revisa su configuración y elige solo lo que toca un cambio.
packages: [terragrunt]
tested: {terragrunt: 1.2.4}
updated: 2026-12-28
---
Terragrunt es una capa sobre OpenTofu y Terraform, las herramientas que crean infraestructura a partir de archivos de configuración. Permite tener una carpeta por entorno y por pieza, compartir los ajustes comunes y ejecutar varias en el orden correcto. Esta guía es para quien ya usa una de esas herramientas y ve que sus copias de la configuración empiezan a diferir entre sí.

Para Terragrunt, cada carpeta con un archivo `terragrunt.hcl` es una unidad. Hasta «Planifica y aplica varias unidades» basta con Terragrunt. Para planificar y aplicar necesitas además OpenTofu o Terraform, que se consiguen aparte: ni Debian ni este paquete los incluyen.

## Prepara un proyecto de ejemplo

El proyecto tiene un módulo y dos entornos, cada uno con una red y una aplicación que depende de ella. El módulo solo declara variables y una salida, así que no crea ningún recurso real.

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

Cada unidad incorpora `root.hcl` con `include`, y ese archivo toma el nombre del entorno de la carpeta. Los `inputs` pasan a ser las variables del módulo. El bloque `dependency` lee las salidas de otra unidad.

## Mira las unidades y su orden

`find` enumera las unidades. Con `--dag` las ordena según sus dependencias, de modo que lo que hay que crear antes aparece antes. `list --tree --dag` dibuja esa misma relación como un árbol.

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

## Comprueba qué recibe una unidad

`render` muestra la configuración de una unidad con los `include` y las variables ya resueltos. Ejecútalo dentro de su carpeta. `--log-level error` oculta los mensajes de avance.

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

La red todavía no existe y por eso no tiene salidas: Terragrunt usa `mock_outputs`, los valores provisionales. La línea `mock_outputs_allowed_terraform_commands` evita que un `apply` use un valor inventado: de las órdenes que ejecutan OpenTofu o Terraform, solo los admite en `validate` y `plan`. `render` los muestra en cualquier caso.

## Detecta errores antes de ejecutar

`hcl fmt` deja los archivos con el formato estándar. Con `--check` no cambia nada y falla si algo no lo cumple; `--diff` muestra lo que cambiaría. El ejemplo quita unos espacios a propósito y después corrige el archivo:

```sh
sed -i 's/name = "network"/name="network"/' dev/network/terragrunt.hcl
terragrunt hcl fmt --check --diff
terragrunt hcl fmt
```

La comprobación muestra esta diferencia, seguida del mensaje de error:

```text
…
 inputs = {
-  name="network"
+  name = "network"
 }
…
```

`hcl validate --inputs` compara los `inputs` de una unidad con las variables de su módulo. Aquí escribes mal uno en la red de producción:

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

`--log-format bare` acorta cada línea y quita los colores. Devuelve el nombre a su sitio y regresa a `live`:

```sh
sed -i 's/nme = "network"/name = "network"/' terragrunt.hcl
cd ../..
```

## Elige solo lo que cambió

Terragrunt puede comparar dos ramas de Git y quedarse con las unidades afectadas. Instala Git si no lo tienes:

```sh
sudo apt-get install -y git
```

Guarda el proyecto en una rama `main`. El archivo `.gitignore` deja fuera `.terragrunt-cache`, la carpeta donde Terragrunt copia los módulos. Después cambia la red de desarrollo en otra rama:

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

`--filter-affected` compara la rama predeterminada con tu commit actual. Toma el nombre del ajuste `init.defaultBranch` de Git, o usa `main` si no lo has definido. Para incluir las unidades que dependen de la que cambió, escribe la comparación con `--filter` y pon `...` delante:

```sh
terragrunt find --filter '...[main...HEAD]'
```

```text
live/dev/app
live/dev/network
```

## Planifica y aplica varias unidades

Con OpenTofu o Terraform instalado, `run --all` ejecuta la misma orden en todas las unidades que hay bajo la carpeta actual, respetando las dependencias. `--filter` reduce la selección, aquí al entorno de desarrollo:

```sh norun
terragrunt run --all --filter './dev/**' plan
```

Revisa el plan antes de aplicar. `apply` crea o modifica infraestructura real, y con `--all` Terragrunt pregunta una sola vez y luego aplica cada unidad sin volver a preguntar:

```sh norun
terragrunt run --all --filter './dev/**' apply
```

Para una sola unidad, entra en su carpeta y usa `terragrunt plan` o `terragrunt apply`.

## Problemas comunes

**El mensaje dice que faltan `terraform` y `tofu` en tu `PATH`.** Las órdenes que ejecutan la herramienta de infraestructura necesitan una de las dos instalada. `find`, `list`, `render` y `hcl`, tal como se usan aquí, no.

**Terragrunt no encuentra `root.hcl`.** La función `find_in_parent_folders` busca hacia arriba desde la unidad. El error incluye `ParentFileNotFoundError` cuando ninguna carpeta superior tiene el archivo, casi siempre porque la unidad se copió fuera del árbol.

**Un aviso dice que una dependencia no tiene salidas.** Es normal mientras no la apliques. Si la unidad no tiene `mock_outputs`, `render` indica además que el atributo `outputs` no existe.

**`--filter-affected` falla con `Not a valid object name`.** La rama indicada en `init.defaultBranch` no existe en este repositorio. Escribe la tuya en la comparación:

```sh
terragrunt find --filter '[main...HEAD]'
```

```text
live/dev/network
```

## Para seguir

- [Documentación de Terragrunt](https://docs.terragrunt.com/), en inglés, con la referencia de bloques y órdenes.
- [Código fuente y notas de cada versión](https://github.com/gruntwork-io/terragrunt).
