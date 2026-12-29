---
title: Versiona tu trabajo con Jujutsu y jjui
description: "Usa jj sobre un repositorio Git: sin área de preparación, con correcciones de cambios anteriores, deshacer, envío a Git y la interfaz jjui."
packages: [jujutsu, jjui]
tested: {jujutsu: 0.48.0, jjui: 0.10.14}
updated: 2026-12-28
---
Jujutsu es un sistema de control de versiones que puede guardar su historial en un repositorio Git, así que puedes usarlo en tus proyectos mientras los demás siguen con Git. Su orden es `jj`. jjui es una interfaz a pantalla completa para `jj`.

Esta guía es para quien ya conoce lo básico de Git. Hay dos ideas distintas. No existe el área de preparación: los archivos que estás editando ya pertenecen a un cambio, llamado copia de trabajo, que se escribe `@`. Además, cada operación queda registrada y se puede deshacer. En `jj`, el nombre de rama que publicas se llama marcador (bookmark).

## Prepara un repositorio

Crea un repositorio Git con un commit y deja que `jj` empiece a usarlo. Las variables `JJ_USER` y `JJ_EMAIL` fijan el autor solo para esta sesión de la terminal:

```sh
mkdir -p ~/jj-demo && cd ~/jj-demo
export JJ_USER="Ana" JJ_EMAIL="ana@example.com"
git init -q -b main
echo "# Demostración" > README.md
git add README.md
git -c user.name="$JJ_USER" -c user.email="$JJ_EMAIL" commit -qm "Agrega README"
jj git init
```

La carpeta tiene ahora `.git` y `.jj`. Para tu trabajo real, configura tu nombre una vez con `jj config set --user user.name "Tu Nombre"`, y haz lo mismo con `user.email`.

## Trabaja sin preparar archivos

Crea un archivo y consulta el estado:

```sh
echo "port = 8080" > app.ini
jj st
```

```text
Working copy changes:
A app.ini
Working copy  (@) : vnlvxvnl 2bc9aa78 (no description set)
Parent commit (@-): ryxuppxy 7a8d4cdf main | Agrega README
```

El archivo ya forma parte de `@`, sin ningún paso `add`. El primer identificador de cada línea es el del cambio y se mantiene mientras lo editas; el segundo es el del commit y varía con el contenido. Los tuyos serán distintos.

Ponle una descripción con `describe`. Después, `new` lo cierra y empieza el siguiente encima:

```sh
jj describe -m "Agrega la configuración"
jj new -m "Agrega el script de inicio"
echo 'echo iniciando' > start.sh
jj log -T 'description.first_line() ++ "\n"'
```

```text
@  Agrega el script de inicio
○  Agrega la configuración
○  Agrega README
◆
```

La opción `-T` elige qué imprime `log`, aquí solo la descripción de cada cambio. Ejecuta `jj log` sin nada más para ver también identificadores, autor y fecha. `@` marca dónde estás y `◆` es el punto de partida vacío que tiene todo repositorio de `jj`.

## Corrige un cambio anterior

Estás en el script de inicio, pero al archivo de configuración le falta una línea. `squash` mueve los cambios de `app.ini` desde `@` hasta su padre, al que apunta `@-`:

```sh
echo "timeout = 30" >> app.ini
jj squash app.ini
jj diff -r @- --git
```

```text
diff --git a/app.ini b/app.ini
new file mode 100644
index 0000000000..5f80d1b49a
--- /dev/null
+++ b/app.ini
@@ -0,0 +1,2 @@
+port = 8080
+timeout = 30
```

Los cambios que van encima se rehacen solos a partir de la versión corregida. Para trabajar dentro de un cambio antiguo, usa `jj edit` con su identificador; los archivos pasan a mostrar esa versión y lo que edites queda en ella.

## Deshaz cualquier operación

`abandon` descarta un cambio. Pruébalo con la configuración y mira cómo desaparece el archivo:

```sh
jj abandon @-
jj log -T 'description.first_line() ++ "\n"'
ls
```

```text
@  Agrega el script de inicio
○  Agrega README
◆
README.md  start.sh
```

`undo` revierte la última operación, sea cual sea:

```sh
jj undo
jj log -T 'description.first_line() ++ "\n"'
ls
```

```text
@  Agrega el script de inicio
○  Agrega la configuración
○  Agrega README
◆
README.md  app.ini  start.sh
```

También puedes consultar el historial de operaciones con sus identificadores:

```sh
jj op log -n 3
```

## Envía tu trabajo a un remoto Git

Para compartir un cambio le pones un marcador y lo envías. Aquí el remoto es una carpeta local, así que nada sale de tu equipo:

```sh
git init -q --bare ../jj-remote.git
jj git remote add origin ../jj-remote.git
jj new
jj bookmark create demo-work -r @-
jj git push --bookmark demo-work
```

`jj new` te deja en un cambio vacío, y `-r @-` pone el marcador en el que acabas de terminar. A diferencia de una rama de Git, el marcador no avanza cuando creas cambios. Muévelo con `jj bookmark set demo-work -r @-` y vuelve a enviar. Para traer lo que otros enviaron, usa `jj git fetch`.

## Haz lo mismo desde jjui

Deja un cambio pendiente y ejecuta `jjui` en la misma carpeta:

```sh
echo 'echo listo' >> start.sh
jj st
```

| Tecla | Qué hace |
|---|---|
| Flechas arriba y abajo, o `k` y `j` | Seleccionar un cambio |
| `l` | Ver los archivos del cambio seleccionado; Esc vuelve |
| `d` | Ver sus diferencias; Esc vuelve |
| Enter | Editar su descripción en el sitio; Ctrl+S guarda y Esc cancela |
| `n` | Cambio nuevo encima del seleccionado |
| `e` | Convertir el seleccionado en la copia de trabajo |
| `S` | Mover sus cambios a otro |
| `u` y `U` | Deshacer y rehacer, con confirmación |
| `@` | Saltar a la copia de trabajo |
| Ctrl+R | Recargar después de editar archivos por fuera |
| `?` | Ver todas las teclas |
| `q` | Salir |

Para pasar la línea pendiente al cambio del script, selecciona el cambio marcado con `@`, pulsa `S`, comprueba que el destino marcado como `into` sea `Agrega el script de inicio` y pulsa Enter. Si te arrepientes, `u` y Enter lo devuelven.

Para cambiar una descripción, sitúate en el cambio, pulsa Enter, reescribe el texto y pulsa Ctrl+S.

## Problemas comunes

**Git dice que no estás en ninguna rama.** Es lo esperado: `jj` deja a Git sin rama actual. Usa `jj` para el trabajo diario y los marcadores para publicar.

**Un archivo que no querías aparece en el cambio.** `jj` sigue por sí mismo los archivos nuevos. Agrégalo primero a `.gitignore` y después deja de seguirlo; el archivo se queda en el disco:

```sh
echo "listo" > local.env
jj st
echo local.env > .gitignore
jj file untrack local.env
jj st
```

**Una orden responde que un commit es inmutable.** Pertenece a la historia compartida, como la rama principal del remoto o una etiqueta. Crea un cambio nuevo encima con `jj new` en lugar de reescribirlo.

**`jj git push` rechaza un cambio porque no tiene autor.** Lo creaste antes de configurar tu nombre y tu correo. Configúralos como se indica al principio y actualiza el cambio actual:

```sh
jj metaedit --update-author
```

En el repositorio de práctica responde `Nothing changed.`, porque el autor ya estaba puesto.

## Para seguir

- [Documentación de Jujutsu](https://docs.jj-vcs.dev/latest/), en inglés, con un tutorial completo y una guía para quien viene de Git.
- [Documentación de jjui](https://idursun.github.io/jjui/).
