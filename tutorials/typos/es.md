---
title: Encuentra y corrige erratas en tu código con typos
description: Revisa todo un proyecto en busca de palabras mal escritas, mira las correcciones antes de aplicarlas y enseña a typos tus propios términos.
packages: [typos]
tested: {typos: 1.53.0}
updated: 2026-12-28
---
Una palabra mal escrita en un comentario no molesta. En el nombre de una función, en un mensaje de error o en la documentación, se propaga: otros la copian y quien busca la palabra correcta no la encuentra. typos revisa los archivos de un proyecto en busca de erratas comunes y puede corregirlas.

No funciona como el corrector de un editor de texto. En vez de marcar cada palabra que falta en un diccionario, busca errores conocidos, también dentro de nombres como `recieveMessage`. Así da pocas falsas alarmas, y por lo mismo algunos errores se le escapan. Solo revisa inglés: sirve para el código y los textos en ese idioma, no para detectar faltas en español. Esta guía es para quien escribe código o documentación en un proyecto.

## Prepara un proyecto de ejemplo

Crea una carpeta con algunos errores a propósito. La carpeta `vendor` representa código copiado de otro sitio:

```sh
mkdir -p ~/typos-demo/src ~/typos-demo/vendor && cd ~/typos-demo
cat > README.md <<'EOF'
# Demo project

This tool will recieve a file and seperate its fields.
EOF
cat > src/app.py <<'EOF'
def parse_adress(line):
    return line.split(",")

def recieveMessage(msg):
    nd = msg.get("nd")
    return nd
EOF
echo "teh original text" > vendor/notes.txt
```

## Revisa un proyecto

Sin argumentos, `typos` revisa la carpeta actual. `--format brief` muestra una línea por hallazgo, con archivo, línea y columna, y `--sort` mantiene siempre el mismo orden de archivos:

```sh
typos --sort --format brief
```

```text
./README.md:3:16: error: `recieve` should be `receive`
./README.md:3:35: error: `seperate` should be `separate`
./src/app.py:1:11: error: `adress` should be `address`
./src/app.py:4:5: error: `recieve` should be `receive`
./src/app.py:5:5: error: `nd` should be `and`
./src/app.py:5:19: error: `nd` should be `and`
./src/app.py:6:12: error: `nd` should be `and`
./vendor/notes.txt:1:1: error: `teh` should be `the`
```

Quita `--format brief` para ver cada error subrayado en su línea. En un repositorio Git, los archivos que aparecen en `.gitignore` se omiten.

## Mira las correcciones antes de aplicarlas

No apliques cambios a ciegas. `--diff` muestra lo que cambiaría dentro de los archivos sin tocarlos:

```sh
typos --sort --diff src
```

```text
--- src/app.py	original
+++ src/app.py	fixed
@@ -1 +1 @@
-def parse_adress(line):
+def parse_address(line):
@@ -4,3 +4,3 @@
-def recieveMessage(msg):
-    nd = msg.get("nd")
-    return nd
+def receiveMessage(msg):
+    and = msg.get("and")
+    return and
```

Dos correcciones están bien y tres romperían el programa: `nd` es aquí una clave de los datos, y `and` es una palabra reservada de Python.

## Enséñale tus palabras

Un archivo llamado `_typos.toml` en la raíz del proyecto guarda la configuración. En `extend-words`, una palabra que apunta a sí misma se acepta como correcta. `extend-exclude` enumera rutas que typos no debe leer:

```sh
cat > _typos.toml <<'EOF'
[default.extend-words]
nd = "nd"

[files]
extend-exclude = ["vendor/"]
EOF
typos --sort --format brief
```

```text
./README.md:3:16: error: `recieve` should be `receive`
./README.md:3:35: error: `seperate` should be `separate`
./src/app.py:1:11: error: `adress` should be `address`
./src/app.py:4:5: error: `recieve` should be `receive`
```

Guarda este archivo en el repositorio para que todo el equipo obtenga el mismo resultado. Cuando lo que quieres aceptar es un nombre completo, como una función de una biblioteca, usa `[default.extend-identifiers]`: acepta ese nombre y nada más.

## Aplica las correcciones

`-w` (de *write changes*, escribir los cambios) edita los archivos y además renombra los que tienen una errata en el nombre. Hazlo con tu trabajo confirmado, o al menos copiado en otro lugar, para poder revisar los cambios y deshacerlos:

```sh
typos -w
cat README.md src/app.py
typos && echo "no typos left"
```

```text
# Demo project

This tool will receive a file and separate its fields.
def parse_address(line):
    return line.split(",")

def receiveMessage(msg):
    nd = msg.get("nd")
    return nd
no typos left
```

La clave `nd` queda como estaba. Una función renombrada tiene que cambiar en todos los sitios donde se usa, así que ejecuta después tus pruebas, sobre todo si alguien la llama desde fuera de la carpeta corregida.

## Revisa un texto suelto

Si pones `-` en lugar de una ruta, typos lee lo que llega por el teclado o por una tubería. Esto revisa un mensaje de commit antes de usarlo:

```sh
echo "Fix teh parser and update the adress field" | typos --format brief -
```

```text
-:1:5: error: `teh` should be `the`
-:1:31: error: `adress` should be `address`
```

## Problemas comunes

**`-w` deja algunos errores.** Cuando una errata tiene más de una corrección posible, typos la señala y deja que elijas tú:

```sh
echo "wich one" > question.txt
typos --format brief -w question.txt
```

```text
question.txt:1:1: error: `wich` should be `which`, `witch`
```

**Una comprobación en CI pasa aunque hay errores.** `--diff` termina con estado 0 cuando cada hallazgo tiene una sola corrección. Para una comprobación automática, ejecuta `typos` sin esa opción, que termina con estado 2 cuando encuentra algo:

```sh
echo "teh" > question.txt
typos --diff question.txt > /dev/null; echo "with --diff: $?"
typos question.txt > /dev/null; echo "without it: $?"
```

```text
with --diff: 0
without it: 2
```

**`-w` cambió el nombre de un archivo.** typos también revisa los nombres de archivo, y `-w` los corrige. Si ya existe un archivo con el nombre correcto, lo sobrescribe. `--diff` no avisa de estos cambios de nombre, pero una ejecución sin opciones sí:

```sh
rm question.txt
touch src/recieve.py
typos src
```

```text
error: `recieve` should be `receive`
  ╭▸ 
1 │ src/recieve.py
  ╰╴    ━━━━━━━
```

Para corregir solo el contenido y dejar los nombres como están, agrega `--no-check-filenames`:

```sh
typos -w --no-check-filenames src
ls src
```

```text
app.py
recieve.py
```

**Los archivos ocultos no se revisan.** Los archivos y carpetas que empiezan con un punto, como `.github`, se omiten si no dices otra cosa. `--hidden` los incluye:

```sh
mkdir -p .github && echo "teh" > .github/notes.md
typos --format brief --hidden .github
```

```text
.github/notes.md:1:1: error: `teh` should be `the`
```

## Para seguir

- [Referencia de la configuración](https://github.com/crate-ci/typos/blob/main/docs/reference.md), en inglés, con todas las opciones de `_typos.toml`.
- [Página del proyecto y acción para GitHub](https://github.com/crate-ci/typos).
