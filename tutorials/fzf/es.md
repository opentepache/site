---
title: Encuentra archivos, órdenes y ramas con fzf
description: Elige de cualquier lista escribiendo unas letras, activa sus atajos de Bash, mira los archivos antes de abrirlos y úsalo en tus órdenes.
packages: [fzf]
tested: {fzf: 0.77.0}
updated: 2026-12-28
---
fzf es un buscador difuso: le das una lista, escribes unas pocas letras y se queda con las líneas que coinciden, aunque las letras no estén juntas. Lo que eliges se imprime, así que otra orden puede usarlo. La lista puede ser de archivos, órdenes anteriores, ramas de Git o cualquier texto con un elemento por línea.

Esta guía es para quien trabaja en la terminal y quiere dejar de escribir rutas largas o de recorrer el historial línea por línea. Uno de los ejemplos usa también Git.

## Prepara una carpeta de ejemplo y los atajos

Crea un proyecto pequeño para practicar:

```sh
mkdir -p ~/fzf-demo && cd ~/fzf-demo
mkdir -p src docs logs
printf 'package main\n' > src/server.go
printf 'package main\n' > src/server_test.go
printf 'package main\n' > src/client.go
printf '# Install\n\nSteps to install the service.\n' > docs/install.md
printf '# Deploy\n\nSteps to deploy it.\n' > docs/deploy.md
echo started > logs/server.log
```

fzf también puede añadir atajos y autocompletado a tu shell, el programa que lee lo que escribes en la terminal. En Bash, agrega una línea a `~/.bashrc` y vuelve a cargar el archivo:

```sh
echo 'eval "$(fzf --bash)"' >> ~/.bashrc
source ~/.bashrc
```

En Zsh la línea es `source <(fzf --zsh)` y en Fish, `fzf --fish | source`.

## Elige un elemento de una lista

Envía cualquier lista a fzf con una tubería:

```sh norun
find . -type f | fzf
```

Se abre el buscador. Escribe `install` y la lista se reduce a `./docs/install.md`. Pulsa Enter y esa ruta queda impresa en la terminal.

| Tecla | Qué hace |
|---|---|
| Arriba, Abajo | Recorre la lista |
| Enter | Acepta la línea marcada |
| Esc | Sale sin elegir nada |

Si ejecutas `fzf` solo, sin enviarle nada, lista los archivos que hay bajo la carpeta actual.

## Afina la búsqueda

Lo que escribes sigue una sintaxis corta. Un espacio une condiciones y deben cumplirse todas.

| Escribes | Conserva las líneas que |
|---|---|
| `sgo` | tienen esas letras en ese orden |
| `'server` | contienen `server` tal cual |
| `^./src` | empiezan por `./src` |
| `.go$` | terminan en `.go` |
| `!test` | no contienen `test` |
| `md$ \| log$` | terminan en `md` o en `log` |

Puedes probar una expresión sin abrir el buscador. `--filter` imprime las líneas que coinciden, la mejor primero, y termina. Aquí `sort` solo sirve para que la lista llegue siempre en el mismo orden.

```sh
find . -type f | sort | fzf --filter 'server !test'
```

```text
./src/server.go
./logs/server.log
```

```sh
find . -type f | sort | fzf --filter '^./src .go$'
```

```text
./src/client.go
./src/server.go
./src/server_test.go
```

## Usa los atajos de la shell

Con la línea en `~/.bashrc`, esto funciona en la línea de órdenes:

| Tecla | Qué hace |
|---|---|
| Ctrl-T | Elige archivos o carpetas y pega sus rutas en lo que estás escribiendo |
| Ctrl-R | Busca en el historial y deja la orden elegida en la línea |
| Alt-C | Elige una carpeta y entra en ella |
| `**` y luego Tab | Completa una ruta con fzf, por ejemplo `cat docs/**` |

En la lista de Ctrl-T, Tab marca varios elementos antes de pulsar Enter. Elegir algo con Ctrl-R no lo ejecuta: todavía puedes corregirlo.

## Mira el contenido antes de elegir

`--preview` ejecuta una orden sobre la línea marcada y muestra el resultado junto a la lista. fzf sustituye `{}` por esa línea. Así se ven las primeras 20 líneas de cada archivo:

```sh norun
find . -type f | fzf --preview 'head -n 20 {}'
```

Para tener la misma vista cada vez que pulses Ctrl-T, define la variable `FZF_CTRL_T_OPTS`. Con las carpetas de la lista verás un error de `head`, porque solo lee archivos. Añade la línea a `~/.bashrc` si quieres conservarla.

```sh
export FZF_CTRL_T_OPTS="--preview 'head -n 20 {}'"
```

## Usa fzf dentro de tus propias órdenes

Como fzf imprime lo que eliges, `$( )` se lo puede pasar a otra orden. Para verlo con ramas de Git, crea un repositorio con dos:

```sh
git init -q -b main
git -c user.name=Ana -c user.email=ana@example.com commit -q --allow-empty -m start
git branch fix-login
git branch --format='%(refname:short)'
```

```text
fix-login
main
```

Esta orden cambia a la rama que elijas:

```sh norun
git switch "$(git branch --format='%(refname:short)' | fzf)"
```

Con `-m` puedes marcar varias líneas con Tab. Aquí `xargs` las recibe y cuenta las líneas de cada archivo; `-d '\n'` toma cada línea como un solo nombre, aunque tenga espacios.

```sh norun
find docs -type f | fzf -m | xargs -d '\n' wc -l
```

## Problemas comunes

**Ctrl-T o Alt-C no abren el buscador.** La integración no está cargada en esa terminal. Comprueba que la línea esté en `~/.bashrc` y abre una terminal nueva. Algunas terminales no envían Alt como tecla modificadora; pulsar Esc y después `c` hace lo mismo que Alt-C.

**Faltan los archivos de algunas carpetas.** Cuando fzf arma la lista por su cuenta, omite `.git` y `node_modules`. La opción `--walker-skip` cambia esa lista por la tuya: nombres de carpetas separados por comas.

**Un script sigue adelante después de pulsar Esc.** Salir sin elegir no imprime nada y devuelve el estado 130. En un script, compruébalo antes de usar el resultado:

```sh norun
file=$(fzf) || exit
```

## Para seguir

- [Documentación de fzf](https://junegunn.github.io/fzf/), con la sintaxis de búsqueda, las opciones y recetas (en inglés).
- [Código fuente y notas de cada versión](https://github.com/junegunn/fzf).
