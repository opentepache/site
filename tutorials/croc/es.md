---
title: Envía archivos entre dos equipos con croc
description: Envía archivos, carpetas y texto de un equipo a otro con croc, con un código de un solo uso y cifrado de extremo a extremo.
packages: [croc]
tested: {croc: 11.7.5}
updated: 2026-12-28
---
croc pasa archivos de un equipo a otro, aunque los dos estén detrás de un router doméstico. Quien envía recibe un código, quien recibe lo escribe, y los datos viajan cifrados de extremo a extremo. No necesitas cuenta.

Por omisión, los dos equipos se encuentran en un relay público del proyecto croc, un servidor que hace pasar los datos cifrados de un lado a otro. A partir de 128 MiB, croc puede conectarlos directamente o a través de los servidores públicos de Tailscale, otra empresa. Además, al arrancar busca un aviso del proyecto y, como mucho una vez al día, consulta si hay una versión más reciente. La práctica de más abajo desactiva la consulta de versión y usa un relay en tu propio equipo, con lo que tampoco busca el aviso.

## La versión corta, con dos equipos

Con croc instalado en ambos, ejecuta esto en el equipo que tiene el archivo. Muestra un código formado por palabras y se queda esperando:

```sh norun
croc send report.txt
```

En el otro equipo, desde la carpeta donde quieres el archivo, entrégale ese código:

```sh norun
CROC_SECRET=code-shown-by-the-sender croc
```

El código va en la variable `CROC_SECRET` y no después de `croc`, porque lo que escribes tras el nombre de un programa lo pueden ver otros usuarios del equipo. También puedes ejecutar `croc` solo y escribir el código cuando lo pida. Compártelo por un medio de confianza: quien lo tenga puede recibir el archivo.

## Prepara una práctica

Para probar lo demás en un solo equipo, estas órdenes arrancan un relay en segundo plano y fijan el mismo código para los dos lados. `CROC_RELAY` y `CROC_RELAY6` indican a croc ese relay, y `RELAY_PID` permite detenerlo después.

```sh
mkdir -p ~/croc-demo/outbox ~/croc-demo/inbox && cd ~/croc-demo
echo "hello from the sender" > outbox/report.txt
export CROC_NO_UPDATE_CHECK=1
export CROC_RELAY=localhost:9009 CROC_RELAY6=""
export CROC_SECRET=demo-$(head -c 6 /dev/urandom | od -An -tx1 | tr -d ' \n')
croc relay > relay.log 2>&1 &
RELAY_PID=$!
sleep 2
```

## Envía un archivo

El emisor queda en segundo plano y escribe en `send.log`; el receptor corre en primer plano. `--yes` acepta el archivo sin preguntar y `--out` indica la carpeta de destino. `wait $!` espera a que termine el emisor.

```sh
croc send outbox/report.txt > send.log 2>&1 &
sleep 3
croc --yes --out inbox
wait $!
cat inbox/report.txt
```

```text
…
Receiving 'report.txt' (22 B)
…
hello from the sender
```

Con dos equipos, quita `--yes` para ver el nombre y el tamaño antes de aceptar.

## Decide qué pasa con los archivos que ya existen

Cuando el destino ya tiene un archivo distinto con ese nombre, croc pregunta antes de tocarlo, incluso con `--yes`. La pregunta dice `Resume`, y si respondes `y` reemplaza el archivo. `--rename` conserva los dos:

```sh
echo "second version" > outbox/report.txt
croc send outbox/report.txt > send.log 2>&1 &
sleep 3
croc --yes --rename --out inbox
wait $!
find inbox -type f | sort
```

```text
…
Receiving 'report.txt' as 'report (1).txt'
…
inbox/report (1).txt
inbox/report.txt
```

`--overwrite` reemplaza el anterior, cuyo contenido se pierde:

```sh
croc send outbox/report.txt > send.log 2>&1 &
sleep 3
croc --yes --overwrite --out inbox
wait $!
cat inbox/report.txt
```

```text
…
second version
```

## Envía carpetas, texto y la salida de una orden

Indica una carpeta y croc envía todo lo que contiene:

```sh
mkdir outbox/photos
echo "one" > outbox/photos/a.txt
echo "two" > outbox/photos/b.txt
croc send outbox/photos > send.log 2>&1 &
sleep 3
croc --yes --out inbox
wait $!
find inbox/photos -type f | sort
```

```text
…
inbox/photos/a.txt
inbox/photos/b.txt
```

Para un mensaje corto, como una dirección o una orden, usa `--text`. Aparece en la pantalla de quien recibe:

```sh
croc send --text "meet at five" > send.log 2>&1 &
sleep 3
croc --yes
wait $!
```

```text
…
meet at five
```

croc también envía lo que le llega por una tubería. Al recibir, `--stdout` lo escribe en la salida en lugar de un archivo, para que puedas redirigirlo:

```sh
echo "status: all good" | croc send > send.log 2>&1 &
sleep 3
(cd inbox && croc --yes --stdout > piped.txt)
wait $!
cat inbox/piped.txt
```

```text
…
status: all good
```

## Usa tu propio relay

Para que las transferencias no pasen por servidores ajenos, ejecuta `croc relay` en un servidor al que lleguen los dos equipos, con los puertos TCP 9009 a 9013 abiertos. Pon una contraseña, porque la que trae de fábrica es pública. Aquí se lee de un archivo que creas con el mismo contenido en cada máquina:

```sh norun
# On the server
CROC_PASS="$(cat ~/relay-password)" croc relay

# On both computers
export CROC_RELAY=relay.example.com:9009
export CROC_PASS="$(cat ~/relay-password)"

# On the computer that sends
croc send --transport relay report.txt
```

`--transport relay` hace que los datos pasen por tu relay sin importar su tamaño. Sin esa opción, los archivos grandes aún pueden ir por Tailscale. La pantalla del emisor muestra la contraseña del relay dentro de la orden que sugiere, así que no compartas una captura.

El relay solo hace pasar datos cifrados, pero ve las direcciones de quienes se conectan.

## Problemas comunes

**No deja recibir con el código escrito después de `croc`.** La pantalla del emisor sugiere una orden con el código al final, una forma que las versiones de Linux y macOS rechazan. Los paréntesis y `unset` permiten probarlo sin tocar la variable de práctica:

```sh
(unset CROC_SECRET; croc demo-code-1234)
```

```text
For security, croc does not accept receive codes on the UNIX
command line because they can appear in the process list.
…
```

Usa `CROC_SECRET`, y agrega `--relay` con la dirección si tienes un relay propio.

**`code is too short`.** Un código elegido por ti necesita al menos seis caracteres. Uno largo y aleatorio es más difícil de adivinar. `< /dev/null` le da a la orden una entrada vacía; agrégalo en scripts, donde `croc send` puede leer las líneas que siguen:

```sh
CROC_SECRET=abc croc send outbox/report.txt < /dev/null
```

```text
code is too short (must be at least 6 characters)
```

**El receptor busca al emisor y termina con error.** Comprueba que el emisor siga en marcha, que el código sea idéntico y que los dos usen el mismo relay y la misma contraseña.

Cuando termines de practicar, detén el relay:

```sh
kill $RELAY_PID
```

## Para seguir

- [Documentación de croc](https://github.com/schollz/croc#readme), con envíos desde el navegador, subidas almacenadas y terminales compartidas.
- [Notas de las versiones](https://github.com/schollz/croc/releases).
