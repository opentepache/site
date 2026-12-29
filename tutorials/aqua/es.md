---
title: Fija las versiones de cada proyecto con aqua
description: Declara qué herramientas de terminal necesita un proyecto, instala esas versiones exactas, verifica las descargas y actualízalas.
packages: [aqua]
tested: {aqua: 2.66.7}
updated: 2026-12-28
---
Es habitual que dos proyectos necesiten versiones distintas de una misma herramienta de terminal, y que en un equipo todos quieran usar la misma. Con aqua anotas las herramientas y sus versiones en un archivo, `aqua.yaml`, que vive en el proyecto. aqua las descarga y elige la que corresponde según la carpeta en la que estés.

Esta guía es para quien trabaja en varios proyectos o comparte uno. Necesitas conexión a internet: aqua descarga de GitHub su catálogo de herramientas y los programas que cada proyecto publica allí. Esos programas quedan en tu carpeta personal, fuera de APT, así que `apt upgrade` no los actualiza.

## Prepara la shell

aqua pone un enlace por cada herramienta en una sola carpeta, que `aqua root-dir` ayuda a localizar. Añádela al principio de tu `PATH`, la lista de carpetas donde la shell busca programas:

```sh
echo 'export PATH="$(aqua root-dir)/bin:$PATH"' >> ~/.bashrc
export PATH="$(aqua root-dir)/bin:$PATH"
```

En Zsh la línea es la misma y va en `~/.zshrc`. En Fish usa `fish_add_path (aqua root-dir)/bin`.

## Declara e instala las herramientas

`init` crea `aqua.yaml`. `generate -i` le añade herramientas, escritas como `propietario/repositorio@versión`, con el nombre que tienen en GitHub. Aquí agregas `fzf`, un buscador interactivo, y `jq`, que lee JSON:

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

La sección `registries` apunta al catálogo estándar, en la versión vigente cuando ejecutaste `init`, así que la tuya puede ser otra. Ahora instala y comprueba:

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

Mientras descarga, aqua muestra además mensajes de avance. Si prefieres elegir en una lista con buscador en lugar de escribir nombres, ejecuta `aqua generate -i` sin argumentos.

## Usa otra versión en otra carpeta

Crea un segundo proyecto que necesita un `jq` anterior. Esta vez no ejecutas `install`: aqua descarga la versión que falta la primera vez que usas la orden.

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

La misma orden da una versión distinta en cada carpeta. aqua lee el `aqua.yaml` más cercano, buscando desde la carpeta actual hacia arriba.

## Verifica las descargas

Una suma de verificación es la huella de un archivo. Si las activas, aqua anota la de cada descarga y rechaza un archivo que no coincida. Esto agrega la sección a `aqua.yaml`, limitada a Linux, y rellena el registro:

```sh
sed -i '/^registries:/i checksum:\n  enabled: true\n  require_checksum: true\n  supported_envs:\n  - linux' aqua.yaml
aqua update-checksum
ls
grep -c '"checksum"' aqua-checksums.json
```

`ls` muestra el nuevo `aqua-checksums.json` junto a `aqua.yaml`, y la última línea dice cuántas huellas contiene. `require_checksum` impide además instalar cualquier cosa que no tenga huella. Guarda los dos archivos en Git para que tu equipo verifique lo mismo.

## Actualiza una versión

`update` reescribe `aqua.yaml`. Indica la herramienta y la versión, y después anota las huellas nuevas:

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

Sin versión, `aqua update jq` toma la última publicada. Revisa el cambio en `aqua.yaml` antes de guardarlo.

## Ten una herramienta disponible en todas partes

Para las herramientas que quieres en cualquier carpeta, mantén una configuración propia e indícala en la variable `AQUA_GLOBAL_CONFIG`:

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

El archivo de un proyecto sigue teniendo prioridad sobre el global.

## Problemas comunes

**Dice `command is not found`.** El enlace existe, pero ningún `aqua.yaml` de esta carpeta o de las superiores declara la herramienta, el global tampoco y no hay otra copia en tu `PATH`:

```sh
cd /tmp
fzf --version
```

```text
… ERR aqua failed program=aqua version=2.66.7 env=linux/amd64 exe_name=fzf … error="command is not found"
```

Entra en la carpeta del proyecto o añade la herramienta al archivo global.

**Dice `checksum is required`.** Agregaste o cambiaste una versión en un proyecto que exige sumas. Ejecuta `aqua update-checksum` y vuelve a intentarlo.

**Un aviso dice `API rate limit exceeded`.** GitHub admite pocas peticiones anónimas por hora. Crea un token con permiso de lectura sobre repositorios públicos y pásalo en la variable `AQUA_GITHUB_TOKEN`, sin escribirlo en ningún archivo del proyecto. `init` crea igualmente `aqua.yaml`, con un catálogo más antiguo.

**Responde un programa que no esperabas.** Ejecuta `aqua which jq` para ver qué archivo usaría aqua. Con `type jq` compruebas que la shell encuentra primero el enlace de aqua.

## Para seguir

- [Documentación de aqua](https://aquaproj.github.io/), en inglés, con la configuración, las sumas y la integración continua.
- [Catálogo estándar](https://github.com/aquaproj/aqua-registry), con las herramientas que puedes declarar.
- [Código fuente y notas de cada versión](https://github.com/aquaproj/aqua).
