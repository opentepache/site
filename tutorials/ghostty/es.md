---
title: Configura la terminal Ghostty y aprende sus atajos
description: Elige tema y fuente en Ghostty, comprueba tu configuración, divide la ventana en paneles y resuelve el aviso de terminal en SSH.
packages: [ghostty]
tested: {ghostty: 1.4.0}
updated: 2026-12-28
---
Ghostty es un emulador de terminal: el programa de escritorio donde se ejecutan tu shell y tus órdenes. Tiene pestañas, paneles y temas de color, y se configura con un archivo de texto.

Esta guía es para quien acaba de instalarlo en un equipo con escritorio gráfico. Vas a ponerlo a tu gusto, comprobar la configuración antes de usarla y moverte con el teclado. La ventana necesita una sesión gráfica; las órdenes de consulta que aparecen aquí funcionan en cualquier terminal.

## Abre Ghostty

Búscalo en el menú de aplicaciones de tu escritorio o ejecútalo desde otra terminal:

```sh norun
ghostty
```

Para abrirlo con un programa en marcha, usa `-e`. Este ejemplo abre una ventana con `top`, el monitor de procesos:

```sh norun
ghostty -e top
```

## Crea tu configuración

Ghostty lee `~/.config/ghostty/config.ghostty`. Cada línea es `clave = valor`. La orden siguiente crea el archivo solo si no existe; si ya tienes uno, agrega las líneas a mano:

```sh
mkdir -p ~/.config/ghostty
[ -e ~/.config/ghostty/config.ghostty ] || cat > ~/.config/ghostty/config.ghostty <<'EOF'
theme = light:Catppuccin Latte,dark:Catppuccin Mocha
font-size = 13
window-padding-x = 8
keybind = ctrl+shift+h=new_split:left
EOF
ghostty +validate-config && echo "configuración correcta"
```

```text
configuración correcta
```

El tema tiene dos nombres: Ghostty usa uno u otro según el escritorio esté en modo claro u oscuro. `window-padding-x` deja un margen a los lados, y `keybind` añade un atajo que abre un panel a la izquierda.

Para aplicar los cambios en una ventana abierta, pulsa `Ctrl+Shift+,`. Algunos, como el margen, solo se ven en terminales nuevas.

## Elige tema y fuente

Las órdenes que empiezan con `+` consultan información sin abrir ventanas. Esta filtra los temas incluidos:

```sh
ghostty +list-themes | grep Catppuccin
```

```text
Catppuccin Frappe (resources)
Catppuccin Latte (resources)
Catppuccin Macchiato (resources)
Catppuccin Mocha (resources)
```

`(resources)` indica que vienen con Ghostty. Sin `| grep`, en una terminal, `ghostty +list-themes` muestra una vista previa interactiva; `Esc` la cierra. Para la fuente, `ghostty +list-fonts` enumera las que puede usar; pon el nombre en la clave `font-family`.

Si quieres saber qué hace una clave antes de usarla:

```sh
ghostty +explain-config window-padding-x | head -n 3
```

```text
Horizontal window padding. This applies padding between the terminal cells
and the left and right window borders. The value is in points, meaning that
it will be scaled appropriately for screen DPI.
```

## Detecta errores antes de recargar

`+validate-config` también revisa un archivo suelto, que se indica con `--config-file`. Aquí se prueba uno con dos fallos:

```sh
mkdir -p ~/ghostty-demo
printf 'font-size = big\nfont-famly = Mono\n' > ~/ghostty-demo/prueba
ghostty +validate-config --config-file="$HOME/ghostty-demo/prueba" || echo "hay errores"
```

```text
…/prueba:1:font-size: invalid value "big"
…/prueba:2:font-famly: unknown field
hay errores
```

## Usa pestañas y paneles

Estos son atajos predeterminados en Linux:

| Tecla | Qué hace |
|---|---|
| `Ctrl+Shift+T` | Abre una pestaña |
| `Ctrl+Shift+W` | Cierra la pestaña |
| `Alt+1` a `Alt+8` | Va a esa pestaña |
| `Ctrl+Shift+O` | Divide y abre un panel a la derecha |
| `Ctrl+Shift+E` | Divide y abre un panel abajo |
| `Ctrl+Alt+flechas` | Pasa al panel de ese lado |
| `Ctrl+Shift+Enter` | Amplía el panel actual; otra vez lo restaura |
| `Ctrl+Shift+F` | Busca en el texto de la terminal |
| `Ctrl+Shift+C` y `Ctrl+Shift+V` | Copia y pega |
| `Ctrl+Shift+P` | Abre la paleta de órdenes |

Un panel se cierra al salir de su shell con `exit`. `ghostty +list-keybinds` muestra todos los atajos activos, incluidos los tuyos.

## Problemas comunes

**Por SSH, tmux responde `missing or unsuitable terminal: xterm-ghostty`.** El servidor no conoce el tipo de terminal de Ghostty. `ghostty +ssh` envuelve a `ssh`: la primera vez copia la descripción de la terminal al servidor, y si no puede, usa `xterm-256color`. La copia queda en `~/.terminfo`, en el servidor.

```sh norun
ghostty +ssh ana@example.com
```

**Un cambio no se aplica.** Recarga con `Ctrl+Shift+,` y abre una pestaña nueva. Si además tienes un archivo `~/.config/ghostty/config`, Ghostty lee los dos, y `config.ghostty` prevalece cuando ambos definen la misma clave.

**`+validate-config` dice que el tema no se encuentra (`not found`).** El nombre distingue mayúsculas y lleva espacios tal como los muestra `+list-themes`, sin el `(resources)` final.

## Para seguir

- [Documentación de Ghostty](https://ghostty.org/docs), en inglés.
- [Referencia de claves de configuración](https://ghostty.org/docs/config/reference).
- [Ghostty y SSH](https://ghostty.org/docs/help/terminfo), sobre el tipo de terminal en servidores.
