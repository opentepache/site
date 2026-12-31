---
title: Prueba el correo que envía tu aplicación con Mailpit
description: Atrapa el correo saliente en tu equipo, léelo en el navegador, envía mensajes de prueba y revísalos desde un script sin tocar buzones reales.
packages: [mailpit]
tested: {mailpit: 1.35.1}
updated: 2026-12-30
---
Cuando desarrollas una aplicación que envía correo, necesitas ver esos mensajes sin que lleguen a personas reales. Mailpit es un servidor de correo de mentira para eso. Tu aplicación le entrega los mensajes por SMTP, el protocolo con el que se envía el correo, y Mailpit los guarda. Los lees en una página web o los pides desde un script. No los entrega a nadie a menos que lo configures.

Hay dos valores por omisión que importan. Mailpit escucha en todas las interfaces de red, sin contraseña, así que otras personas de tu red podrían leer el correo atrapado. Además consulta en GitHub cuál es la última versión de Mailpit. La orden de abajo cambia las dos cosas.

## Arranca Mailpit

La primera línea instala `curl` y `jq`, para consultar a Mailpit, y Python, para una aplicación de ejemplo.

```sh
sudo apt-get install -y curl jq python3
mkdir -p ~/mail-demo && cd ~/mail-demo
mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 --disable-version-check >mailpit.log 2>&1 &
sleep 1
cat mailpit.log
```

`--listen` fija la dirección de la página web, `--smtp` la que recibe el correo y `--disable-version-check` apaga la consulta a GitHub. La fecha será la tuya:

```text
time="2026/12/31 02:54:37" level=info msg="[smtpd] starting on 127.0.0.1:1025 (no encryption)"
time="2026/12/31 02:54:37" level=info msg="[http] starting on 127.0.0.1:8025"
time="2026/12/31 02:54:37" level=info msg="[http] accessible via http://127.0.0.1:8025/"
```

Abre `http://127.0.0.1:8025` en un navegador y déjala abierta: los mensajes nuevos aparecen conforme llegan.

## Envía un mensaje de prueba

`mailpit sendmail` lee un mensaje desde la terminal y lo entrega al servidor que indicas con `-S`. Un mensaje son unas líneas de encabezado, una línea vacía y el texto. `-f` fija el remitente que ve el servidor.

```sh
printf 'From: app@example.com\nTo: grace@example.com\nSubject: Reset your password\n\nUse the link we sent.\n' |
  mailpit sendmail -S 127.0.0.1:1025 -f app@example.com grace@example.com
```

Si sale bien, no imprime nada.

## Conecta tu aplicación

En la configuración de tu aplicación usa el servidor `127.0.0.1` y el puerto `1025`, sin usuario, contraseña ni cifrado. Este pequeño programa de Python hace ese papel y envía un mensaje con texto, HTML y un archivo adjunto:

```sh
cat > send.py <<'EOF'
import smtplib
from email.message import EmailMessage

msg = EmailMessage()
msg["From"] = "shop@example.com"
msg["To"] = "ada@example.com"
msg["Subject"] = "Your order 1042"
msg.set_content("Your order 1042 is on its way.\n")
msg.add_alternative("<p>Your order <b>1042</b> is on its way.</p>", subtype="html")
msg.add_attachment(b"total,12.50\n", maintype="text", subtype="csv", filename="invoice.csv")

with smtplib.SMTP("127.0.0.1", 1025) as smtp:
    smtp.send_message(msg)
EOF
python3 send.py
```

En la página web, abre el pedido para ver las versiones en HTML y en texto, los encabezados y el adjunto.

## Revisa los mensajes desde un script

La página web usa una interfaz HTTP que también puedes llamar tú. Esto enumera destinatario, asunto y número de adjuntos, del más nuevo al más antiguo:

```sh
curl -s http://127.0.0.1:8025/api/v1/messages |
  jq -r '.messages[] | "\(.To[0].Address) | \(.Subject) | \(.Attachments)"'
```

```text
ada@example.com | Your order 1042 | 1
grace@example.com | Reset your password | 0
```

Para encontrar un mensaje, búscalo. `to:` y `subject:` acotan el resultado, y todos los términos deben coincidir:

```sh
curl -sG http://127.0.0.1:8025/api/v1/search --data-urlencode 'query=to:grace@example.com subject:password' |
  jq .messages_count
```

```text
1
```

El mismo texto de búsqueda sirve en el cuadro de la página web. `latest` representa el mensaje más reciente, útil en una prueba automática:

```sh
curl -s http://127.0.0.1:8025/api/v1/message/latest | jq -r .Text
```

```text
Your order 1042 is on its way.

```

## Conserva o borra el correo

Arrancado como arriba, Mailpit olvida todo al detenerse. `--database` indica un archivo que conserva los mensajes. Detenlo, arráncalo de nuevo con un archivo y envía otra vez el pedido:

```sh
kill %1; wait
mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 --disable-version-check --database mail.db >mailpit.log 2>&1 &
sleep 1
python3 send.py
curl -s http://127.0.0.1:8025/api/v1/messages | jq .total
```

```text
1
```

Antes de una nueva ronda de pruebas puedes vaciar el buzón. Esto borra todos los mensajes guardados y no se puede deshacer:

```sh
curl -s -X DELETE http://127.0.0.1:8025/api/v1/messages
echo
curl -s http://127.0.0.1:8025/api/v1/messages | jq .total
```

```text
ok
0
```

## Problemas comunes

**`address already in use`.** Otro Mailpit u otro programa ocupa el puerto. Detenlo o elige otros números en `--listen` y `--smtp`.

```sh
mailpit --listen 127.0.0.1:8025 --smtp 127.0.0.1:1025 --disable-version-check || echo "status $?"
```

```text
…
status 1
```

**La aplicación no puede conectarse.** Con `127.0.0.1`, Mailpit solo admite programas del mismo equipo. Si tu aplicación corre en un contenedor o en otro equipo, arranca Mailpit con `--smtp 0.0.0.0:1025`, que recibe correo por todas las interfaces de red, y dale a la aplicación la dirección de tu equipo. Hazlo solo en una red de confianza y deja `--listen` como está, para que nadie más pueda leer los mensajes.

**Desaparecen los mensajes antiguos.** Mailpit guarda 500 por omisión. Cambia el límite con `--max`.

Al terminar, detén el servidor:

```sh
kill %1
```

## Para seguir

- [Documentación de Mailpit](https://mailpit.axllent.org/docs/), incluidos el reenvío y la autenticación.
- [Filtros de búsqueda](https://mailpit.axllent.org/docs/usage/search-filters/), con fechas, etiquetas y adjuntos.
- `mailpit --help` enumera todas las opciones; la mayoría también se pueden fijar con variables de entorno que empiezan por `MP_`.
