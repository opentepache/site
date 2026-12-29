---
title: Edita en la terminal con Fresh y atajos conocidos
description: Abre, busca y reemplaza, usa varios cursores, el explorador de archivos y los avisos de errores de Python con el editor Fresh.
packages: [fresh-editor]
tested: {fresh-editor: 0.5.13}
updated: 2026-12-28
---
Fresh es un editor de texto para la terminal que usa atajos parecidos a los de un editor de escritorio: `Ctrl+S` guarda, `Ctrl+Z` deshace y el ratón funciona. No tiene modos, así que lo que escribes aparece donde está el cursor. Esta guía es para quien quiere editar archivos y código en una terminal sin aprender las órdenes de Vim.

Conviene saber algo antes de empezar. Si no lo cambias, Fresh consulta cada día si hay una versión nueva y envía datos básicos de uso sin identificarte, como su versión, tu sistema operativo y el tipo de terminal. La preparación de abajo lo desactiva; las actualizaciones te llegan por APT.

## Prepara los archivos y la configuración

Crea una carpeta con dos archivos de prueba:

```sh
mkdir -p ~/fresh-demo && cd ~/fresh-demo
cat > app.conf <<'EOF'
color = blue
size = 10
border = blue
EOF
cat > main.py <<'EOF'
def double(n):
    return n * 2


print(double(21))
print(total)
EOF
```

Después escribe el archivo de ajustes. `check_for_updates` en `false` desactiva la consulta y el envío de datos. El bloque `lsp` pide que el servidor de Python, del que se habla más abajo, arranque solo. Si ya tienes ese archivo, la orden no lo toca; agrega las claves a mano:

```sh
mkdir -p ~/.config/fresh
[ -e ~/.config/fresh/config.json ] || cat > ~/.config/fresh/config.json <<'EOF'
{
  "check_for_updates": false,
  "lsp": {
    "python": { "command": "pylsp", "enabled": true, "auto_start": true }
  }
}
EOF
fresh --cmd config show | grep '"check_for_updates"'
```

```text
  "check_for_updates": false,
```

## Abre, edita y guarda

```sh norun
fresh app.conf
```

Escribe directamente. Estas son las teclas básicas:

| Tecla | Qué hace |
|---|---|
| `Ctrl+S` | Guarda |
| `Ctrl+Z` | Deshace |
| `Ctrl+O` | Abre un archivo |
| `Ctrl+G` | Va a un número de línea |
| `F1` | Abre el manual |
| `Ctrl+Q` | Sale; si hay cambios sin guardar, pregunta qué hacer |

## Encuentra órdenes y archivos

`Ctrl+P` abre la paleta, una caja de búsqueda sobre el editor. Empieza con `>`, que busca órdenes: escribe parte del nombre, como `terminal`, y elige con las flechas y `Enter`.

Si borras el `>` con `Retroceso`, la misma caja busca archivos de la carpeta. Escribir `main` basta para abrir `main.py`. Junto a muchas órdenes aparece su atajo.

Fresh toma el idioma de tu sistema. En esta guía los nombres de las órdenes están en español, con el nombre en inglés entre paréntesis por si tu sistema usa ese idioma.

## Reemplaza y edita en varios sitios

En `app.conf`, pulsa `Ctrl+R`, escribe `blue`, pulsa `Enter`, escribe `green` y vuelve a pulsar `Enter`. Fresh cambia las dos apariciones y lo indica en la barra de abajo. `Ctrl+Z` lo deshace.

Para decidir caso por caso usa `Ctrl+Alt+R`. En cada coincidencia responde `y` para cambiarla, `n` para saltarla, `a` para cambiar todas las que quedan o `c` para cancelar.

Los cursores múltiples sirven para escribir en varios sitios a la vez. Pon el cursor sobre `blue` y pulsa `Ctrl+D` dos veces: la primera selecciona la palabra y la segunda añade la siguiente. Lo que escribas reemplaza ambas. `Esc` deja un solo cursor.

## Usa el explorador, los paneles y la terminal

Abre una carpeta entera con un punto:

```sh norun
fresh .
```

| Tecla u orden de la paleta | Qué hace |
|---|---|
| `Ctrl+B` | Muestra u oculta el explorador de archivos |
| `Ctrl+E` | Pasa del explorador al texto y viceversa |
| `División horizontal` o `División vertical` (`Split Horizontal`, `Split Vertical`) | Divide la vista en dos |
| `Alt+]` | Pasa al siguiente panel |
| `Abrir terminal abajo` (`Open Terminal Below`) | Abre una shell en un panel inferior |
| `Ctrl+Space` | Sale de la terminal para volver a usar las teclas del editor |

## Ve errores de Python mientras editas

Un servidor de lenguaje es un programa que analiza el código y avisa al editor. Instala el de Python y el analizador que detecta errores; se usa `sudo` porque es APT:

```sh
sudo apt-get install -y python3-pylsp python3-pyflakes
```

Abre el archivo de prueba:

```sh norun
fresh main.py
```

A los pocos segundos la barra de abajo muestra `LSP (on)` y `E:1`, y la línea 6 tiene una marca: `total` no está definido.

| Tecla | Qué hace |
|---|---|
| `F8` | Salta al siguiente error y muestra su mensaje |
| `F12` | Va a la definición del nombre bajo el cursor |
| `F2` | Cambia el nombre en todos sus usos |

La configuración de la preparación arranca este servidor. Para otros lenguajes, instala su servidor y añade una entrada igual bajo `lsp`.

## Problemas comunes

**Los ajustes no tienen efecto.** Si `config.json` tiene un error de sintaxis, Fresh arranca con sus valores predeterminados, incluidos la consulta de versiones y el envío de datos. `fresh --cmd config show` muestra los valores que aplica y `fresh --cmd config paths` el archivo que lee. Busca una coma o una llave que falte.

**La barra dice `LSP (off)` o `LSP (error)`.** Con `off`, el servidor no se arrancó: comprueba que tu `config.json` tenga `auto_start` en `true`. Con `error`, no pudo arrancar: comprueba que `python3-pylsp` esté instalado.

**`Ctrl+P` muestra órdenes y querías un archivo.** Borra el `>` con `Retroceso`.

**Un plugin impide trabajar.** `fresh --safe` arranca sin plugins y sin `init.ts`, el archivo donde puedes añadir código propio. Tu `config.json` se sigue aplicando.

## Para seguir

- [Documentación de Fresh](https://getfresh.dev/docs), en inglés.
- [Código fuente y notas de cada versión](https://github.com/sinelaw/fresh).
