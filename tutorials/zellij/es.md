---
title: Trabaja con paneles, pestañas y sesiones en Zellij
description: Divide la terminal, deja las sesiones en marcha al salir, describe un espacio de trabajo en un archivo y contrólalo desde scripts.
packages: [zellij]
tested: {zellij: 0.46.2}
updated: 2026-12-28
---
Zellij divide una terminal en paneles y pestañas y los guarda en una sesión que sigue en marcha cuando sales. En la parte de abajo de la pantalla muestra las teclas disponibles, así que no necesitas aprenderlas antes.

Esta guía es para quien mantiene varias terminales abiertas para un proyecto, o trabaja en un equipo remoto y no quiere perder lo que estaba en marcha si se corta la conexión. No hace falta ninguna cuenta.

## Describe tu espacio de trabajo

Crea una carpeta con un pequeño archivo de registro:

```sh
mkdir -p ~/zellij-demo && cd ~/zellij-demo
echo 'service started' > app.log
```

Un layout es un archivo que dice qué pestañas y paneles abrir. Este tiene una pestaña con una shell junto a un listado de archivos y otra que sigue el registro:

```sh
cat > dev.kdl <<'EOF'
layout {
    default_tab_template {
        pane size=1 borderless=true {
            plugin location="zellij:tab-bar"
        }
        children
        pane size=1 borderless=true {
            plugin location="zellij:status-bar"
        }
    }
    tab name="code" focus=true {
        pane split_direction="vertical" {
            pane
            pane command="ls" {
                args "-l"
            }
        }
    }
    tab name="logs" {
        pane command="tail" {
            args "-f" "app.log"
        }
    }
}
EOF
```

Un `pane` es una zona de la pantalla; `command` y `args` indican qué se ejecuta en ella. `split_direction="vertical"` coloca los paneles uno al lado del otro. El bloque `default_tab_template` conserva la barra de pestañas y la de teclas en todas las pestañas; sin él, un layout propio no tiene ninguna de las dos.

## Inicia una sesión y entra

`attach --create-background` crea una sesión sin entrar en ella y `--default-layout` fija su layout. La pausa deja que la sesión termine de arrancar antes de que las líneas siguientes le pregunten:

```sh
zellij attach --create-background dev options --default-layout ~/zellij-demo/dev.kdl
sleep 2
zellij list-sessions --short
zellij --session dev action query-tab-names
```

```text
dev
code
logs
```

La salida muestra la sesión y sus dos pestañas. Ahora entra:

```sh norun
zellij attach dev
```

La primera vez aparece una ventana de bienvenida; Esc la cierra. Para empezar con un solo panel vacío en lugar de un layout, ejecuta `zellij`.

## Muévete por la sesión

| Teclas | Qué hacen |
|---|---|
| Ctrl-P y luego `n` | Panel nuevo |
| Ctrl-P y luego `x` | Cierra el panel actual |
| Ctrl-P y luego `f` | Muestra el panel actual a pantalla completa, y vuelve |
| Ctrl-P y luego `w` | Muestra u oculta los paneles flotantes, que quedan encima de los demás |
| Ctrl-T y luego `n` | Pestaña nueva |
| Ctrl-T y luego `2` | Va a la segunda pestaña |
| Ctrl-O y luego `d` | Te desconecta: sales y todo sigue en marcha |
| Ctrl-G | Bloquea o desbloquea las teclas de Zellij |
| Ctrl-Q | Pregunta si quieres desconectarte o terminar la sesión |

Las teclas se pulsan una después de otra. Tras desconectarte, `zellij attach dev` te devuelve a la sesión.

## Ejecuta órdenes desde fuera

Desde cualquier terminal puedes actuar sobre una sesión con `--session`. `run` abre un panel nuevo con una orden e imprime su identificador. `action dump-screen` imprime lo que muestra un panel:

```sh
zellij --session dev run --name hello -- echo hello
pane=$(zellij --session dev run -- cat app.log)
sleep 1
zellij --session dev action dump-screen --pane-id "$pane"
```

```text
terminal_3
service started
```

La primera línea es el identificador del panel `hello`; el número puede variar. La segunda es el contenido del otro panel nuevo. `sleep` da tiempo a que la orden se ejecute. Esto sirve para enviar una tarea larga a una sesión desde un script y leer el resultado después.

## Recupera una sesión cerrada

Zellij guarda las sesiones una vez por minuto; `save-session` lo hace en el momento. `kill-session` detiene los programas de una sesión, pero conserva su descripción:

```sh
zellij --session dev action save-session
zellij kill-session dev
sleep 1
zellij list-sessions --no-formatting
```

```text
dev [Created …] (EXITED - attach to resurrect)
```

Al conectarte de nuevo, aquí en segundo plano, se reconstruyen las pestañas y los paneles:

```sh
zellij attach --create-background dev
sleep 1
zellij --session dev action query-tab-names
```

```text
code
logs
```

Los programas no continúan donde estaban. Un panel que tenía una orden espera a que pulses Enter antes de ejecutarla otra vez.

Para quitar una sesión definitivamente, bórrala. `--force` además la termina si está en marcha, y no se puede deshacer:

```sh
zellij delete-session --force dev
```

## Problemas comunes

**Un atajo de tu editor o de la shell abre un menú de Zellij.** Pulsa Ctrl-G para bloquear Zellij mientras usas ese programa. Para que empiece bloqueado, esta orden guarda el conjunto de teclas `unlock-first` en tu configuración, `~/.config/zellij/config.kdl`. Con él pulsas primero Ctrl-G y después letras sueltas, como `p` y `n` para un panel nuevo. El archivo anterior queda al lado como `config.kdl.bak`:

```sh
zellij setup --keybinding-preset unlock-first
```

**Las barras muestran símbolos raros.** A la tipografía de tu terminal le faltan. Inicia Zellij con la interfaz sencilla:

```sh norun
zellij options --simplified-ui true
```

**Avisa de que la sesión ya existe.** Usaste `-s` con un nombre ocupado. Usa `zellij attach` con ese nombre o mira los nombres con `zellij list-sessions`.

**Al seleccionar texto con el ratón no se copia como antes.** Zellij gestiona el ratón. Mantén Shift mientras seleccionas para que lo haga la terminal.

## Para seguir

- [Documentación de Zellij](https://zellij.dev/documentation/), con los layouts y los atajos de teclado (en inglés).
- [Código fuente y notas de cada versión](https://github.com/zellij-org/zellij).
