---
title: Comparte una carpeta por HTTP con dufs
description: Sirve una carpeta al navegador o a curl, busca en ella, descárgala en un zip, recibe archivos y pide contraseña antes de permitir cambios.
packages: [dufs]
tested: {dufs: 0.49.0}
updated: 2026-12-30
---
A veces necesitas pasar archivos a otro equipo o a un teléfono y no quieres configurar una unidad compartida. dufs convierte una carpeta en un pequeño servidor web: desde el otro lado se abre una dirección en el navegador, o se usa `curl`, y aparecen los archivos. Funciona hasta que lo detienes.

Ten esto presente antes de arrancarlo por primera vez. Sin opciones, dufs sirve la carpeta actual en el puerto 5000 y en todas las interfaces de red, así que cualquiera que llegue a tu equipo puede leer esos archivos. No puede cambiarlos si no lo permites. Los ejemplos agregan `-b 127.0.0.1`, que solo admite conexiones desde tu propio equipo.

## Prepara una carpeta

La primera línea instala `curl`, para hablar con el servidor, y `unzip`, que se usa más adelante. Después viene una carpeta con dos archivos de ejemplo.

```sh
sudo apt-get install -y curl unzip
mkdir -p ~/dufs-demo/share/photos && cd ~/dufs-demo
echo "Meeting at 10" > share/notes.txt
echo "not a real photo" > share/photos/beach.jpg
```

## Compártela

Indica la carpeta que quieres servir. El `&` deja el servidor en segundo plano y sus mensajes van a `dufs.log`.

```sh
dufs -b 127.0.0.1 share >dufs.log 2>&1 &
sleep 1
curl -s 'http://127.0.0.1:5000/?simple'
curl -s http://127.0.0.1:5000/notes.txt
```

```text
photos/
notes.txt
Meeting at 10
```

`?simple` pide la lista de nombres en texto. En un navegador, `http://127.0.0.1:5000` muestra la misma carpeta como una página donde abres los archivos con un clic.

## Busca y descarga carpetas enteras

La búsqueda y la descarga de una carpeta en un solo archivo vienen desactivadas. Detén el servidor y arráncalo de nuevo con las dos. `kill %1` termina el programa que dejaste en segundo plano:

```sh
kill %1; wait
dufs -b 127.0.0.1 --allow-search --allow-archive share >dufs.log 2>&1 &
sleep 1
curl -s 'http://127.0.0.1:5000/?q=beach&simple'
```

```text
photos/beach.jpg
```

Agrega `?zip` a la dirección de una carpeta para recibirla comprimida. `unzip -Z1` enumera lo que llegó:

```sh
curl -s -o photos.zip 'http://127.0.0.1:5000/photos?zip'
unzip -Z1 photos.zip
```

```text
beach.jpg
```

## Recibe archivos

`--allow-upload` permite que las visitas agreguen archivos y carpetas, desde la página del navegador o con `curl -T`. Aquí `-w` imprime el código de estado de la respuesta; 201 significa creado.

```sh
kill %1; wait
dufs -b 127.0.0.1 --allow-upload share >dufs.log 2>&1 &
sleep 1
echo "from the other side" > report.txt
curl -s -w '%{http_code}\n' -T report.txt http://127.0.0.1:5000/inbox/report.txt
cat share/inbox/report.txt
```

```text
201
from the other side
```

La carpeta `inbox` no existía y dufs la creó. Subir un archivo no permite reemplazar uno que ya está:

```sh
curl -s -w ' %{http_code}\n' -T report.txt http://127.0.0.1:5000/notes.txt
```

```text
Forbidden: delete is disabled 403
```

Para borrar hace falta `--allow-delete`, y para reemplazar, esa opción junto con `--allow-upload`. La opción `-A` lo permite todo de una vez. Con cualquiera de las dos, una visita puede destruir archivos sin confirmación y sin papelera de donde recuperarlos.

## Pide una contraseña

Una regla de acceso tiene la forma `usuario:contraseña@/ruta:rw`, donde `rw` significa leer y escribir. La regla `@/` deja leer a cualquiera sin contraseña. Las reglas van en un archivo de configuración, para que la contraseña no aparezca en la lista de procesos. Esta se genera al azar:

```sh
kill %1; wait
PASS=$(od -An -N12 -tx1 /dev/urandom | tr -d ' \n')
cat > dufs.yaml <<EOF
serve-path: share
bind: 127.0.0.1
allow-upload: true
auth:
  - "ana:$PASS@/:rw"
  - "@/"
EOF
chmod 600 dufs.yaml
dufs -c dufs.yaml >dufs.log 2>&1 &
sleep 1
```

`chmod 600` deja el archivo legible solo para ti. Ahora una subida pide usuario y contraseña (`-u`), mientras la lectura sigue abierta:

```sh
curl -s -o /dev/null -w '%{http_code}\n' -T report.txt http://127.0.0.1:5000/second.txt
curl -s -w '%{http_code}\n' -u "ana:$PASS" -T report.txt http://127.0.0.1:5000/second.txt
curl -s http://127.0.0.1:5000/second.txt
```

```text
401
201
from the other side
```

Quita la línea `@/` si también para leer debe pedirse la contraseña.

## Ábrelo a tu red

Para llegar al servidor desde otro dispositivo, quita `-b` (o la línea `bind`) y usa la dirección de tu equipo. Hazlo en una red de confianza. HTTP sin más no va cifrado, así que otros en el camino pueden ver los archivos. Para una conexión cifrada, entrega un certificado y su clave con `--tls-cert` y `--tls-key`.

## Problemas comunes

**`Address in use`.** Otro programa, quizá un dufs anterior, ocupa el puerto. Elige otro con `-p`:

```sh
dufs -b 127.0.0.1 share || echo "status $?"
```

```text
Error: Failed to bind `127.0.0.1:5000`

Caused by:
    Address in use (os error 98)
status 1
```

**La búsqueda muestra toda la carpeta.** Sin `--allow-search`, dufs ignora `?q=` y devuelve la lista normal.

**403 al subir o borrar.** Ese permiso está desactivado. La respuesta dice cuál, por ejemplo `upload is disabled`.

Al terminar, detén el servidor:

```sh
kill %1
```

## Para seguir

- [README de dufs](https://github.com/sigoden/dufs), con las reglas de acceso, la API HTTP y WebDAV.
- `dufs --help` enumera las opciones, entre ellas `--hidden` para que algunos archivos no salgan en la lista y `--log-file` para guardar el registro.
