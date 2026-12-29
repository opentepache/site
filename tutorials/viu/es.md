---
title: Mira imágenes en la terminal con viu
description: Abre fotos y animaciones GIF sin salir de la terminal, elige su tamaño, recorre carpetas y míralas antes de escogerlas con fzf.
packages: [viu]
tested: {viu: 1.8.0}
updated: 2026-12-28
---
viu muestra imágenes dentro de la terminal. Sirve cuando trabajas por SSH o en una carpeta llena de fotos y quieres saber qué contiene un archivo antes de copiarlo o borrarlo.

La nitidez depende de tu terminal. Si admite alguno de los protocolos gráficos que viu conoce (Kitty, iTerm o Sixel), ves la imagen tal cual. Si no, viu la dibuja con medios bloques de color, que bastan para reconocerla.

## Crea unas imágenes de ejemplo

Puedes usar tus propios archivos. Para seguir los ejemplos al pie de la letra, instala ImageMagick con APT (hace falta `sudo` para instalar programas) y genera cuatro imágenes pequeñas:

```sh
sudo apt-get install -y imagemagick
mkdir -p ~/viu-demo/album && cd ~/viu-demo
convert -size 320x200 gradient:navy-orange sunset.png
convert -size 200x200 xc:none -fill seagreen -draw 'circle 100,100 100,20' dot.png
convert -size 320x200 gradient:white-black album/grey.jpg
convert -delay 20 -size 80x80 xc:red xc:green xc:blue -loop 0 blink.gif
```

## Muestra una imagen

Dale a viu el nombre de un archivo. Si no indicas el tamaño, ajusta la imagen a la terminal.

```sh
viu sunset.png
```

Para ver también el nombre, `-n` lo escribe encima de la imagen y `-c` debajo:

```sh
viu -c -w 20 sunset.png
```

## Elige el tamaño

`-w` es el ancho en columnas de la terminal y `-h` el alto en filas. Con uno solo, se mantienen las proporciones. Con los dos, la imagen se estira hasta ese tamaño.

```sh
viu -w 20 sunset.png
viu -h 8 sunset.png
```

Las zonas transparentes se dibujan sobre un fondo de cuadros. Con `-t` se ve ahí el fondo de la terminal, cuando viu está dibujando con bloques:

```sh
viu -w 20 dot.png
viu -w 20 -t dot.png
```

## Recorre una carpeta

Puedes pasar varios archivos o una carpeta. Con una carpeta aparecen las imágenes que están directamente en ella; `-r` entra además en sus subcarpetas. Con `-n` sabes cuál es cuál.

```sh
viu -n -w 12 sunset.png dot.png
viu -n -r -w 12 .
```

## Reproduce un GIF

Un GIF solo se repite hasta que pulsas `Ctrl+C`. `-1` lo reproduce una vez y `-s` muestra solo el primer cuadro. En las terminales que usan el protocolo de iTerm, la propia terminal reproduce el archivo y no hace caso de esas dos opciones; ahí agrega `-b`.

```sh
viu -1 -w 16 blink.gif
viu -s -w 16 blink.gif
```

## Mira las imágenes mientras eliges

fzf es un programa que filtra una lista mientras escribes, y puede llamar a viu para mostrar el archivo señalado. Instálalo con APT:

```sh
sudo apt-get install -y fzf
```

Después ejecuta esto en la carpeta de ejemplo. Muévete con las flechas y pulsa `Esc` para salir. fzf sustituye `{}` por el nombre del archivo, y la variable guarda el ancho de la zona de vista previa. `-b` pide bloques, que se ven bien dentro de otro programa.

```sh norun
ls *.png album/*.jpg | fzf --preview 'viu -b -w $FZF_PREVIEW_COLUMNS {}'
```

## Revisa una imagen antes de guardarla

viu también lee una imagen que le llega de otro programa; un guion representa esa entrada. Aquí ImageMagick gira la foto y viu muestra el resultado, sin crear ningún archivo:

```sh
convert sunset.png -rotate 90 png:- | viu -w 20 -
```

## Problemas comunes

**La imagen parece un mosaico.** Se está dibujando con bloques. Un `-w` mayor da más detalle; una terminal con protocolo gráfico muestra la imagen real.

**Ves `SIXEL IMAGE` y filas de signos de suma.** Pasa dentro de tmux: acepta imágenes Sixel, pero la terminal en la que se ejecuta no puede dibujarlas. Agrega `-b` para dibujar con bloques.

**Los colores se ven pobres.** Al dibujar con bloques, viu usa color completo solo si la variable `COLORTERM` dice `truecolor` o `24bit`, y 256 colores en caso contrario. Si sabes que tu terminal lo admite, defínela:

```sh
export COLORTERM=truecolor
viu -b -w 20 sunset.png
```

**Un error que dice `Unsupported`.** Pasaste un archivo que no es una imagen que viu pueda leer. Comprueba qué es con `file` seguido de su nombre.

## Para seguir

- [Documentación de viu](https://github.com/atanunq/viu#readme), en inglés, con los protocolos y las opciones.
- [Notas de cada versión](https://github.com/atanunq/viu/releases).
