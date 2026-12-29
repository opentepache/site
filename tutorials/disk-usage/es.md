---
title: Averigua qué llena tu disco con dust
description: Mira qué carpetas y archivos ocupan más espacio, fíltralos por tipo o antigüedad y entiende lo que muestra dust sin adivinar.
packages: [du-dust]
tested: {du-dust: 1.2.8}
updated: 2026-12-28
---
Cuando un disco se llena, lo primero es saber qué carpetas guardan el espacio. `du` puede responderlo, pero tienes que ordenar y recortar su salida por tu cuenta. dust recorre una carpeta y dibuja un árbol con lo más grande que encuentra, con una barra y un porcentaje junto a cada entrada.

Esta guía es para quien cuida un portátil o un servidor y necesita liberar espacio. El paquete se llama `du-dust` y la orden es `dust`.

## Prepara una carpeta de ejemplo

Con estos archivos de tamaño conocido puedes comparar tus resultados con los de abajo. A dos de ellos se les pone una fecha de hace 90 días:

```sh
mkdir -p ~/dust-demo/videos ~/dust-demo/photos ~/dust-demo/project/build ~/dust-demo/logs
cd ~/dust-demo
head -c 40M /dev/zero > videos/trip.mp4
head -c 12M /dev/zero > videos/old-talk.mp4
head -c 9M /dev/zero > photos/beach.jpg
head -c 15M /dev/zero > photos/city.jpg
head -c 20M /dev/zero > project/build/app.bin
head -c 3M /dev/zero > logs/server.log
touch -d '90 days ago' videos/old-talk.mp4 logs/server.log
```

## Mira qué ocupa el espacio

Ejecuta `dust` dentro de la carpeta:

```sh
dust
```

```text
 3.0Mi     ┌── server.log  │██                                             │   3%
3.0Mi   ┌─┴ logs          │██                                             │   3%
 20Mi   │   ┌── app.bin   │██████████                                     │  20%
 20Mi   │ ┌─┴ build       │██████████                                     │  20%
 20Mi   ├─┴ project       │██████████                                     │  20%
9.0Mi   │ ┌── beach.jpg   │█████░░░░░░░                                   │   9%
 15Mi   │ ├── city.jpg    │███████░░░░░                                   │  15%
 24Mi   ├─┴ photos        │████████████                                   │  24%
 12Mi   │ ┌── old-talk.mp4│██████░░░░░░░░░░░░░░░░░░░                      │  12%
 40Mi   │ ├── trip.mp4    │███████████████████░░░░░░                      │  40%
 52Mi   ├─┴ videos        │█████████████████████████                      │  53%
 99Mi ┌─┴ .               │██████████████████████████████████████████████ │ 100%
```

Léelo desde abajo: la última línea es la carpeta entera, y cada rama de arriba es algo que está dentro. Lo más grande queda abajo, cerca del total. El ancho de las barras depende del ancho de tu terminal.

Para ver un solo nivel, limita la profundidad con `-d`. También puedes nombrar las carpetas que quieres medir, y dust agrega el total de ellas:

```sh
dust -d 1
dust -d 1 videos photos
```

## Encuentra los archivos más grandes

`-F` deja fuera las carpetas y enumera solo archivos. `-n` indica cuántas líneas se muestran:

```sh
dust -F -n 3
```

```text
 15Mi   ┌── city.jpg│█████████                                             │  15%
20Mi   ├── app.bin │███████████                                           │  20%
40Mi   ├── trip.mp4│██████████████████████                                │  40%
99Mi ┌─┴ .         │█████████████████████████████████████████████████████ │ 100%
```

## Filtra por tipo o por nombre

`-t` suma el espacio por extensión de archivo. `-e` cuenta solo las rutas que coinciden con una expresión regular (un patrón de texto), y `-X` deja fuera una carpeta o un archivo con ese nombre:

```sh
dust -t
dust -e '\.jpg$'
dust -X project -d 1
```

Aquí `\.jpg$` significa nombres que terminan en `.jpg`. Con un filtro, los porcentajes se calculan sobre lo que se contó, no sobre la carpeta entera.

## Encuentra archivos antiguos

`-M +30` deja los archivos modificados hace más de 30 días, y `-z 1M` oculta las entradas de menos de 1 MiB:

```sh
dust -F -M +30 -z 1M
```

```text
 3.0Mi   ┌── server.log  │██████████                                       │  20%
 12Mi   ├── old-talk.mp4│███████████████████████████████████████          │  80%
 15Mi ┌─┴ .             │████████████████████████████████████████████████ │ 100%
```

Que un archivo sea antiguo no significa que sobre. dust solo lee, así que decide qué borrar después de revisar cada archivo.

## Revisa las carpetas del sistema

En un servidor, buena parte del espacio está en `/var`. Algunas de sus carpetas solo las puede leer root, por eso hace falta `sudo`. `-x` se queda en el mismo sistema de archivos, así que no entra en otros discos montados dentro:

```sh
sudo dust -x -d 2 -n 15 /var
```

Si quieres una opción en todas las ejecuciones, ponla en el archivo de ajustes. Esta invierte el árbol, con el total arriba. Para volver atrás, borra la línea del archivo:

```sh
mkdir -p ~/.config/dust
echo 'reverse = true' >> ~/.config/dust/config.toml
dust -d 1
```

## Problemas comunes

**Avisa de que no tuvo permiso para todas las carpetas.** Algunas son de otro usuario, así que los totales quedan por debajo de los reales. `--print-errors` dice cuáles son. Usa `sudo` si necesitas contarlas.

**El tamaño no coincide con el que muestra otro programa.** dust informa el espacio que se usa en el disco. Un archivo disperso (con tramos vacíos que no se guardan) puede ocupar mucho menos que su longitud. `-s` muestra la longitud:

```sh
truncate -s 1G disk.img
dust -d 1 -n 3
dust -d 1 -n 3 -s
rm disk.img
```

`disk.img` aparece solo en el segundo árbol, con `1.0Gi`.

**Faltan entradas que esperabas ver.** De forma predeterminada, dust muestra tantas líneas como caben en tu terminal y elige las más grandes. Sube la cantidad con `-n`.

## Para seguir

- [Documentación de dust](https://github.com/bootandy/dust#readme), en inglés, con más opciones y el archivo de ajustes.
- [Notas de cada versión](https://github.com/bootandy/dust/releases).
