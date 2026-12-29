---
title: Cambia de versión de Node.js por proyecto con fnm
description: Instala Node.js con fnm, ten varias versiones, cambia de forma automática en cada carpeta y ejecuta una orden con la versión que elijas.
packages: [fnm]
tested: {fnm: 1.39.0}
updated: 2026-12-28
---
Distintos proyectos suelen pedir distintas versiones de Node.js, el programa que ejecuta JavaScript fuera del navegador. fnm instala las que necesites en tu carpeta personal y cambia a cuál apunta `node`, sin `sudo` y sin tocar el sistema.

Esta guía es para quien desarrolla con JavaScript o TypeScript. fnm descarga Node.js de nodejs.org, así que necesitas conexión a la red.

## Prepara tu shell

fnm funciona cambiando tu `PATH`, así que la shell tiene que cargarlo. Estas líneas instalan `libatomic1`, una biblioteca del sistema que las versiones actuales de Node.js necesitan y que un Debian mínimo puede no traer, añaden una línea a `~/.bashrc` para las terminales nuevas y la cargan en la actual:

```sh
sudo apt-get install -y libatomic1
echo 'eval "$(fnm env --use-on-cd --shell bash)"' >> ~/.bashrc
eval "$(fnm env --use-on-cd --shell bash)"
```

Con `--use-on-cd`, fnm busca un archivo de versión cada vez que usas `cd`. En Zsh, pon la misma línea con `--shell zsh` en `~/.zshrc`. En Fish, pon `fnm env --use-on-cd --shell fish | source` en `~/.config/fish/conf.d/fnm.fish`.

## Instala la versión LTS actual

LTS quiere decir soporte a largo plazo: son las versiones que reciben correcciones durante más tiempo, la opción habitual para trabajar. `fnm list-remote --lts` las lista y `fnm install --lts` instala la más nueva. `npm`, el gestor de paquetes de Node.js, viene incluido:

```sh
fnm list-remote --lts | tail -n 3
fnm install --lts
node --version
npm --version
```

```text
v26.14.0 (Lithium)
v26.15.0 (Lithium)
v26.15.1 (Lithium)
Installing Node v26.15.1 (x64)

v26.15.1
11.21.3
```

La primera versión que instalas queda como predeterminada, la que usan las terminales nuevas. Los números que veas pueden ser más altos.

## Ten varias versiones

Un número como `22` instala la última publicación de esa línea. `fnm list` muestra las que tienes y `fnm use` cambia solo en la terminal actual:

```sh
fnm install 22
fnm list
fnm use 22
node --version
```

```text
Installing Node v22.24.0 (x64)

* v22.24.0
* v26.15.1 lts-latest, default
* system
Using Node v22.24.0
v22.24.0
```

`system` representa un Node.js instalado por otro medio, si lo hay. Para cambiar el que reciben las terminales nuevas, ejecuta `fnm default 22`.

## Elige la versión por carpeta

Guarda el número en un archivo llamado `.node-version` (o `.nvmrc`) en la raíz del proyecto y fnm cambia al entrar en ella:

```sh
mkdir -p ~/fnm-demo/app
echo 22 > ~/fnm-demo/app/.node-version
fnm use default
cd ~/fnm-demo/app
node --version
cd ~/fnm-demo
node --version
fnm use default
```

```text
Using Node for alias default
Using Node v22.24.0
v22.24.0
v22.24.0
Using Node for alias default
```

Fíjate en el segundo `v22.24.0`: al salir de la carpeta no se vuelve a la versión anterior. Se mantiene hasta que otro archivo de versión o `fnm use` la cambien.

Si no hay archivo de versión, fnm lee el campo `engines.node` de `package.json`. Guarda el archivo de versión en el repositorio para que todo el proyecto use la misma línea.

## Ejecuta una orden con otra versión

`fnm exec` ejecuta una orden con la versión que indiques y deja la terminal como estaba. También es la forma de llamar a Node.js desde un script o una tarea programada, donde `~/.bashrc` no se carga:

```sh
fnm exec --using=22 node -e 'console.log(process.version)'
fnm current
```

```text
v22.24.0
v26.15.1
```

## Pon nombres y quita versiones

Un alias es un nombre tuyo para una versión, que puedes usar donde iría el número. Cada versión ocupa un par de cientos de megabytes, así que quita las que ya no uses. `uninstall` borra esa versión junto con los paquetes globales que instalaste en ella:

```sh
fnm alias 22 legacy
fnm list
fnm unalias legacy
fnm uninstall 22
fnm list
```

```text
* v22.24.0 legacy
* v26.15.1 lts-latest, default
* system
Node version v22.24.0 was removed successfully
* v26.15.1 lts-latest, default
* system
```

## Problemas comunes

**node se queja de libatomic.so.1.** El mensaje es `error while loading shared libraries: libatomic.so.1`. Instala la biblioteca con `sudo apt-get install libatomic1`.

**No se encuentra node en una terminal nueva.** Ejecuta `fnm current`. Si responde que `fnm env` no se aplicó (`was not applied`), falta la línea con `eval` en el archivo que lee tu shell. Si no, muestra la versión activa.

**La versión no cambia en una subcarpeta.** Por omisión, fnm solo busca el archivo de versión en la carpeta a la que entras, así que ir directamente a `app/src` pasa por alto el de `app`. Agrega `--version-file-strategy=recursive` a la línea de `fnm env` para que busque también en las carpetas superiores. Con esa opción, fnm vuelve además a la versión predeterminada cuando sales del proyecto.

**Una carpeta pide una versión que no tienes.** Al entrar en ella desde una terminal, fnm pregunta si quieres instalarla; responde `y`. También puedes instalarla desde dentro de la carpeta: sin número, `fnm install` y `fnm use` leen el archivo de versión.

```sh
mkdir -p ~/fnm-demo/old && cd ~/fnm-demo/old
echo 20 > .nvmrc
fnm install
fnm use
node --version
```

Vuelve con `fnm use default`.

## Para seguir

- [README de fnm](https://github.com/Schniz/fnm), con la configuración de cada shell y las opciones.
- `fnm help` seguido de una orden muestra sus opciones, por ejemplo `fnm help env`.
