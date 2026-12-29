---
title: Busca archivos y texto con fd, ripgrep y fzf
description: Busca en un proyecto por nombre o contenido, deja fuera lo que git ya ignora y elige un resultado de forma interactiva desde la terminal.
packages: [fd-find, ripgrep, fzf]
tested: {fd-find: 10.5.2, ripgrep: 16.0.0, fzf: 0.77.0}
updated: 2026-12-28
---
En un proyecto buscas un archivo o una línea de texto muchas veces al día. Estas tres herramientas lo cubren: fd encuentra archivos por su nombre, ripgrep busca dentro de ellos y fzf te deja elegir un resultado de una lista escribiendo unas pocas letras.

Esta guía es para quien trabaja con código o con muchos archivos de texto en la terminal. Ayuda saber qué hacen `find` y `grep`, aunque no hace falta. Dos órdenes no se llaman como su paquete: fd se ejecuta como `fdfind`, y ripgrep como `rg`.

## Prepara un proyecto de ejemplo

Crea un proyecto pequeño con algunos archivos, uno oculto y una carpeta `build` que git debe ignorar:

```sh
mkdir -p ~/find-demo && cd ~/find-demo
git init -q
mkdir src tests docs build
cat > src/app.py <<'EOF'
import utils

def main():
    # TODO: leer el puerto de los ajustes
    utils.start(8080)
EOF
cat > src/utils.py <<'EOF'
def start(port):
    print(f"escuchando en {port}")
EOF
cat > tests/test_app.py <<'EOF'
from src import app

# TODO: probar un segundo puerto
EOF
printf '# Instalación\n\nTodo pendiente: elegir un puerto.\n' > docs/setup.md
echo 'puerto 8080 listo' > build/app.log
echo 'PORT=8080' > .env
echo 'build/' > .gitignore
```

## Encuentra archivos por su nombre

Dale a `fdfind` parte de un nombre y enumera lo que coincide dentro de la carpeta actual. `-e` filtra por extensión y `-t d` deja solo las carpetas:

```sh
fdfind app
fdfind -e md
fdfind -t d
```

```text
src/app.py
tests/test_app.py
docs/setup.md
docs/
src/
tests/
```

Lo que escribes es una expresión regular, un pequeño lenguaje de patrones. Si el patrón va todo en minúsculas, no distingue mayúsculas; con una sola mayúscula, sí.

## Busca dentro de los archivos

`rg` busca en el contenido de todos los archivos de la carpeta que le indiques, aquí `.`, la actual. `-n` añade el número de línea, `-i` no distingue mayúsculas, `-l` enumera solo los nombres de archivo y `-C1` añade una línea de contexto alrededor de cada coincidencia. `--sort path` mantiene el mismo orden en la salida; sin esa opción puede cambiar de una vez a otra.

```sh
rg -n --sort path TODO .
rg -i --sort path -l todo .
rg -n -C1 'def start' .
```

```text
./src/app.py:4:    # TODO: leer el puerto de los ajustes
./tests/test_app.py:3:# TODO: probar un segundo puerto
./docs/setup.md
./src/app.py
./tests/test_app.py
./src/utils.py:1:def start(port):
./src/utils.py-2-    print(f"escuchando en {port}")
```

Aquí los resultados aparecen como `rg` los escribe en un archivo o los pasa a otro programa. En tu pantalla pone cada nombre de archivo en su propia línea, con sus coincidencias debajo, y siempre añade los números de línea.

En el último resultado, `:` marca la línea que coincide y `-` el contexto. Puedes limitar la búsqueda a un lenguaje con `-t`, y buscar el texto tal cual, sin las reglas de las expresiones regulares, con `-F`:

```sh
rg --sort path -t py -l port .
rg -n --sort path -F 'start(' .
```

```text
./src/app.py
./src/utils.py
./tests/test_app.py
./src/app.py:5:    utils.start(8080)
./src/utils.py:1:def start(port):
```

## Mira los archivos ocultos e ignorados

Las dos herramientas saltan los archivos ocultos (los que empiezan con un punto) y, dentro de un repositorio git, lo que excluye `.gitignore`. Así quedan fuera los archivos compilados y las dependencias descargadas. Cuando los necesites, pídelos:

```sh
rg --sort path 8080 .
rg --sort path --hidden --no-ignore 8080 .
fdfind -H env
fdfind -I log
```

```text
./src/app.py:    utils.start(8080)
./.env:PORT=8080
./build/app.log:puerto 8080 listo
./src/app.py:    utils.start(8080)
.env
build/app.log
```

En `rg` las opciones son `--hidden` y `--no-ignore`; en `fdfind`, `-H` e `-I`. Con `--hidden`, `rg` mira además dentro de la carpeta `.git`.

## Haz algo con los resultados

`-X` ejecuta una orden una sola vez con todos los archivos encontrados como argumentos. Aquí cuenta líneas, y `sort -n` las ordena por cantidad:

```sh
fdfind -e py -X wc -l | sort -n
rg -n --sort path TODO -r FIXME .
```

```text
  2 ./src/utils.py
  3 ./tests/test_app.py
  5 ./src/app.py
 10 total
./src/app.py:4:    # FIXME: leer el puerto de los ajustes
./tests/test_app.py:3:# FIXME: probar un segundo puerto
```

La segunda orden usa `-r` para mostrar cómo quedaría cada línea con un reemplazo. Solo cambia lo que se imprime; los archivos siguen igual.

## Elige un resultado con fzf

fzf lee una lista y la reduce mientras escribes. No hace falta que las letras vayan seguidas. Con `--filter` imprime las coincidencias sin abrir la pantalla, lo que sirve para ver cómo elige:

```sh
fdfind -t f | fzf --filter utl
```

```text
src/utils.py
```

Sin esa opción, fzf ocupa la terminal e imprime la línea que elijas. La primera de estas órdenes muestra además a un lado el contenido del archivo señalado, donde `{}` representa esa línea:

```sh norun
fdfind -t f | fzf --preview 'cat {}'
rg -n TODO . | fzf
```

| Tecla | Qué hace |
| --- | --- |
| Arriba y Abajo | Recorre la lista |
| Enter | Acepta la línea señalada |
| Esc | Sale sin elegir |

## Usa fzf desde tu shell

fzf también puede agregar atajos a Bash. Estas líneas los activan en todas las sesiones e indican al atajo de archivos que use `fdfind`, para que deje fuera los ignorados y los ocultos:

```sh
echo 'eval "$(fzf --bash)"' >> ~/.bashrc
echo "export FZF_CTRL_T_COMMAND='fdfind --type f'" >> ~/.bashrc
source ~/.bashrc
```

| Tecla | Qué hace |
| --- | --- |
| Ctrl-T | Elige archivos y los pega en la línea de órdenes |
| Tab | En esa lista, marca varios archivos |
| Ctrl-R | Busca en el historial de órdenes |
| Alt-C | Elige una carpeta y entra en ella |

También puedes escribir `**` y pulsar Tab para completar una ruta buscando. Escribe esto y pulsa Tab justo después de los asteriscos, sin espacio:

```sh norun
cat src/**
```

En Zsh, usa `source <(fzf --zsh)` en `~/.zshrc`. En Fish, `fzf --fish | source` en `~/.config/fish/config.fish`.

## Problemas comunes

**`fd` responde que la orden no existe.** El paquete la instala como `fdfind`. Si prefieres el nombre corto, agrega un alias; vale en las terminales nuevas:

```sh
echo "alias fd=fdfind" >> ~/.bashrc
```

**Un archivo que sabes que existe no aparece.** Lo más probable es que esté oculto o ignorado. Repite la búsqueda con las opciones de la sección «Mira los archivos ocultos e ignorados».

**`rg` no encuentra nada dentro de un bucle `while read` o después de un `|`.** Si no indicas una carpeta y otro programa le está enviando texto, `rg` busca en ese texto en lugar de en tus archivos. Escribe la carpeta, aunque sea `.`.

**El texto que buscas empieza con un guion.** `rg` lo toma por una opción. Ponle `-e` delante:

```sh
echo 'ejecutar con --verbose' > docs/flags.md
rg -e --verbose docs
```

```text
docs/flags.md:ejecutar con --verbose
```

## Para seguir

- [Guía de uso de ripgrep](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md), en inglés, con filtros y configuración.
- [Documentación de fd](https://github.com/sharkdp/fd), en inglés, con más formas de ejecutar órdenes sobre los resultados.
- [Documentación de fzf](https://junegunn.github.io/fzf/), en inglés, con su sintaxis de búsqueda y sus ajustes.
