---
title: Revisa tus pull requests de GitHub desde la terminal
description: Configura gh-dash para ver tus pull requests e issues a pantalla completa, revisarlos, traerlos a tu equipo y definir tus propias listas.
packages: [gh-dash]
tested: {gh-dash: 4.28.1}
updated: 2026-12-28
---
gh-dash muestra tus pull requests e issues de GitHub en una vista a pantalla completa dentro de la terminal. Cada pestaña es una búsqueda guardada: lo que abriste, lo que espera tu revisión y lo que quieras definir. Desde la misma pantalla puedes leer la descripción, mirar los cambios, comentar y aprobar.

Necesitas una cuenta de GitHub y `gh`, el programa de línea de órdenes de GitHub, que gh-dash usa para iniciar sesión y ejecutar las acciones. gh-dash se comunica con GitHub usando tu cuenta, y lo que apruebes, fusiones o cierres allí es real.

El paquete de OpenTepache instala la orden `gh-dash`. La documentación que escribe `gh dash` se refiere a instalarlo como extensión de `gh`, algo que aquí no hace falta.

## Inicia sesión

`gh` suele llegar junto con gh-dash, porque el paquete lo recomienda. La primera línea lo instala desde tu distribución si falta, y la segunda indica si ya iniciaste sesión:

```sh
sudo apt-get install -y gh
gh auth status
```

```text
You are not logged into any GitHub hosts. To log in, run: gh auth login
```

El resultado anterior es el que aparece antes de iniciar sesión. Hazlo una sola vez y responde las preguntas, que incluyen abrir una página en el navegador:

```sh norun
gh auth login
```

## Abre el tablero

```sh norun
gh-dash
```

La primera ejecución crea `~/.config/gh-dash/config.yml` con tres pestañas de pull requests y tres de issues. Estas son las teclas básicas:

| Tecla | Qué hace |
|---|---|
| Flechas arriba y abajo, o `k` y `j` | Recorrer la lista |
| Flechas izquierda y derecha, o `h` y `l` | Cambiar de pestaña |
| `s` | Pasar de pull requests a issues, notificaciones y de vuelta |
| `p` | Mostrar u ocultar el panel lateral con el detalle |
| `r` | Volver a cargar la pestaña actual |
| `?` | Ver la ayuda de teclas |
| `q` | Salir |

Si abres gh-dash dentro de un clon de un repositorio de GitHub, limita las listas a ese repositorio. Con `t` quitas o pones ese límite en la pestaña actual. También puedes pulsar `/`, editar la búsqueda con la sintaxis de GitHub y pulsar Enter. Ese cambio no se guarda.

## Revisa un pull request

Con un pull request seleccionado:

| Tecla | Qué hace |
|---|---|
| `d` | Ver los cambios en un paginador; `q` vuelve a la lista |
| `c` | Escribir un comentario; Ctrl+D lo envía |
| `v` | Aprobar, con un comentario opcional que empieza como `LGTM` |
| `o` | Abrirlo en el navegador |
| `y` | Copiar su número |
| `m` | Fusionar; escribe `y` y pulsa Enter para confirmar |
| `x` | Cerrar; escribe `y` y pulsa Enter para confirmar |

Lee los cambios con `d` antes de aprobar. En un cuadro de comentario, Esc cancela sin enviar nada.

## Define tus propias pestañas

Cada sección tiene un título y un filtro escrito con la sintaxis de búsqueda de GitHub. `@me` representa tu usuario, un guion delante excluye y `is:pr` se omite porque gh-dash lo agrega. Este ejemplo va en su propia carpeta, así que no toca tu configuración:

```sh
mkdir -p ~/gh-dash-demo && cd ~/gh-dash-demo
cat > config.yml <<'EOF'
prSections:
  - title: Mis PR abiertos
    filters: is:open author:@me
  - title: Esperan mi revisión
    filters: is:open review-requested:@me
  - title: Sin revisar
    filters: is:open involves:@me -author:@me review:none
defaults:
  prsLimit: 30
EOF
```

```sh norun
gh-dash --config ~/gh-dash-demo/config.yml
```

`prsLimit` es la cantidad de pull requests que carga cada pestaña. Cuando las secciones te sirvan, cópialas en `~/.config/gh-dash/config.yml` en lugar del bloque `prSections` que ya está.

## Trae un pull request a tu equipo

Con `C` (mayúscula), o con Espacio, tu copia local cambia a la rama del pull request seleccionado. Para eso, gh-dash necesita saber dónde guardas cada repositorio. Agrega las rutas a tu configuración, con tus propios nombres:

```yaml
repoPaths:
  example-org/web: ~/code/web
  example-org/*: ~/code/example-org/*
```

Un nombre exacto gana a un patrón con `*`. La carpeta tiene que ser ya un clon del repositorio. Guarda el trabajo pendiente antes de cambiar de rama.

## Problemas comunes

**La lista se queda en Loading.** Lo habitual es que no hayas iniciado sesión. Sal con `q`, ejecuta `gh auth status` y, si hace falta, `gh auth login`.

**Falla al traer la rama.** Si el mensaje dice que no se indicó la ruta local («local path to repo not specified»), falta el repositorio en `repoPaths`. Si no, comprueba que la carpeta existe y contiene ese clon.

**Aparecen cuadros o signos raros en lugar de iconos.** La interfaz usa símbolos de Nerd Fonts. Configura en tu terminal una fuente que los incluya.

**La versión dice `dev`.** Así la imprime esta compilación. La línea `module version` de la misma salida muestra la versión publicada:

```sh
gh-dash --version
```

```text
…
gh-dash version dev
goos: linux
goarch: amd64
module version: v4.28.1, checksum: …
```

## Para seguir

- [Documentación de gh-dash](https://www.gh-dash.dev/configuration/), en inglés, con todos los ajustes, incluidas las teclas propias.
- [Sintaxis de búsqueda de GitHub](https://docs.github.com/en/search-github/searching-on-github/searching-issues-and-pull-requests) para escribir filtros.
