---
title: Encuentra espacio desperdiciado en imágenes con dive
description: Revisa una imagen de contenedor capa por capa, ve qué archivos desperdician espacio y evita que lleguen imágenes infladas a tu CI.
packages: [dive]
tested: {dive: 0.13.1}
updated: 2026-12-28
---
Una imagen de contenedor se construye por capas: en un Dockerfile, cada instrucción que cambia archivos agrega una. Borrar un archivo en una capa posterior lo oculta, pero su contenido sigue viajando con la imagen. dive muestra qué aporta cada capa y cuánto espacio se desperdicia.

Para construir el ejemplo necesitas Docker en marcha. dive también puede leer una imagen guardada en un archivo.

## Prepara una imagen con desperdicio

Este bloque instala Docker con APT. Sáltalo si ya lo tienes.

```sh
sudo apt-get update
sudo apt-get install -y docker.io
sudo usermod -aG docker "$(id -un)"
```

La última línea te permite usar Docker sin `sudo` y equivale a dar permisos de administrador. Tiene efecto en el siguiente inicio de sesión: cierra la sesión y vuelve a entrar antes de continuar.

El ejemplo crea un archivo de 20 MB que hace de descarga, lo copia a su sitio final y después borra el original:

```sh
mkdir -p ~/dive-demo && cd ~/dive-demo
cat > Dockerfile <<'EOF'
FROM busybox:1.37
RUN dd if=/dev/urandom of=/tmp/download.bin bs=1M count=20
RUN mkdir /app && cp /tmp/download.bin /app/data.bin
RUN rm /tmp/download.bin
EOF
docker build -t demo:v1 .
```

## Pide un veredicto

Con la variable `CI=true`, dive no abre su interfaz: analiza la imagen, aplica unas reglas y dice si las cumple.

```sh
CI=true dive demo:v1
```

```text
…
  efficiency: 54.7639 %
  wastedBytes: 20971520 bytes (21 MB)
  userWastedPercent: 50.0000 %
Inefficient Files:
Count  Wasted Space  File Path
    2         21 MB  /tmp/download.bin
…
Result:FAIL [Total:3] [Passed:0] [Failed:2] [Warn:0] [Skipped:1]
```

`efficiency` es la parte de la imagen que no está duplicada ni borrada. `userWastedPercent` compara el desperdicio con lo que agregaron tus capas, sin contar la imagen base.

## Explora las capas

```sh norun
dive demo:v1
```

A la izquierda están las capas y a la derecha sus archivos. Debajo de las capas aparecen el espacio desperdiciado y las rutas que lo causan.

| Tecla | Qué hace |
| --- | --- |
| Flechas arriba y abajo | Elige una capa o un archivo |
| `Tab` | Cambia entre la lista de capas y el árbol de archivos |
| `Ctrl+A` / `Ctrl+L` | Con la lista de capas activa: cambios acumulados hasta la capa / solo los de esa capa |
| `Space` | En el árbol: abre o cierra una carpeta |
| `Ctrl+U` | En el árbol: oculta o muestra los archivos sin cambios |
| `Ctrl+F` | Filtra los archivos por nombre |
| `Ctrl+C` | Sale |

Selecciona la segunda capa, pulsa `Tab` y después `Ctrl+U`: queda solo lo que esa capa cambió, el archivo en `/tmp` y dos carpetas vacías, `proc` y `sys`, que deja la construcción.

## Corrige el Dockerfile y compara

La solución es que el archivo sobrante nunca quede en una capa. Aquí se escribe directamente en su sitio; con una descarga real, descarga, usa y borra dentro de un mismo `RUN`.

```sh
cat > Dockerfile.v2 <<'EOF'
FROM busybox:1.37
RUN mkdir /app && dd if=/dev/urandom of=/app/data.bin bs=1M count=20
EOF
docker build -t demo:v2 -f Dockerfile.v2 .
docker images demo --format '{{.Tag}} {{.Size}}'
CI=true dive demo:v2
```

```text
v2 25.4MB
v1 46.4MB
…
Result:PASS [Total:3] [Passed:2] [Failed:0] [Warn:0] [Skipped:1]
```

## Fija tus propios límites

Un archivo `.dive-ci` en la carpeta donde ejecutas dive cambia las reglas. `lowestEfficiency` y `highestUserWastedPercent` se escriben entre 0 y 1.

```sh
cat > .dive-ci <<'EOF'
rules:
  lowestEfficiency: 0.95
  highestWastedBytes: 5MB
  highestUserWastedPercent: 0.20
EOF
CI=true dive demo:v1 || echo "image rejected"
```

```text
…
Result:FAIL [Total:3] [Passed:0] [Failed:3] [Warn:0] [Skipped:0]
image rejected
```

Como dive termina con estado de error, puedes poner esa línea, sin la parte que sigue a `||`, en tu integración continua después de construir la imagen.

## Analiza sin el servicio de Docker

Si te pasan una imagen guardada con `docker save`, usa `--source docker-archive`. `--json` guarda el resultado en un archivo para otros programas.

```sh
docker save demo:v1 -o demo.tar
dive demo.tar --source docker-archive --json report.json
grep efficiencyScore report.json
```

```text
    "efficiencyScore": 0.5476394725733437,
```

Leer el archivo no necesita el servicio de Docker; crearlo con `docker save` sí lo necesitó.

## Problemas comunes

**`cannot fetch image`.** Si la imagen no está en tu equipo, dive intenta descargarla. Comprueba el nombre con `docker images`. Si el mensaje que sigue dice `permission denied`, tu usuario aún no está en el grupo `docker` o no has vuelto a iniciar sesión.

**`dive build` rechaza `--ci`.** `dive build` pasa sus opciones a `docker build`. En un proceso automático, construye con `docker build` y después analiza con `dive`.

**La imagen aprueba, pero sigue siendo grande.** dive mide archivos duplicados o borrados, no programas que no necesitas. Para eso, mira el tamaño de cada capa y piensa en una imagen base más pequeña.

## Para seguir

- [Documentación de dive](https://github.com/wagoodman/dive), en inglés, con todas las teclas, las reglas y la configuración.
