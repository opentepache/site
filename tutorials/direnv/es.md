---
title: Variables de entorno por proyecto con direnv
description: Carga variables, un archivo .env o un entorno virtual de Python al entrar en la carpeta de un proyecto, y quítalos al salir.
packages: [direnv]
tested: {direnv: 2.38.2}
updated: 2026-12-28
---
Cada proyecto suele necesitar sus propias variables de entorno: un puerto, el servidor de una base de datos, una carpeta con scripts. Exportarlas a mano se olvida, y dejarlas todas en `~/.bashrc` mezcla un proyecto con otro. direnv carga las variables escritas en un archivo llamado `.envrc` cuando entras en una carpeta, y las quita cuando sales.

Esta guía es para quien cambia de proyecto en la terminal. La sección de Python instala además el paquete `python3-venv` con APT.

## Conecta direnv con tu shell

direnv necesita un enganche (hook): una línea que hace que la shell lo llame antes de mostrar cada indicador. La primera orden la agrega a `~/.bashrc` para las próximas sesiones y la segunda la activa en la actual:

```sh
echo 'eval "$(direnv hook bash)"' >> ~/.bashrc
eval "$(direnv hook bash)"
```

En Zsh, la línea es `eval "$(direnv hook zsh)"` en `~/.zshrc`. En Fish es `direnv hook fish | source` en `~/.config/fish/config.fish`. Ponla después de otras herramientas que cambien el indicador.

## Carga variables al entrar en una carpeta

Crea la carpeta de un proyecto y escribe dentro un archivo `.envrc`:

```sh
mkdir -p ~/direnv-demo/api && cd ~/direnv-demo/api
echo 'export APP_ENV=development' > .envrc
```

direnv todavía no lo carga. Responde con un aviso:

```text
direnv: error /home/ana/direnv-demo/api/.envrc is blocked. Run `direnv allow` to approve its content
```

Un archivo `.envrc` es código de shell que se ejecuta en tu equipo. Por eso direnv espera a que apruebes cada uno. Léelo antes, sobre todo si vino con el proyecto de otra persona. Después, apruébalo:

```sh
direnv allow
echo "APP_ENV vale $APP_ENV"
```

```text
direnv: loading ~/direnv-demo/api/.envrc
direnv: export +APP_ENV
APP_ENV vale development
```

El signo `+` marca una variable que se agregó. Ahora sal de la carpeta y vuelve:

```sh
cd ..
echo "APP_ENV vale $APP_ENV"
cd api
```

```text
direnv: unloading
APP_ENV vale
direnv: loading ~/direnv-demo/api/.envrc
direnv: export +APP_ENV
```

## Aprueba de nuevo un archivo que cambió

La aprobación vale para el contenido exacto del archivo. Si algo cambia, direnv lo bloquea otra vez hasta que lo revises. El `sleep 1` de abajo espera un segundo: direnv compara las horas de modificación en segundos enteros, y un cambio hecho en el mismo segundo que la última carga puede pasar inadvertido. Si editas a mano no te hace falta.

```sh
sleep 1
echo 'export APP_PORT=8080' >> .envrc
```

El aviso vuelve a aparecer. Mira el archivo y apruébalo:

```sh
cat .envrc
direnv allow
echo "puerto $APP_PORT"
```

```text
export APP_ENV=development
export APP_PORT=8080
direnv: loading ~/direnv-demo/api/.envrc
direnv: export +APP_ENV +APP_PORT
puerto 8080
```

La orden `direnv edit .` abre el archivo en tu editor y aprueba los cambios cuando lo guardas y lo cierras.

## Aprovecha un archivo .env y agrega tus scripts

Muchos proyectos ya guardan sus ajustes en un archivo `.env`, con un `NOMBRE=valor` por línea. La instrucción `dotenv` dentro de `.envrc` lo carga:

```sh
mkdir -p ~/direnv-demo/web && cd ~/direnv-demo/web
printf 'DB_HOST=db.example.com\nDB_NAME=shop\n' > .env
echo 'dotenv' > .envrc
direnv allow
echo "$DB_NAME en $DB_HOST"
```

```text
…
shop en db.example.com
```

direnv pide aprobar `.envrc`, no `.env`: si cambia el archivo `.env`, los valores nuevos se cargan sin preguntar. Si contiene contraseñas, no lo incluyas en el control de versiones.

`PATH_add` pone una carpeta del proyecto al principio de `PATH`, la lista de lugares donde la shell busca programas. Así puedes ejecutar tus scripts por su nombre, solo mientras estás dentro del proyecto:

```sh
mkdir -p ~/direnv-demo/tools/bin && cd ~/direnv-demo/tools
printf '#!/bin/sh\necho "hola desde este proyecto"\n' > bin/hello
chmod +x bin/hello
echo 'PATH_add bin' > .envrc
direnv allow
hello
```

```text
…
hola desde este proyecto
```

## Usa un entorno virtual de Python

Un entorno virtual separa las bibliotecas de Python de un proyecto del resto del sistema. `layout python3` lo crea la primera vez y lo activa cada vez que entras en la carpeta. Debian y Ubuntu distribuyen aparte el módulo que necesita, así que instálalo antes:

```sh
sudo apt-get install -y python3-venv
mkdir -p ~/direnv-demo/py && cd ~/direnv-demo/py
echo 'layout python3' > .envrc
direnv allow
echo "${VIRTUAL_ENV#$PWD/}"
```

```text
…
.direnv/python-3.13
```

La última orden muestra dónde está el entorno: en una carpeta `.direnv` dentro del proyecto. No la incluyas en el control de versiones. El número de su nombre depende de la versión de Python de tu sistema.

## Hereda de una carpeta superior

direnv carga solo el `.envrc` más cercano. Para conservar las variables de una carpeta superior y cambiar algunas, empieza el archivo con `source_up`:

```sh
mkdir -p ~/direnv-demo/api/tests && cd ~/direnv-demo/api/tests
printf 'source_up\nexport APP_ENV=test\n' > .envrc
direnv allow
echo "$APP_ENV en el puerto $APP_PORT"
```

```text
…
test en el puerto 8080
```

Cuando el archivo superior se carga así, direnv no comprueba si está aprobado. Léelo también antes de ejecutar `direnv allow`.

Para retirar la aprobación de la carpeta actual, usa `direnv deny`. Sus variables desaparecen:

```sh
direnv deny
echo "APP_ENV vale $APP_ENV"
```

```text
APP_ENV vale
```

## Problemas comunes

**No pasa nada al entrar en la carpeta.** Falta el enganche en esta sesión. En Bash, así puedes ver si está:

```sh
echo "$PROMPT_COMMAND"
```

```text
_direnv_hook
```

La respuesta puede incluir otras entradas. Si `_direnv_hook` no está entre ellas, repite la primera sección.

**Una variable no aparece.** En `.envrc`, escribe `export NOMBRE=valor`. Sin `export`, la variable se queda dentro de direnv.

**Un alias o una función de shell no llega a tu terminal.** direnv solo traslada variables de entorno. Pon la orden en un script y agrega su carpeta con `PATH_add`.

## Para seguir

- [Documentación de direnv](https://direnv.net/), en inglés, con el enganche de cada shell.
- [Referencia de la biblioteca estándar](https://direnv.net/man/direnv-stdlib.1.html), en inglés, con las demás instrucciones que puedes usar en `.envrc`. El mismo texto está en `man direnv-stdlib`.
