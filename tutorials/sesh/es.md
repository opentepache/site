---
title: Organiza tus sesiones de tmux por proyecto con sesh
description: Abre una sesión de tmux por proyecto, describe sus ventanas en un archivo y salta entre sesiones con un selector dentro de tmux.
packages: [sesh]
tested: {sesh: 2.39.0}
updated: 2026-12-28
---
tmux mantiene vivas las sesiones de terminal aunque cierres la ventana, y cada sesión puede guardar el trabajo de un proyecto. sesh crea esas sesiones a partir de una carpeta o de una descripción corta y cambia entre ellas por su nombre, sin que tengas que recordar las órdenes de tmux.

Esta guía es para quien trabaja en varios proyectos desde la terminal. tmux se instala junto con sesh y no hace falta ninguna cuenta. De forma predeterminada, sesh pregunta a GitHub una vez al día si hay una versión más reciente. La preparación de abajo lo desactiva, porque de las actualizaciones ya se ocupa APT.

## Prepara dos proyectos de ejemplo

```sh
mkdir -p ~/sesh-demo/website ~/sesh-demo/api
git -C ~/sesh-demo/website init -q -b main
echo 'export SESH_NO_UPDATE_NOTIFIER=1' >> ~/.bashrc
export SESH_NO_UPDATE_NOTIFIER=1
```

La última línea aplica el ajuste a la terminal actual; la que se añade a `~/.bashrc` sirve para las nuevas.

## Abre una sesión para una carpeta

```sh norun
sesh connect ~/sesh-demo/website
```

Esto crea una sesión con el nombre de la carpeta, `website`, y te deja dentro. Para salir sin cerrar nada, pulsa Ctrl-B, suéltalo y después `d`. A eso se le llama desconectarse de la sesión: los programas siguen en marcha y la misma orden te devuelve a ella.

Con `--background`, sesh crea la sesión sin entrar en ella, algo útil en scripts. Repetirlo con una sesión que ya existe no crea otra:

```sh
sesh connect --background ~/sesh-demo/website
sesh list --running
```

```text
website
website
```

La primera línea es el nombre que sesh imprime al conectar; la segunda, la lista de sesiones en marcha.

## Describe un proyecto una sola vez

Un archivo, `~/.config/sesh/sesh.toml`, puede dar a un proyecto un nombre, una orden que se ejecuta al iniciar su sesión y ventanas adicionales. Una ventana es como una pestaña dentro de la sesión.

```sh
mkdir -p ~/.config/sesh
cat >> ~/.config/sesh/sesh.toml <<'EOF'
[[session]]
name = "api"
path = "~/sesh-demo/api"
startup_command = "echo api ready"
windows = ["logs"]

[[window]]
name = "logs"
startup_script = "echo logs will appear here"
EOF
sesh list --config
```

```text
api
```

`[[session]]` define un proyecto y `[[window]]`, una ventana que los proyectos pueden enumerar en `windows`. Ahora crea la sesión por su nombre y pregunta a tmux cuál es su última ventana:

```sh
sesh connect --background api
tmux list-windows -t api -F '#{window_name}' | tail -n 1
```

```text
api
logs
```

La sesión tiene dos ventanas. La primera ejecuta `startup_command` y la última es `logs`, donde se ejecuta `startup_script`. Los dos ajustes se aplican solo al crear la sesión.

## Mira qué puedes abrir

`sesh list` reúne las sesiones en marcha, las del archivo y las carpetas que abriste antes. Un proyecto puede estar en marcha y además configurado, así que `--hide-duplicates` muestra cada nombre una vez:

```sh
sesh list --hide-duplicates
```

```text
api
website
```

sesh ordena las carpetas según la frecuencia con la que te conectas a ellas y lo reciente que fue, así que el orden de tu lista cambiará con el uso. Si usas zoxide, sesh lee la primera vez las carpetas que conoce; esta orden las trae de nuevo más adelante:

```sh norun
sesh frecency import zoxide
```

## Cambia de sesión desde tmux

Añade dos atajos a tmux, más una opción para que al cerrar una sesión pases a otra en vez de salir de tmux:

```sh
cat >> ~/.tmux.conf <<'EOF'
bind-key K display-popup -h 80% -w 60% -E "sesh picker --hide-duplicates"
bind-key L run-shell "sesh last"
set-option -g detach-on-destroy off
EOF
tmux source-file ~/.tmux.conf
```

Si `tmux source-file` avisa de que no hay servidor, el archivo se leerá la próxima vez que arranque tmux. Entra después en una sesión:

```sh norun
sesh connect api
```

Pulsa Ctrl-B, suéltalo y después una de estas teclas:

| Tecla | Qué hace |
|---|---|
| Ctrl-B y luego `K` | Abre el selector de sesh en un recuadro flotante |
| Ctrl-B y luego `L` | Vuelve a la sesión en la que estabas antes |
| Ctrl-B y luego `d` | Te desconecta y vuelve a la terminal normal |

En el selector, escribe parte de un nombre, muévete con las flechas y pulsa Enter. Esc lo cierra.

## Cierra una sesión

`sesh kill` termina una sesión y todos los programas que corren en ella, así que guarda antes tu trabajo. El proyecto sigue en tu archivo:

```sh
sesh kill api
sesh list --running
```

```text
website
```

El siguiente `sesh connect api` la crea otra vez y ejecuta sus órdenes de inicio.

## Problemas comunes

**Un cambio en `sesh.toml` no tiene efecto.** La sesión ya existe, y sesh solo lee las ventanas y las órdenes cuando la crea. Ciérrala con `sesh kill` y conéctate de nuevo.

**Un proyecto aparece dos veces en la lista.** Está en marcha y además en el archivo. Añade `--hide-duplicates` a `sesh list` o a `sesh picker`.

**La sesión de una subcarpeta tiene un nombre más largo de lo esperado.** Dentro de un repositorio de Git, sesh nombra la sesión con el repositorio y la ruta dentro de él, como `website/src`.

## Para seguir

- [Documentación de sesh](https://github.com/joshmedeski/sesh), con todas las opciones del archivo de configuración (en inglés).
- [Notas de cada versión](https://github.com/joshmedeski/sesh/releases).
