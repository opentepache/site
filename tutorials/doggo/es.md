---
title: Consulta registros DNS con doggo
description: Busca direcciones, servidores de correo y registros inversos, pregunta a un servidor concreto o cifrado y usa las respuestas en tus scripts.
packages: [doggo]
tested: {doggo: 1.5.0}
updated: 2026-12-30
---
DNS es el servicio que convierte un nombre como `example.com` en el dato que un programa necesita: una dirección IP, el servidor de correo de un dominio o una línea de texto que demuestra quién es su dueño. doggo hace esas preguntas desde la terminal y muestra las respuestas en una tabla. Sirve cuando publicas un sitio, configuras el correo o quieres saber por qué un nombre no resuelve.

Casi todos los ejemplos consultan un pequeño servidor DNS que corre en tu propio equipo, de modo que obtienes las mismas respuestas que aquí. La sección de servidores públicos envía a esas empresas el nombre que preguntas.

## Arranca un servidor de práctica

Sin más indicaciones, doggo pregunta a los servidores DNS configurados en tu sistema. Para practicar usarás dnsmasq, que se instala con APT, en el puerto 5353. Conoce unos cuantos nombres bajo `lab.example.com` que no existen en ningún otro sitio.

```sh
sudo apt-get install -y dnsmasq-base jq
mkdir -p ~/dns-demo && cd ~/dns-demo
cat > zone.conf <<'EOF'
no-resolv
no-hosts
listen-address=127.0.0.1
bind-interfaces
port=5353
local=/lab.example.com/
local=/2.0.192.in-addr.arpa/
local-ttl=300
host-record=lab.example.com,192.0.2.10,2001:db8::10
cname=www.lab.example.com,lab.example.com
host-record=mail.lab.example.com,192.0.2.25
mx-host=lab.example.com,mail.lab.example.com,10
txt-record=lab.example.com,"v=spf1 mx -all"
EOF
/usr/sbin/dnsmasq --conf-file=zone.conf --pid-file="$PWD/dns.pid"
```

El programa `jq`, que se instala en la misma orden, lee JSON y aparece más adelante.

## Busca un nombre

Escribe el nombre y, después de `@`, el servidor al que preguntar. Si no indicas un tipo de registro, doggo pide las dos clases de dirección: `A` (IPv4) y `AAAA` (IPv6).

```sh
doggo lab.example.com @127.0.0.1:5353
```

```text
NAME              TYPE  CLASS  TTL   ADDRESS       NAMESERVER      
lab.example.com.  A     IN     300s  192.0.2.10    127.0.0.1:5353  
lab.example.com.  AAAA  IN     300s  2001:db8::10  127.0.0.1:5353  
```

`TTL` es el tiempo, en segundos, que otros pueden guardar la respuesta antes de volver a preguntar. Importa cuando cambias un registro: las respuestas antiguas pueden durar ese tiempo. `NAMESERVER` indica quién contestó.

## Pide otros tipos de registro

Agrega el tipo después del nombre. `MX` enumera los servidores de correo de un dominio, con un número de prioridad delante (el menor va primero):

```sh
doggo lab.example.com MX @127.0.0.1:5353
```

```text
NAME                   TYPE  CLASS  TTL   ADDRESS                   NAMESERVER      
lab.example.com.       MX    IN     300s  10 mail.lab.example.com.  127.0.0.1:5353  
mail.lab.example.com.  A     IN     300s  192.0.2.25                127.0.0.1:5353  
```

La segunda fila es la dirección de ese servidor de correo, que algunos servidores DNS agregan para ahorrarte una pregunta.

Los registros `TXT` guardan texto libre, como la regla SPF que dice quién puede enviar correo en nombre de un dominio. Para ir en sentido contrario, de una dirección a su nombre, usa `-x`:

```sh
doggo lab.example.com TXT @127.0.0.1:5353
doggo -x 192.0.2.10 @127.0.0.1:5353
```

```text
NAME              TYPE  CLASS  TTL   ADDRESS           NAMESERVER      
lab.example.com.  TXT   IN     300s  "v=spf1 mx -all"  127.0.0.1:5353  
NAME                      TYPE  CLASS  TTL   ADDRESS           NAMESERVER      
10.2.0.192.in-addr.arpa.  PTR   IN     300s  lab.example.com.  127.0.0.1:5353  
```

## Usa la respuesta en un script

`--short` muestra solo los valores, uno por línea. `--json` entrega todo en un formato estructurado que `jq` puede filtrar:

```sh
doggo www.lab.example.com A @127.0.0.1:5353 --short
doggo lab.example.com MX @127.0.0.1:5353 --json | jq -r '.responses[].answers[].address'
```

```text
lab.example.com.
192.0.2.10
10 mail.lab.example.com.
```

La primera orden muestra dos líneas porque `www` es un alias (`CNAME`): doggo imprime el nombre al que apunta y después la dirección.

## Pregunta a un servidor público o cifrado

Cuando un cambio no te aparece, pregunta a otro servidor y compara. Una consulta normal viaja sin cifrar. Si antepones `https://` (DNS sobre HTTPS) o `tls://` (DNS sobre TLS) al servidor, va cifrada por el camino.

```sh
doggo example.com A @9.9.9.9
doggo example.com A @https://cloudflare-dns.com/dns-query
doggo example.com A @tls://1.1.1.1
```

Las direcciones y los tiempos que veas serán distintos de estos:

```text
NAME          TYPE  CLASS  TTL   ADDRESS         NAMESERVER  
example.com.  A     IN     101s  172.66.147.243  9.9.9.9:53  
…
```

Para seguir la respuesta desde la raíz del DNS hasta el servidor dueño del nombre, agrega `--trace`. Habla directamente con esos servidores, así que la red tiene que permitirlo.

```sh
doggo example.com --trace
```

## Problemas comunes

**No hay respuesta ni error.** Un nombre que no existe, o que no tiene un registro de ese tipo, no se considera un fallo: doggo termina con estado 0. La tabla sale vacía o con una fila `SOA`, que describe el dominio y no es la respuesta que pediste. En un script, usa `--short`, que omite esa fila, y revisa la salida en vez del estado:

```sh
out=$(doggo nothing.lab.example.com @127.0.0.1:5353 --short)
echo "status $?, answer: '$out'"
```

```text
status 0, answer: ''
```

**`i/o timeout` o `connection refused`.** El servidor no contesta o un cortafuegos bloquea el puerto 53. Prueba con otro servidor o con una dirección `https://`. `--timeout` fija cuánto esperar:

```sh
doggo lab.example.com @127.0.0.1:5999 --timeout 2s || echo "status $?"
```

```text
…
status 9
```

**Los nombres cortos dan resultados inesperados.** Cuando pregunta a los servidores DNS de tu sistema, doggo completa un nombre como `www` con tus dominios de búsqueda, las terminaciones que figuran en `/etc/resolv.conf`. Escribe el nombre entero o agrega `--search=false`.

Al terminar, detén el servidor de práctica:

```sh
kill "$(cat dns.pid)"
```

## Para seguir

- [Documentación de doggo](https://doggo.mrkaran.dev/docs/), con todos los protocolos y opciones.
- `doggo --help` explica cómo guardar tus opciones preferidas en un archivo de configuración o en variables de entorno `DOGGO_`.
