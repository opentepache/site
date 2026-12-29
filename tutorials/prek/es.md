---
title: Revisa tu código antes de cada commit con prek
description: Configura hooks de Git con prek que limpian espacios, validan YAML y revisan scripts de shell en cada commit, con herramientas locales.
packages: [prek]
tested: {prek: 0.6.2}
updated: 2026-12-28
---
Un hook de Git es un programa que Git ejecuta en un momento concreto, por ejemplo justo antes de guardar un commit. prek gestiona esos hooks desde un archivo del repositorio, para que los espacios sobrantes, un YAML roto o una línea peligrosa de un script se detecten antes de entrar en el historial. Lee la configuración de `pre-commit`, otro gestor de hooks, y además tiene formato propio, `prek.toml`.

Esta guía es para quien trabaja con Git y quiere las mismas revisiones en cada commit. Los ejemplos usan hooks incluidos en prek y ShellCheck, un programa que revisa scripts de shell, instalado con APT. No se descarga nada más.

## Prepara un repositorio

Instala ShellCheck desde tu distribución, para lo que hace falta `sudo`, y crea un repositorio vacío:

```sh
sudo apt-get install -y shellcheck
mkdir -p ~/prek-demo && cd ~/prek-demo
git init -q -b main
git config user.name "Ana"
git config user.email "ana@example.com"
```

## Elige los hooks

El archivo enumera de dónde sale cada hook. Los de `builtin` vienen dentro de prek. Los de `local` los defines tú: aquí `language = "system"` significa «usa el programa ya instalado», y `types = ["shell"]` le pasa solo scripts de shell.

```sh
cat > prek.toml <<'EOF'
[[repos]]
repo = "builtin"
hooks = [
  { id = "trailing-whitespace" },
  { id = "end-of-file-fixer" },
  { id = "check-yaml" },
]

[[repos]]
repo = "local"
hooks = [
  { id = "shellcheck", name = "shellcheck", entry = "shellcheck", language = "system", types = ["shell"] },
]
EOF
prek validate-config prek.toml
```

```text
success: All configs are valid
```

## Actívalos y haz un commit

`install` escribe el script que Git llamará antes de cada commit. Vale solo para este clon, así que cada persona lo ejecuta una vez:

```sh
prek install
```

```text
Installed Git hook at `.git/hooks/pre-commit`
```

Ahora crea un script con una variable sin comillas y un YAML con espacios al final y sin salto de línea:

```sh
printf '#!/bin/bash\nrm $1\n' > clean.sh
printf 'name: demo   \nport: 8080' > app.yaml
git add .
git commit -m "Agrega la configuración"
```

```text
trim trailing whitespace.................................................Failed
- hook id: trailing-whitespace
- description: Trims trailing whitespace
- exit code: 1
- files were modified by this hook

  Fixing app.yaml
fix end of files.........................................................Failed
- hook id: end-of-file-fixer
- description: Ensures that a file is either empty, or ends with one newline
- exit code: 1
- files were modified by this hook

  Fixing app.yaml
check yaml...............................................................Passed
shellcheck...............................................................Failed
- hook id: shellcheck
- exit code: 1

  In clean.sh line 2:
  rm $1
     ^-- SC2086 (info): Double quote to prevent globbing and word splitting.

  Did you mean: 
  rm "$1"

  For more information:
    https://www.shellcheck.net/wiki/SC2086 -- Double quote to prevent globbing ...
```

El commit no se crea. Los dos primeros hooks corrigieron `app.yaml` por su cuenta e informan un fallo para que puedas mirar el cambio. ShellCheck solo explica qué está mal, y la corrección es tuya.

Arregla el script, vuelve a agregar los archivos para incluir las correcciones y haz el commit:

```sh
printf '#!/bin/bash\nrm -- "$1"\n' > clean.sh
git add .
git commit -q -m "Agrega la configuración"
```

```text
trim trailing whitespace.................................................Passed
fix end of files.........................................................Passed
check yaml...............................................................Passed
shellcheck...............................................................Passed
```

## Ejecuta las revisiones a mano

Sin argumentos, `prek run` revisa los archivos que agregaste para el commit. `--all-files` revisa todos los archivos que Git sigue, útil la primera vez en un proyecto que ya existe. Con el nombre de un hook se ejecuta solo ese:

```sh
prek run --all-files
prek run shellcheck --all-files
```

Puedes probar un archivo en cuanto lo agregas, sin esperar al commit. Este está roto:

```sh
printf 'x: [1\n' > new.yaml
git add new.yaml
prek run check-yaml
```

```text
check yaml...............................................................Failed
- hook id: check-yaml
- description: Checks YAML files for parseable syntax
- exit code: 1

  new.yaml: Failed to yaml decode (unclosed bracket '[' at line 1, column 4)
```

## Salta una revisión una vez

La variable `SKIP` recibe los nombres de los hooks que quieres omitir, separados por comas. Los demás se ejecutan:

```sh
SKIP=check-yaml git commit -q -m "WIP"
```

`git commit --no-verify` los omite todos. Usa cualquiera de los dos solo cuando sepas por qué falla la revisión, porque el archivo sigue mal.

## Agrega hooks de otros repositorios

prek también puede traer hooks publicados por otras personas. Indicas la dirección y una versión fija en `rev`:

```toml
[[repos]]
repo = "https://github.com/pre-commit/pre-commit-hooks"
rev = "v6.0.0"
hooks = [{ id = "check-merge-conflict" }]
```

Ejecutar esos hooks descarga código de ese repositorio y lo corre en tu equipo. Si un hook necesita un lenguaje como Python, prek también puede descargarlo, fuera de APT, en `~/.cache/prek`. Agrega solo orígenes en los que confíes. `prek update` cambia cada `rev` por una versión más nueva; revisa el cambio antes de hacer el commit.

## Problemas comunes

**Un archivo nuevo no se revisa.** De forma predeterminada, prek mira los archivos agregados a Git. Aquí `draft.yaml` está roto, pero todavía sin agregar:

```sh
printf 'y: [2\n' > draft.yaml
prek run check-yaml
```

```text
check yaml...........................................(no files to check)Skipped
```

**El commit sigue fallando después de que un hook arregló un archivo.** La corrección está en tu carpeta, pero no en el commit. Ejecuta `git add` otra vez.

**prek no se puede actualizar a sí mismo.** Las actualizaciones llegan por APT, así que esta orden termina con un error:

```sh
prek self update
```

```text
error: Self-update is only available for prek binaries installed via the standalone installation scripts.
hint: If you installed prek with pip, brew, or another package manager, update prek with `pip install --upgrade`, `brew upgrade`, or similar.
```

**Quieres quitar el hook.** Esto borra el script que escribió `install` y conserva tu configuración:

```sh
prek uninstall
```

```text
Uninstalled `pre-commit`
```

## Para seguir

- [Documentación de prek](https://prek.j178.dev/), en inglés, con toda la configuración.
- [Hooks incluidos](https://prek.j178.dev/built-in-hooks/) y sus opciones.
