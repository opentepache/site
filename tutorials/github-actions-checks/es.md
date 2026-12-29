---
title: Revisa tus workflows con actionlint y zizmor
description: Encuentra errores y problemas de seguridad en tus workflows de GitHub Actions antes de subirlos, y corrige los más comunes desde la terminal.
packages: [actionlint, zizmor]
tested: {actionlint: 1.7.12, zizmor: 1.33.1}
updated: 2026-12-28
---
Un workflow con una errata solo falla después de subirlo, y uno que se puede aprovechar para hacer daño quizá no falle nunca. Dos herramientas leen los archivos de `.github/workflows` sin ejecutarlos. actionlint busca errores: claves que no existen, expresiones mal escritas, trabajos que dependen de otros que no están. zizmor busca problemas de seguridad.

Esta guía es para quien escribe o revisa workflows. Necesitas git y, para un paso, conexión a la red. No hace falta una cuenta de GitHub.

Sobre tus datos: las dos herramientas trabajan en tu equipo. zizmor además puede consultar la API de GitHub para hacer comprobaciones extra, y lo hace cuando `GH_TOKEN`, `GITHUB_TOKEN` o `ZIZMOR_GITHUB_TOKEN` están definidas en tu entorno. La opción `--offline` que se usa aquí lo impide.

## Prepara un workflow con errores

La primera línea asegura con APT que tengas git y ShellCheck, que usa una de las comprobaciones. El archivo tiene varios problemas a propósito:

```sh
sudo apt-get install -y git shellcheck
mkdir -p ~/checks-demo/.github/workflows && cd ~/checks-demo
git init -q
cat > .github/workflows/ci.yml <<'EOF'
name: CI
on:
  push:
    branch: main
  pull_request:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v7
      - name: Show title
        run: echo "${{ github.event.pull_request.title }}"
      - name: List files
        run: |
          for f in $(ls *.md); do echo $f; done

  report:
    needs: tests
    runs-on: ubuntu-latest
    steps:
      - run: echo "done"
EOF
```

## Encuentra errores con actionlint

Ejecútalo desde cualquier lugar del proyecto y encuentra los workflows por su cuenta. `-oneline` muestra un error por línea:

```sh
actionlint -oneline
```

```text
.github/workflows/ci.yml:4:5: unexpected key "branch" for "push" section. expected one of "branches", … [syntax-check]
.github/workflows/ci.yml:13:24: "github.event.pull_request.title" is potentially untrusted. … [expression]
.github/workflows/ci.yml:15:9: shellcheck reported issue in this script: SC2035:info:1:15: Use ./*glob* or -- *glob* so names with dashes won't become options [shellcheck]
.github/workflows/ci.yml:15:9: shellcheck reported issue in this script: SC2045:error:1:10: Iterating over ls output is fragile. Use globs [shellcheck]
.github/workflows/ci.yml:15:9: shellcheck reported issue in this script: SC2086:info:1:30: Double quote to prevent globbing and word splitting [shellcheck]
.github/workflows/ci.yml:18:3: job "report" needs job "tests" which does not exist in this workflow [job-needs]
```

Cada línea da el archivo, la línea y la columna, el problema y, entre corchetes, el tipo de comprobación. Las marcadas como `shellcheck` vienen de ShellCheck, un revisor de scripts de shell que actionlint aplica a los pasos `run`.

Corrige la clave mal escrita, el nombre del trabajo y el bucle. Después ejecuta actionlint otra vez, ahora sin `-oneline`, para ver la línea señalada:

```sh
sed -i 's/branch: main/branches: [main]/; s/needs: tests/needs: test/' .github/workflows/ci.yml
sed -i 's/for f in .*/for f in *.md; do echo "$f"; done/' .github/workflows/ci.yml
actionlint
```

```text
.github/workflows/ci.yml:13:24: "github.event.pull_request.title" is potentially untrusted. … [expression]
   |
13 |         run: echo "${{ github.event.pull_request.title }}"
   |                        ^~~~~~~~~~~~~~~~~~~~~~~~~~~~~~~
```

El título de un pull request lo escribe quien lo abre. GitHub lo pega dentro del script antes de ejecutarlo, así que un título preparado con mala intención se convierte en órdenes.

## Busca problemas de seguridad con zizmor

Pasa a zizmor la carpeta del proyecto. `-q` oculta los mensajes de avance:

```sh
zizmor --offline -q .
```

```text
…
error[template-injection]: code injection via template expansion
  --> ./.github/workflows/ci.yml:13:24
   |
13 |         run: echo "${{ github.event.pull_request.title }}"
   |         ---            ^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^^ may expand into attacker-controllable code
   |         |
   |         this run block
   |
   = note: audit confidence → High
   = note: this finding has an auto-fix
   = help: audit documentation → https://docs.zizmor.sh/audits/#template-injection

error[unpinned-uses]: unpinned action reference
  --> ./.github/workflows/ci.yml:11:15
   |
11 |       - uses: actions/checkout@v7
   |               ^^^^^^^^^^^^^^^^^^^ action is not pinned to a hash (required by blanket policy)
   |
   = note: audit confidence → High
   = help: audit documentation → https://docs.zizmor.sh/audits/#unpinned-uses

9 findings (3 suppressed, 2 unsafe fixes): 0 informational, 1 low, 3 medium, 2 high
```

La salida empieza con hallazgos sobre permisos y credenciales, recortados aquí. Cada uno tiene un nombre, un lugar, un nivel de confianza y un enlace que lo explica. En la última línea, los *suppressed* son los que solo muestran modos más estrictos, como `--pedantic`.

## Deja que zizmor corrija lo que pueda

Algunos hallazgos tienen corrección automática. zizmor edita tus archivos para aplicarla, con una función que todavía marca como experimental, así que primero guarda su estado actual, aquí con `git add`. `--fix` a secas aplica solo las correcciones que se consideran seguras. Las dos disponibles aquí están marcadas como no seguras, porque podrían cambiar el comportamiento del workflow, y necesitan `--fix=all`. Luego `git diff` muestra lo que cambió:

```sh
git add .
zizmor --offline -q --fix=all .
git diff
```

```text
…
       - uses: actions/checkout@v7
+        with:
+          persist-credentials: false
       - name: Show title
-        run: echo "${{ github.event.pull_request.title }}"
+        run: echo "${GITHUB_EVENT_PULL_REQUEST_TITLE}"
+        env:
+          GITHUB_EVENT_PULL_REQUEST_TITLE: ${{ github.event.pull_request.title }}
…
```

El título llega ahora al script por una variable de entorno, así que la shell lo trata como texto. `persist-credentials: false` evita que el paso de checkout deje el token de Git al alcance de los pasos siguientes. Lee cada cambio antes de confirmarlo: un paso posterior que suba algo al repositorio necesitaría ese token.

## Termina a mano lo que falta

Quedan dos cosas. Una etiqueta como `v7` se puede mover a otro código, mientras que el hash de un commit apunta siempre al mismo. Pregunta al repositorio de la acción qué commit corresponde a una etiqueta. Aquí `v7.0.1` es la versión a la que apuntaba `v7` al probar esta guía:

```sh
git ls-remote https://github.com/actions/checkout refs/tags/v7.0.1
```

```text
3d3c42e5aac5ba805825da76410c181273ba90b1	refs/tags/v7.0.1
```

En algunos repositorios la etiqueta tiene un hash propio, distinto del que tiene el commit. Para descartarlo, agrega `'refs/tags/v7.0.1^{}'` al final de la orden: si aparece una segunda línea, usa el hash de esa.

La otra es `permissions`, que limita lo que puede hacer el token del workflow. Aquí basta con leer el código:

```sh
sed -i 's|checkout@v7$|checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1|' .github/workflows/ci.yml
sed -i 's/^jobs:/permissions:\n  contents: read\n\njobs:/' .github/workflows/ci.yml
zizmor --offline -q . && actionlint
```

```text
No findings to report. Good job! (3 suppressed)
```

actionlint no muestra nada cuando no hay nada que señalar.

## Acepta un hallazgo y anota el motivo

A veces sabes que un hallazgo no se aplica. `pull_request_target` se ejecuta con más permisos que `pull_request`, y zizmor lo señala aunque el trabajo sea inofensivo:

```sh
cat > .github/workflows/label.yml <<'EOF'
name: Label
on:
  pull_request_target:

permissions: {}

jobs:
  hello:
    runs-on: ubuntu-latest
    steps:
      - run: echo "New pull request"
EOF
zizmor --offline -q .
```

```text
error[dangerous-triggers]: use of fundamentally insecure workflow trigger
 --> ./.github/workflows/label.yml:3:3
  |
3 |   pull_request_target:
  |   ^^^^^^^^^^^^^^^^^^^ pull_request_target is almost always used insecurely
…
```

Un comentario `zizmor: ignore[...]` en la línea señalada silencia ese hallazgo y ningún otro. Agrega el motivo, para quien lo lea después:

```sh
sed -i 's/  pull_request_target:/& # zizmor: ignore[dangerous-triggers] no ejecuta código del fork/' .github/workflows/label.yml
zizmor --offline -q .
```

```text
No findings to report. Good job! (1 ignored, 5 suppressed)
```

## Problemas comunes

**actionlint responde `no project was found`.** Busca `.github/workflows` dentro de un repositorio Git, desde la carpeta actual hacia arriba. Entra en el proyecto o pasa los archivos como argumentos: `actionlint ci.yml`.

**La etiqueta de tu runner propio aparece como desconocida.** actionlint solo conoce las etiquetas de los runners de GitHub:

```sh
cat > .github/workflows/gpu.yml <<'EOF'
name: GPU
on: push
jobs:
  train:
    runs-on: gpu-large
    steps:
      - run: echo "training"
EOF
actionlint -oneline
```

```text
.github/workflows/gpu.yml:5:14: label "gpu-large" is unknown. available labels are "windows-latest", … [runner-label]
```

Declara las tuyas en `.github/actionlint.yaml`:

```sh
cat > .github/actionlint.yaml <<'EOF'
self-hosted-runner:
  labels:
    - gpu-large
EOF
actionlint && echo "sin errores"
```

```text
sin errores
```

**Un script se detiene porque zizmor devuelve 11, 12, 13 o 14.** Esos estados indican que hay hallazgos y cuál es la mayor gravedad: informativa, baja, media o alta. `--min-severity high` informa solo de los graves, y `--no-exit-codes` hace que los hallazgos devuelvan 0.

## Para seguir

- [Documentación de zizmor](https://docs.zizmor.sh/), en inglés, con cada comprobación y cómo configurarla.
- [Comprobaciones que hace actionlint](https://github.com/rhysd/actionlint/blob/v1.7.12/docs/checks.md).
- [Consejos de GitHub para workflows seguros](https://docs.github.com/en/actions/reference/security/secure-use).
