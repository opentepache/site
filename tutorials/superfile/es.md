---
title: Administra archivos en paneles con superfile
description: Abre varias carpetas una al lado de otra en la terminal y copia, renombra, comprime y borra archivos con vista previa del seleccionado.
packages: [superfile]
tested: {superfile: 1.6.1}
updated: 2026-12-28
---
superfile es un gestor de archivos para la terminal. Divide la pantalla en una barra lateral con atajos, uno o varios paneles de archivos, una vista previa del archivo seleccionado y, abajo, las tareas en curso, los datos del archivo y el portapapeles. Le sirve a quien mueve archivos entre carpetas y quiere ver las dos a la vez. El programa se ejecuta como `spf`.

De forma predeterminada, al salir, superfile pregunta a GitHub, como mucho una vez al día, si hay una versión más nueva. La preparación de abajo lo desactiva, porque de las actualizaciones ya se encarga APT.

## Preparación

Estas órdenes crean un archivo de ajustes que desactiva la consulta de versiones. Si ya tienes uno, queda como está y puedes cambiar tú la línea `auto_check_update`. La segunda línea hace que superfile use sus valores predeterminados para todo lo demás; sin ella, al salir aparece un error sobre campos que faltan.

```sh
mkdir -p ~/.config/superfile
[ -f ~/.config/superfile/config.toml ] || cat > ~/.config/superfile/config.toml <<'EOF'
auto_check_update = false
ignore_missing_fields = true
EOF
```

Después crea una carpeta para practicar:

```sh
mkdir -p ~/spf-demo/docs ~/spf-demo/backup
cd ~/spf-demo
cat > docs/plan.txt <<'EOF'
Semana 1: juntar los archivos
EOF
cat > todo.txt <<'EOF'
- ordenar las fotos
EOF
find . -type f | sort
```

```text
./docs/plan.txt
./todo.txt
```

## Muévete por las carpetas

Abre superfile en la carpeta actual. La primera vez muestra un mensaje de bienvenida que se cierra al pulsar una tecla.

```sh norun
spf
```

| Tecla | Qué hace |
| --- | --- |
| Arriba y Abajo, o k y j | Mueve el cursor |
| Enter o l | Entra en la carpeta |
| h o Retroceso | Sube a la carpeta superior |
| / | Busca por nombre en la carpeta actual; `Enter` termina de escribir |
| . | Muestra u oculta los archivos ocultos |
| ? | Enumera las teclas |
| q o Esc | Sale |

## Copia entre dos carpetas

Pulsa `N` (mayúscula) para abrir un segundo panel en la misma carpeta, y `Tab` para saltar de un panel a otro. En uno de ellos, entra en `backup`. Vuelve al otro, pon el cursor en `todo.txt`, pulsa `Ctrl+C`, cambia de nuevo de panel y pulsa `Ctrl+V`. El cuadro del portapapeles, abajo, muestra lo que copiaste.

| Tecla | Qué hace |
| --- | --- |
| N | Panel nuevo en la carpeta actual |
| Tab | Pasa al panel siguiente |
| w | Cierra el panel |
| Ctrl+C | Copia |
| Ctrl+X | Corta |
| Ctrl+V | Pega |

## Crea, renombra y borra

| Tecla | Qué hace |
| --- | --- |
| Ctrl+N | Crea un archivo; si el nombre termina en `/`, crea una carpeta |
| Ctrl+R | Renombra |
| Ctrl+D | Envía a la papelera, después de confirmar con `Enter` |
| D | Borra definitivamente |
| e | Abre el archivo en tu editor |

Lo que borras con `D` no se puede recuperar. Lee el cuadro de confirmación antes de pulsar `Enter`. Con `e`, superfile usa el editor de la variable `EDITOR`, o `nano` si no hay ninguno.

## Selecciona varios archivos y comprímelos

Pulsa `v` para entrar en el modo de selección. `J` y `K` (mayúsculas) marcan archivos mientras bajas y subes, y `A` los marca todos. Entonces copiar, cortar y borrar actúan sobre todo lo marcado. Pulsa `Ctrl+A` para comprimir la selección en un archivo ZIP, y `v` otra vez para salir del modo. Para extraer un archivo comprimido, pon el cursor sobre él y pulsa `Ctrl+E`.

## Quédate en la última carpeta al salir

Un programa no puede cambiar la carpeta de tu shell. Esta función de Bash lo resuelve: superfile anota la carpeta en la que estabas y la función te lleva ahí. Solo ocurre cuando sales con `Q` (mayúscula).

```sh
cat >> ~/.bashrc <<'EOF'
spf() {
    local last
    command spf "$@"
    last="$(command spf path-list --lastdir-file)"
    if [ -f "$last" ]; then
        . "$last"
        rm -f -- "$last"
    fi
}
EOF
source ~/.bashrc
```

La misma función sirve en Zsh. Para Fish, consulta la documentación oficial.

## Problemas comunes

**Los iconos se ven como cuadros.** Salen de una tipografía Nerd Font. Instala una en el equipo donde se abre tu terminal, o agrega `nerdfont = false` al archivo de ajustes.

**`Ctrl+V` escribe texto en vez de pegar archivos.** Algunas terminales reservan esa tecla para su propio portapapeles. `Ctrl+W` también pega en superfile.

**Quieres otras teclas.** Están en `hotkeys.toml`, que puedes editar. Para ver dónde está ese archivo y los demás, ejecuta:

```sh
spf path-list
```

## Para seguir

- [Tutorial de superfile](https://superfile.dev/getting-started/tutorial/), en inglés, con el resto de las funciones.
- [Código fuente y notas de cada versión](https://github.com/yorukot/superfile).
