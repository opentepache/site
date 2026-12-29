---
title: Administra varias versiones de Neovim con bob
description: Instala, cambia y prueba versiones de Neovim con bob, fija la que usa un proyecto y vuelve a la anterior cuando algo falle.
packages: [bob]
tested: {bob: 4.3.0}
updated: 2026-12-28
---
bob es un gestor de versiones de Neovim. Descarga las versiones que le pides desde las publicaciones oficiales del proyecto en GitHub, las guarda en tu carpeta personal y deja que elijas cuál responde a la orden `nvim`. No necesita `sudo` para eso.

Esta guía es para quien quiere probar una versión nueva sin perder la que ya le funciona, o mantener la misma versión en varios equipos. Necesitas conexión a internet. No hace falta tener instalado el paquete de Neovim, y si lo tienes, sigue donde estaba.

## Prepara la shell

bob pone un `nvim` propio en `~/.local/share/bob/nvim-bin`. Esa carpeta tiene que ir en la variable `PATH` antes que las del sistema. Aquí se agrega a mano en `~/.bashrc`, y se le dice a bob que no intente hacerlo él. Si tu `config.toml` ya tiene la clave `add_neovim_binary_to_path`, edítala en vez de añadirla:

```sh
mkdir -p ~/.config/bob
echo 'add_neovim_binary_to_path = false' >> ~/.config/bob/config.toml
echo 'export PATH="$HOME/.local/share/bob/nvim-bin:$PATH"' >> ~/.bashrc
export PATH="$HOME/.local/share/bob/nvim-bin:$PATH"
```

En Zsh la línea es la misma y va en `~/.zshrc`. En Fish se usa `fish_add_path ~/.local/share/bob/nvim-bin`.

## Instala y usa la versión estable

`bob use` cambia a la versión que indiques y la descarga si falta. `stable` significa la última publicada como estable:

```sh
bob use stable
nvim --version | head -n 1
```

```text
NVIM v0.13.0
```

bob escribe además varias líneas con la hora y el avance de la descarga. El número que veas depende del día en que lo ejecutes.

## Cambia a una versión concreta

`bob list-remote` enumera lo que se puede descargar. Como la lista es larga, este filtro deja solo las series 0.12 y 0.13:

```sh
bob list-remote | grep -E 'v0\.1[23]\.'
bob use 0.12.7
nvim --version | head -n 1
bob list
```

```text
v0.13.0 (stable)
v0.12.7
v0.12.6
…
NVIM v0.12.7
…
│  v0.13.0  │  Installed  │
│  v0.12.7  │  Used       │
…
```

`Used` marca la que responde a `nvim`. Las demás quedan guardadas y volver a ellas no descarga nada.

## Ejecuta otra versión sin cambiar la tuya

`bob run` arranca una versión instalada una sola vez. Lo que escribas después del número se le pasa a Neovim:

```sh
bob run 0.13.0 --version | head -n 1
nvim --version | head -n 1
```

```text
NVIM v0.13.0
NVIM v0.12.7
```

Todas las versiones leen la misma configuración de `~/.config/nvim`. Una opción nueva puede dar errores en una versión anterior.

## Fija la versión con un archivo

bob puede leer el número de un archivo, que puedes guardar junto a tu configuración y llevar a otro equipo. Se indica con la clave `version_sync_file_location`, que necesita una ruta completa:

```sh
mkdir -p ~/bob-demo
echo "version_sync_file_location = \"$HOME/bob-demo/nvim-version\"" >> ~/.config/bob/config.toml
echo '0.13.0' > ~/bob-demo/nvim-version
bob sync
nvim --version | head -n 1
```

```text
NVIM v0.13.0
```

`bob sync` instala la versión del archivo y la pone en uso. A partir de ahora, cada `bob use` también escribe en él. Para el uso real elige una carpeta que vayas a conservar: si desaparece, `bob use` termina con un error.

```sh
bob use 0.12.7
cat ~/bob-demo/nvim-version
echo
```

```text
v0.12.7
```

## Prueba la versión de desarrollo

`nightly` es la compilación más reciente del código en desarrollo. Puede fallar, así que conviene probarla con `bob run` antes de adoptarla:

```sh
bob install nightly
bob run nightly --version | head -n 1
```

```text
NVIM v0.14.0-dev-…
```

Para liberar espacio, `bob uninstall` borra una versión que ya no uses. Cambia antes a la que quieras conservar:

```sh
bob use 0.13.0
bob uninstall 0.12.7
bob list
```

```text
…
│  nightly  │  Installed  │
│  v0.13.0  │  Used       │
…
```

Para quitarlo todo, `bob erase` borra todas las versiones descargadas y el `nvim` de bob, sin pedir confirmación. Después quita la línea de `PATH` de `~/.bashrc`.

## Problemas comunes

**`nvim` abre una versión distinta de la elegida.** `command -v nvim` debe mostrar una ruta dentro de `.local/share/bob`. Si muestra `/usr/bin/nvim`, la carpeta de bob no está en `PATH` o queda detrás de `/usr/bin`. Abre una terminal nueva o revisa `~/.bashrc`.

**`Failed to exec neovim` después de borrar una versión.** Desinstalaste la que estaba en uso y bob sigue apuntando a ella. Elige otra de las que muestra `bob list`, con `bob use` y su número.

**bob rechaza el número de versión.** Escribe los tres números, `0.12.7` y no `0.12`, y elige uno que aparezca en `bob list-remote`.

**`GitHub API rate limit reached`.** GitHub limita cuántas consultas por hora responde sin una cuenta, y quienes comparten la misma conexión a internet comparten ese límite. Espera una hora. Mientras tanto, `bob run` sigue arrancando las versiones que tengas instaladas.

## Para seguir

- [Documentación de bob](https://github.com/MordechaiHadad/bob), en inglés, con todas las claves de configuración.
- [Publicaciones de Neovim](https://github.com/neovim/neovim/releases), para leer qué cambia en cada versión.
