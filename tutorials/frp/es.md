---
title: Llega a un servicio detrás de NAT con frp
description: Publica un servidor web local a través de tu propio servidor frp, por puerto o por dominio, mantenlo privado con una clave y comprueba su estado.
packages: [frp]
tested: {frp: 0.73.0}
updated: 2026-12-30
---
Un equipo que está detrás del router de casa o del cortafuegos de una empresa normalmente no puede recibir conexiones desde fuera. frp lo resuelve con dos programas. `frps` corre en un servidor al que se puede llegar y `frpc` corre junto al servicio que quieres publicar. Es `frpc` quien abre la conexión hacia fuera, y las visitas entran por `frps`.

Esta guía es para quien tiene un servidor propio y quiere llegar a una página, una API u otro servicio TCP que está en una segunda máquina. Para probar sin riesgo, aquí los dos programas corren en el mismo equipo y solo escuchan en `127.0.0.1`, así que no queda nada expuesto. El paquete no configura ningún servicio de systemd: cada programa lo arrancas tú.

## Prepara un servicio y dos archivos de configuración

El primer bloque instala Python, que aquí solo sirve como servidor web de ejemplo en el puerto 8000. El token es una contraseña que comparten servidor y cliente; este se genera al azar.

```sh
sudo apt-get install -y python3
mkdir -p ~/frp-demo/site && cd ~/frp-demo
echo "hello from behind the router" > site/index.html
python3 -m http.server 8000 --bind 127.0.0.1 --directory site >web.log 2>&1 &
TOKEN=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
```

El archivo del servidor dice dónde esperar a los clientes (`bindPort`), qué puerto atiende sitios web por dominio (`vhostHTTPPort`) y dónde mostrar su estado (`webServer`):

```sh
cat > frps.toml <<EOF
bindAddr = "127.0.0.1"
bindPort = 7000
auth.token = "$TOKEN"
vhostHTTPPort = 8080
log.disablePrintColor = true

webServer.addr = "127.0.0.1"
webServer.port = 7500
webServer.user = "admin"
webServer.password = "$TOKEN"
EOF
```

El archivo del cliente indica dónde está el servidor y qué se publica. Cada bloque `[[proxies]]` es un servicio. Este lleva el puerto 6000 del servidor al puerto 8000 del cliente. Aquí `webServer` sirve para consultar después al cliente en marcha. Los dos archivos guardan el token, así que `chmod 600` los deja legibles solo para ti.

```sh
cat > frpc.toml <<EOF
serverAddr = "127.0.0.1"
serverPort = 7000
auth.token = "$TOKEN"
log.disablePrintColor = true
webServer.addr = "127.0.0.1"
webServer.port = 7400

[[proxies]]
name = "web"
type = "tcp"
localPort = 8000
remotePort = 6000
EOF
chmod 600 frps.toml frpc.toml
```

## Arranca el servidor y el cliente

`verify` lee un archivo y avisa de los errores sin arrancar nada. `-c` indica el archivo.

```sh
frps verify -c frps.toml
frpc verify -c frpc.toml
```

```text
frps: the configuration file frps.toml syntax is ok
frpc: the configuration file frpc.toml syntax is ok
```

Arranca los dos en segundo plano y pide la página por el puerto 6000, que es de `frps`:

```sh
frps -c frps.toml >frps.log 2>&1 &
sleep 1
frpc -c frpc.toml >frpc.log 2>&1 &
sleep 2
curl -s http://127.0.0.1:6000
```

```text
hello from behind the router
```

## Publica un sitio web por nombre de dominio

Con `type = "http"`, varios sitios comparten un puerto y `frps` elige el que corresponde según el dominio que pidió la visita. Agrega un segundo servicio y recarga el cliente sin detenerlo:

```sh
cat >> frpc.toml <<EOF

[[proxies]]
name = "site"
type = "http"
localPort = 8000
customDomains = ["app.example.com"]
EOF
frpc reload -c frpc.toml
sleep 1
curl -s -H 'Host: app.example.com' http://127.0.0.1:8080
```

```text
reload success
hello from behind the router
```

En un servidor real, apunta el registro DNS de tu dominio hacia él. Aquí `-H` lo imita enviando el nombre de dominio en la petición.

## Mira qué está funcionando

```sh
frpc status -c frpc.toml
```

```text
Proxy Status...

TCP
Name  Status   LocalAddr       Plugin  RemoteAddr      Error  
web   running  127.0.0.1:8000          127.0.0.1:6000         

HTTP
Name  Status   LocalAddr       Plugin  RemoteAddr            Error  
site  running  127.0.0.1:8000          app.example.com:8080         
```

El servidor ofrece información parecida en una página web en `http://127.0.0.1:7500`, con el usuario y la contraseña de `frps.toml`.

## Comparte un servicio sin abrir un puerto público

Un servicio `stcp` no tiene puerto en el servidor. Solo llega a él un segundo `frpc`, llamado visitante, que conozca la misma clave secreta. Es adecuado para paneles de administración y SSH.

```sh
SECRET=$(od -An -N16 -tx1 /dev/urandom | tr -d ' \n')
cat >> frpc.toml <<EOF

[[proxies]]
name = "private-web"
type = "stcp"
secretKey = "$SECRET"
localPort = 8000
EOF
frpc reload -c frpc.toml
cat > visitor.toml <<EOF
serverAddr = "127.0.0.1"
serverPort = 7000
auth.token = "$TOKEN"
log.disablePrintColor = true

[[visitors]]
name = "my-laptop"
type = "stcp"
serverName = "private-web"
secretKey = "$SECRET"
bindAddr = "127.0.0.1"
bindPort = 9000
EOF
chmod 600 visitor.toml
frpc -c visitor.toml >visitor.log 2>&1 &
sleep 2
curl -s http://127.0.0.1:9000
```

```text
reload success
hello from behind the router
```

En la máquina visitante, el puerto 9000 se comporta ahora como el servicio privado.

## Pásalo a un servidor real

Copia `frps.toml` a la máquina pública, pon `bindAddr = "0.0.0.0"` y escribe la dirección del servidor en `serverAddr`. A partir de ahí, los puertos publicados con `tcp` aceptan conexiones de cualquiera: publica solo lo que tenga su propia protección y usa un token largo y mantenlo en secreto. En el cortafuegos, abre `bindPort` y los puertos que publiques, y ninguno más.

## Problemas comunes

**El cliente se detiene enseguida.** Si el token no coincide con el del servidor, `frpc` lo dice y termina. Copia el mismo `auth.token` en los dos archivos.

```sh
sed 's/^auth.token.*/auth.token = "wrong"/; /^webServer/d' frpc.toml > bad.toml
frpc -c bad.toml || echo "status $?"
```

```text
…
login to the server failed: token in login doesn't match token from configuration. With loginFailExit enabled, no additional retries will be attempted
status 1
```

**`open ./frpc.ini: no such file or directory`.** Sin `-c`, `frpc` busca ese archivo en la carpeta actual. Indica tu archivo TOML.

**Un servicio muestra `port already used`.** Otro servicio publicado ya usa ese `remotePort`. Si el mensaje es `port unavailable`, lo ocupa un programa ajeno a frp. Elige un puerto distinto.

**La petición no devuelve nada.** frp está en marcha, pero el servicio local no. Compruébalo primero en la máquina cliente; en ese caso `frpc.log` muestra `connect to local service … connection refused`.

Al terminar, detén todo lo que arrancaste:

```sh
kill %1 %2 %3 %4
```

## Para seguir

- [Documentación de frp](https://gofrp.org/en/docs/), con todos los tipos de servicio y las opciones del servidor.
- [Autenticación en frp](https://gofrp.org/en/docs/features/common/authentication/), para alternativas al token compartido.
- En `/usr/share/doc/frp/examples/` hay un archivo mínimo para cada programa.
