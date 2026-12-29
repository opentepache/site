---
title: Ejecuta tus workflows de GitHub Actions con act
description: Prueba un workflow en tu equipo antes de subirlo. Ejecuta trabajos, elige el evento, pasa secretos y lee los resultados en la terminal.
packages: [act]
tested: {act: 0.2.99}
updated: 2026-12-28
---
Cambiar un workflow de GitHub Actions suele acabar en una serie de commits hechos solo para ver si funciona. act lee los workflows de tu proyecto y ejecuta sus trabajos en tu equipo, dentro de contenedores. Ves cada paso y su salida en la terminal, sin subir nada.

Esta guía es para quien ya tiene workflows o está escribiendo el primero. Necesitas Docker, que APT instala junto con act como paquete recomendado, salvo que lo hayas desactivado o ya tengas Podman. act descarga la imagen del contenedor la primera vez, así que también hace falta conexión a la red. No se necesita cuenta de GitHub. La orden se llama `act-cli`; la documentación del proyecto la llama `act`.

## Prepara un proyecto de ejemplo

Tu usuario tiene que poder hablar con Docker. Si `docker ps` responde con un error de permisos, agrégate al grupo `docker` y vuelve a iniciar sesión. Quien pertenece a ese grupo puede hacer lo mismo que root, así que hazlo solo en tu propio equipo.

```sh norun
sudo usermod -aG docker "$USER"
```

Ahora crea un proyecto pequeño con un workflow de dos trabajos. La primera línea instala git con APT, por si no lo tienes:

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
        description: A quién saludar
        default: mundo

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
        run: echo "Hola, ${{ inputs.name || 'mundo' }}, desde $GITHUB_EVENT_NAME"
EOF
echo 'echo "2 pruebas correctas"' > test.sh
echo '-P ubuntu-latest=node:24-bookworm-slim' > .actrc
git add .
git -c user.name=Ana -c user.email=ana@example.com commit -qm "Add CI"
```

El último archivo, `.actrc`, guarda opciones que act lee en cada ejecución. Aquí `-P` indica qué imagen hace las veces del runner `ubuntu-latest`, es decir, de la máquina que GitHub usaría. La elegida es la imagen oficial pequeña de Node, que basta para el ejemplo y se descarga pronto. En un proyecto sin este archivo, act pregunta la primera vez qué imagen usar; la mayor de sus tres opciones descarga unos 17 GB.

## Mira qué trabajos hay

La opción `-l` enumera los trabajos sin ejecutarlos:

```sh
act-cli -l
```

```text
…
Stage  Job ID  Job name  Workflow name  Workflow file  Events                
0      test    test      CI             ci.yml         push,workflow_dispatch
1      greet   greet     CI             ci.yml         push,workflow_dispatch
```

La columna `Stage` muestra el orden: `greet` espera a `test` por el `needs`. Para ir un paso más allá sin crear contenedores, `act-cli -n` hace un ensayo que recorre los pasos sin ejecutarlos:

```sh
act-cli -n | grep 'Job '
```

```text
…
*DRYRUN* [CI/test] 🏁  Job succeeded
*DRYRUN* [CI/greet] 🏁  Job succeeded
```

## Ejecuta el workflow

Sin argumentos, act simula un evento `push` y ejecuta todos los trabajos que responden a él:

```sh
act-cli
```

```text
…
[CI/test] ⭐ Run Main Run tests
…
[CI/test]   | 2 pruebas correctas
[CI/test]   ✅  Success - Main Run tests [110.44796ms]
…
[CI/greet]   | Hola, mundo, desde push
…
[CI/greet] 🏁  Job succeeded
```

Las líneas que empiezan con `|` son la salida de tus pasos; el resto es act contando lo que hace. El paso `actions/checkout` no descarga nada de GitHub: act copia la carpeta en la que estás, con los cambios que todavía no hayas confirmado y sin lo que figura en `.gitignore`. Las demás acciones se descargan de GitHub.

Si un paso falla, la orden termina con estado 1, así que puedes usarla en un script o en un hook de Git.

## Elige el trabajo y el evento

`-j` ejecuta un trabajo, junto con los que necesita. Para simular otro evento, escribe su nombre después de la orden. `--input` rellena los datos de una ejecución manual (`workflow_dispatch`):

```sh
act-cli workflow_dispatch --input name=Ana -j greet | grep -E '\||Job '
```

```text
…
[CI/test]   | 2 pruebas correctas
[CI/test] 🏁  Job succeeded
[CI/greet]   | Hola, Ana, desde workflow_dispatch
[CI/greet] 🏁  Job succeeded
```

El `grep` deja solo la salida de los pasos y el resultado de cada trabajo.

## Pasa secretos

act no conoce los secretos guardados en tu repositorio de GitHub. Se los das tú, de preferencia con valores de prueba. Este workflow muestra uno para que veas qué ocurre:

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

act lee por su cuenta el archivo `.secrets` y oculta los valores en la salida. La línea de `.gitignore` deja ese archivo fuera de tus commits. `-W` elige un solo archivo de workflow.

Para no escribir un secreto en disco, `-s DEPLOY_TOKEN` lo toma de la variable de entorno con ese nombre. No escribas el valor en la línea de órdenes, porque quedaría en el historial de la shell.

## Problemas comunes

**Falta un programa: `command not found`.** La imagen que usas no es el runner de GitHub y trae muchos menos programas. Este trabajo llama a `jq`:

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

Instala el programa en un paso del workflow, o apunta `-P` a una imagen más completa como `catthehacker/ubuntu:act-latest`, que ocupa cerca de 1,7 GB en disco.

**Un secreto llega vacío.** act no se detiene cuando falta un secreto: el valor queda en blanco y el trabajo puede terminar bien. Revisa el nombre en `.secrets` o en `-s`.

**Cada ejecución vuelve a consultar la imagen en internet.** Es el comportamiento normal. `--pull=false` usa la copia que ya tienes, lo que ayuda con una conexión lenta.

**Tus notas dicen `act` y la shell no lo encuentra.** Aquí la orden es `act-cli`. Si no tienes otro programa llamado `act`, puedes agregar `alias act=act-cli` a `~/.bashrc` (la misma línea sirve en `~/.zshrc`; en Fish, ejecuta `alias --save act act-cli`).

## Para seguir

- [Documentación de act](https://nektosact.com), en inglés, con archivos de evento, matrices e imágenes de runner.
- [Código fuente y notas de cada versión](https://github.com/nektos/act).
