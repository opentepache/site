---
title: Guarda una página web entera en un archivo con monolith
description: Conserva una página web en un solo archivo HTML que abre sin conexión, con sus estilos e imágenes dentro, y elige qué dejar fuera.
packages: [monolith]
tested: {monolith: 2.12.0}
updated: 2026-12-28
---
Una página guardada desde el navegador suele quedar como un archivo más una carpeta de piezas sueltas, y un marcador deja de servir cuando la página cambia o desaparece. monolith descarga una página y mete sus estilos, imágenes y scripts en un solo archivo HTML, que puedes conservar, enviar o leer sin conexión.

Esta guía es para quien archiva documentación, artículos o comprobantes. Los ejemplos usan una página pequeña que creas tú, y la dirección reservada `example.com` para los pasos que necesitan red.

## Crea una página de práctica

Una página con una hoja de estilos, una imagen, un script y un enlace:

```sh
mkdir -p ~/monolith-demo/site && cd ~/monolith-demo
cat > site/index.html <<'EOF'
<!doctype html>
<html lang="es">
<head><meta charset="utf-8"><title>Notas del sendero</title><link rel="stylesheet" href="style.css"></head>
<body>
<h1>Notas del sendero</h1>
<img src="map.svg" alt="Mapa">
<p><a href="gear.html">Lista de equipo</a></p>
<script src="app.js"></script>
</body>
</html>
EOF
echo 'h1 { color: darkgreen; }' > site/style.css
echo '<svg xmlns="http://www.w3.org/2000/svg" width="40" height="40"><circle cx="20" cy="20" r="18"/></svg>' > site/map.svg
echo 'console.log("hola");' > site/app.js
```

## Guárdala en un solo archivo

Dale a monolith la página y, con `-o`, el nombre del resultado. Si ya existe un archivo con ese nombre, lo reemplaza sin preguntar. Las primeras líneas de la salida son los recursos que lee:

```sh
monolith site/index.html -o trip.html
grep -o 'data:[a-z/+-]*' trip.html
```

```text
file:///home/ana/monolith-demo/site/index.html
file:///home/ana/monolith-demo/site/style.css
file:///home/ana/monolith-demo/site/map.svg
file:///home/ana/monolith-demo/site/app.js
data:text/css
data:image/svg+xml
```

Las entradas `data:` son la hoja de estilos y la imagen, que ahora van escritas dentro del archivo. Abre `trip.html` en tu navegador. Los enlaces a otras páginas no se siguen: el de la lista de equipo sigue apuntando a su ubicación original.

## Guarda una página de la web

Lo mismo sirve con una dirección. `-q` oculta la lista de recursos y también los mensajes de error; `date +%F` pone la fecha de hoy en el nombre, para que cada copia se conserve:

```sh
monolith -q https://example.com -o "example-$(date +%F).html"
grep -o 'Saved from [^ ]*' example-*.html
```

```text
Saved from https://example.com/
```

monolith anota al principio del archivo de dónde salió la página y cuándo.

## Deja fuera lo que no necesitas

`-j` quita el JavaScript y `-i` quita las imágenes. `grep -c` cuenta las líneas que contienen el script en cada copia:

```sh
monolith -q -j -i site/index.html -o text-only.html
grep -c 'console.log' trip.html text-only.html
```

```text
trip.html:1
text-only.html:0
```

Hay opciones parecidas para los estilos (`-c`), las fuentes (`-F`), los marcos (`-f`), el audio (`-a`) y el video (`-v`). Quitar lo que sobra deja un archivo más pequeño.

## Evita que la copia salga a internet

Una página guardada todavía puede intentar cargar algo de internet cuando la abres. `-I` (aislar) agrega una regla que le pide al navegador que no lo haga. `-M` omite la línea con el origen y la fecha:

```sh
monolith -q -I -M site/index.html -o isolated.html
grep -o 'Content-Security-Policy" content="[^"]*"' isolated.html
```

```text
Content-Security-Policy" content="default-src 'unsafe-eval' 'unsafe-inline' data:;"
```

## Recibe la página de otro programa

Con `-` como origen, monolith lee el HTML de la entrada estándar. `-b` indica la dirección desde la que parten las rutas relativas:

```sh
curl -s https://example.com | monolith -q - -b https://example.com/ -o piped.html
ls piped.html
```

```text
piped.html
```

Sirve cuando otro programa descarga o produce la página. monolith no ejecuta JavaScript, así que una página que arma su contenido en el navegador sale casi vacía. Un navegador sin interfaz puede imprimir el HTML ya armado y pasárselo de esta manera.

## Problemas comunes

**La carpeta de destino no existe.** Agrega `-D` para crearla:

```sh
monolith site/index.html -o archivo/2026/trip.html || echo "estado $?"
monolith -q -D site/index.html -o archivo/2026/trip.html
ls archivo/2026
```

```text
…
Error: cannot write to 'archivo/2026/trip.html': directory 'archivo/2026' does not exist (use --create-dirs to create it)
estado 1
trip.html
```

**Falta una imagen en la copia.** monolith marca en su lista los recursos que no pudo leer, como `(file not found)` o `(404 Not Found)`, y sigue adelante. Revisa la lista, sin `-q`, antes de borrar el original.

**La página pide iniciar sesión.** monolith no usa la sesión de tu navegador. `-C` lee un archivo de cookies en formato Netscape, que suele llamarse `cookies.txt`; guárdalo en privado, porque da acceso a tu cuenta.

**Un sitio rechaza la descarga o tarda demasiado.** `-u` cambia el nombre de navegador que se anuncia y `-t` los segundos de espera.

## Para seguir

- [README de monolith 2.12.0](https://github.com/Y2Z/monolith/tree/v2.12.0), en inglés, con todas las opciones y maneras de combinarlo con un navegador sin interfaz.
- `monolith --help` enumera las opciones en una pantalla.
