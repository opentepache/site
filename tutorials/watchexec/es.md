---
title: Ejecuta una orden al cambiar tus archivos con watchexec
description: Repite pruebas, reinicia un servidor o vuelve a compilar cada vez que guardas un archivo, eligiendo qué cambios cuentan.
packages: [watchexec]
tested: {watchexec: 2.10.0}
updated: 2026-12-28
---
Cuando programas, es habitual guardar un archivo, pasar a la terminal y repetir la misma orden. watchexec se encarga de repetirla: vigila una carpeta y ejecuta tu orden cada vez que algo cambia dentro. Sirve con cualquier lenguaje y cualquier orden.

Esta guía es para ti si ejecutas pruebas, scripts de compilación o servidores locales mientras editas.

## Crea un proyecto pequeño

```sh
mkdir -p ~/watchexec-demo/src && cd ~/watchexec-demo
echo 'echo "versión 1"' > src/app.sh
echo "notas" > src/leeme.txt
```

En el día a día arrancas watchexec en una terminal, editas en tu editor y lo detienes con Ctrl+C. Para que cada ejemplo quepa en una sola terminal, aquí arranca en segundo plano con `&`, una orden cambia el archivo y `kill` lo detiene. `$!` es el número de proceso de la última orden en segundo plano.

## Ejecuta una orden con cada cambio

`-w` indica la carpeta que se vigila y `-e` deja pasar solo los cambios en archivos con esa extensión. Lo que sigue a `--` es la orden. Se ejecuta una vez al empezar y otra después de cada cambio.

```sh
watchexec -w src -e sh -- sh src/app.sh &
watcher=$!
sleep 1
echo 'echo "versión 2"' > src/app.sh
sleep 1
echo "más notas" >> src/leeme.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: sh src/app.sh]
versión 1
[Command was successful]
[Running: sh src/app.sh]
versión 2
[Command was successful]
```

El cambio en `leeme.txt` no ejecuta nada porque no termina en `.sh`. Las líneas entre corchetes son de watchexec y pueden aparecer un poco antes o después de la salida de tu orden. Para tus pruebas basta algo como `watchexec -e py -- pytest`. Añade `-c` para limpiar la pantalla antes de cada ejecución y `-q` para ocultar los mensajes entre corchetes.

## Reinicia un servidor

Algunas órdenes, como un servidor web, no terminan. Por omisión watchexec ignora los cambios mientras la orden sigue en marcha. Con `-r` detiene el proceso y arranca uno nuevo. Este script lee un archivo al arrancar y después espera, como haría un servidor.

```sh
echo "uno" > mensaje.txt
cat > servidor.sh <<'EOF'
echo "servidor arrancado: $(cat mensaje.txt)"
exec sleep 30
EOF
watchexec -r -w mensaje.txt -- sh servidor.sh &
watcher=$!
sleep 1
echo "dos" > mensaje.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: sh servidor.sh]
servidor arrancado: uno
[Running: sh servidor.sh]
servidor arrancado: dos
[Waiting 10s for processes to exit before stopping...]
```

La última línea aparece porque el servidor seguía en marcha cuando watchexec se detuvo: le pide al proceso que termine y lo espera hasta 10 segundos.

## Espera un cambio y averigua qué archivo fue

`-p` omite la primera ejecución y espera a que algo cambie. Con `--emit-events-to=environment`, watchexec le dice a tu orden qué cambió mediante variables: `WATCHEXEC_WRITTEN_PATH` contiene los archivos que se escribieron, separados por `:`. Las rutas son relativas a la carpeta de `WATCHEXEC_COMMON_PATH`, aquí `src`. Las comillas simples importan, porque evitan que tu shell sustituya la variable antes de que watchexec ejecute la orden.

```sh
watchexec -p -w src --emit-events-to=environment -- 'echo "cambió: $WATCHEXEC_WRITTEN_PATH"' &
watcher=$!
sleep 1
echo "una línea más" >> src/leeme.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: echo "cambió: $WATCHEXEC_WRITTEN_PATH"]
cambió: leeme.txt
[Command was successful]
```

## Ignora los archivos que escribe tu orden

Si la orden escribe dentro de la carpeta vigilada, su propia salida puede volver a dispararla una y otra vez. `-i` deja fuera los archivos que coinciden con un patrón. Las comillas impiden que tu shell expanda el `*`.

```sh
watchexec -i '*.log' -- 'echo compilando; date >> build.log' &
watcher=$!
sleep 1
echo "cambio" >> build.log
sleep 1
echo "cambio" >> src/leeme.txt
sleep 1
kill $watcher; wait $watcher
```

```text
[Running: echo compilando; date >> build.log]
compilando
[Command was successful]
[Running: echo compilando; date >> build.log]
compilando
[Command was successful]
```

Hay dos ejecuciones: la del arranque y la que sigue al cambio en `leeme.txt`. Editar `build.log` no provoca ninguna. watchexec también omite lo que aparece en tu `.gitignore`, así que las carpetas de compilación suelen quedar fuera sin hacer nada.

## Problemas comunes

**Guardas y no pasa nada.** El archivo puede estar en `.gitignore` o entre las exclusiones que vienen por omisión, o su extensión no está en `-e`. La opción `--print-events` muestra los cambios que superan los filtros.

```sh
watchexec -p -w src -e sh --print-events -- echo run &
watcher=$!
sleep 1
echo '# comentario' >> src/app.sh
sleep 1
kill $watcher; wait $watcher
```

La salida nombra la ruta del archivo y el tipo de cambio. Si no aparece nada después de guardar, el cambio quedó filtrado u ocurrió fuera de la carpeta vigilada.

**Solo se repite la primera parte de una tubería o de un `&&`.** Tu shell lee `|` y `&&` antes que watchexec y deja fuera el resto. Pon la orden completa entre comillas simples: `watchexec -- 'ls src | wc -l'`.

**Se pierden los cambios hechos durante una ejecución larga.** Es el comportamiento por omisión. Usa `--on-busy-update=queue` para ejecutar una vez más cuando termine la actual, o `-r` para reiniciar enseguida.

**Desaparecen las comillas de tu orden.** watchexec une las palabras que siguen a `--` y se las pasa a una shell, así que `watchexec -- sh -c "sleep 1"` ejecuta `sh -c sleep 1` y falla con `missing operand`. Pon toda la orden entre comillas para conservar las de dentro: `watchexec -- 'sh -c "sleep 1"'`.

## Para seguir

- [Documentación de watchexec para la terminal](https://github.com/watchexec/watchexec/tree/main/crates/cli), la descripción oficial (en inglés).
- Ejecuta `man watchexec` para leer sobre filtros, señales y el resto de las opciones.
