---
title: Guarda las tareas de tu proyecto con just
description: Escribe las órdenes de un proyecto en un justfile, ponles nombre y parámetros, y ejecútalas siempre de la misma forma.
packages: [just]
tested: {just: 1.60.0}
updated: 2026-12-28
---
Todo proyecto acumula órdenes que nadie recuerda: cómo compilar, cómo empaquetar, cómo levantar un servidor local. `just` las guarda en un archivo llamado `justfile`, con nombres cortos que cualquiera del proyecto puede listar y ejecutar. Cada tarea con nombre es una receta.

Esta guía es para ti si guardas esas órdenes en el historial de la shell o en una nota.

## Escribe tu primer justfile

Crea una carpeta con unas notas para empaquetar y, a su lado, un `justfile`. Una línea que empieza con `#` encima de una receta es su descripción. Una `@` delante de una línea evita que `just` la imprima antes de ejecutarla.

```sh
mkdir -p ~/just-demo/notes && cd ~/just-demo
echo "comprar café" > notes/today.txt
cat > justfile <<'EOF'
# Saluda
greet name="mundo":
    @echo "Hola, {{name}}"

outdir := "dist"

# Borra la carpeta de salida
clean:
    rm -rf {{outdir}}

# Empaqueta las notas en un archivo
package: clean
    mkdir -p {{outdir}}
    tar -czf {{outdir}}/notes.tar.gz notes
EOF
just --list
```

```text
Available recipes:
    clean              # Borra la carpeta de salida
    greet name="mundo" # Saluda
    package            # Empaqueta las notas en un archivo
```

`just` sin argumentos ejecuta la primera receta del archivo. También funciona desde cualquier subcarpeta: busca hacia arriba el `justfile` más cercano y ejecuta la receta en la carpeta donde está ese archivo.

```sh
just
cd notes && just greet Ana && cd ..
```

```text
Hola, mundo
Hola, Ana
```

## Pasa valores a una receta

En `greet`, `name` es un parámetro con valor por omisión. Ya viste los dos casos. Una variable como `outdir`, definida con `:=`, se puede cambiar para una sola ejecución escribiendo `variable=valor` antes del nombre de la receta.

```sh
just outdir=release package
ls release
```

```text
rm -rf release
mkdir -p release
tar -czf release/notes.tar.gz notes
notes.tar.gz
```

La receta `clean` borra la carpeta que indique `outdir`, así que revisa el valor que pasas. La sección siguiente muestra cómo ver antes las órdenes.

## Encadena recetas y revisa antes de ejecutar

`package: clean` significa que primero se ejecuta `clean`. Estos requisitos previos se llaman dependencias. La opción `--dry-run` imprime lo que se ejecutaría, sin ejecutarlo, y `--show` imprime el código de una receta.

```sh
just --dry-run outdir=build package
just --show package
```

```text
rm -rf build
mkdir -p build
tar -czf build/notes.tar.gz notes
# Empaqueta las notas en un archivo
package: clean
    mkdir -p {{ outdir }}
    tar -czf {{ outdir }}/notes.tar.gz notes
```

## Carga ajustes desde un archivo .env

Los valores que cambian de un equipo a otro, como la dirección de un servidor, pueden vivir en un archivo llamado `.env`. La línea `set dotenv-load` indica a `just` que lo lea y pase su contenido a las recetas como variables de entorno. Los ajustes pueden ir en cualquier parte del archivo, así que añadirlos al final funciona. No subas `.env` a Git si contiene secretos.

```sh
echo 'SERVER=192.0.2.10' > .env
cat >> justfile <<'EOF'

set dotenv-load

# Muestra a dónde iría el archivo
target:
    @echo "Destino: $SERVER"
EOF
just target
```

```text
Destino: 192.0.2.10
```

## Escribe una receta de varias líneas

Cada línea de una receta se ejecuta en su propia shell. Un `cd` en una línea no afecta a la siguiente. Cuando las líneas deben compartir el estado, empieza la receta con una línea `#!`: todo el cuerpo se guarda como un script y se ejecuta de una vez. `set -euo pipefail` hace que Bash se detenga en el primer error.

```sh
cat >> justfile <<'EOF'

wrong:
    cd notes
    ls

right:
    #!/usr/bin/env bash
    set -euo pipefail
    cd notes
    ls
EOF
just wrong
just right
```

```text
cd notes
ls
justfile
notes
release
today.txt
```

`wrong` lista la carpeta del proyecto, mientras que `right` lista `notes`. Una receta escrita como script no imprime sus líneas antes de ejecutarlas. Para dos órdenes, también puedes unirlas en una línea: `cd notes && ls`.

## Problemas comunes

**Un nombre de receta está mal escrito.** `just` se detiene y sugiere el más parecido.

```sh
just packge
```

```text
error: justfile does not contain recipe `packge`
Did you mean `package`?
```

**`inconsistent leading whitespace`.** Todas las líneas de una receta deben tener la misma sangría. Mezclar tabuladores y espacios en una receta provoca este error. Configura tu editor para usar solo uno de los dos en este archivo.

**`parameter not set`.** La receta usa un `$NOMBRE` que la shell no conoce. Suele deberse a una de dos causas. Los valores definidos con `:=` en el `justfile` se escriben `{{outdir}}`, no `$outdir`. Y una variable que defines en una línea de la receta ya no existe en la siguiente: pon las dos órdenes en la misma línea, como en `X=1; echo "$X"`, o convierte la receta en un script.

## Para seguir

- [El manual de `just`](https://just.systems/man/en/), con todos los ajustes y funciones incluidas (en inglés).
- Ejecuta `just --help` para ver las opciones de la versión que tienes instalada.
