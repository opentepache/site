---
title: Recarga un programa Go cada vez que guardas, con air
description: Recompila y reinicia un programa Go al guardar un archivo, lee los errores, pasa argumentos, guarda los ajustes y recarga el navegador.
packages: [air]
tested: {air: 1.68.0}
updated: 2026-12-28
---
Mientras escribes un servidor web en Go, cada cambio obliga a detener el programa, compilarlo de nuevo y arrancarlo. air vigila los archivos del proyecto y hace esos tres pasos cada vez que guardas.

Esta guía es para quien desarrolla programas en Go que quedan en ejecución, como los servidores web. air compila con las herramientas de Go de tu equipo, así que Go tiene que estar instalado. Es una herramienta para desarrollar, no para mantener un servicio en producción.

## Prepara un servidor de ejemplo

Instala Go con APT. Hace falta `sudo` porque APT modifica el sistema:

```sh
sudo apt-get install -y golang-go
```

Crea un servidor web pequeño. Saluda con `Hello` o con el primer argumento que reciba. La última línea sangra el archivo como es costumbre en Go:

```sh
mkdir -p ~/air-demo && cd ~/air-demo
cat > go.mod <<'EOF'
module example.com/demo

go 1.24
EOF
cat > main.go <<'EOF'
package main

import (
    "fmt"
    "log"
    "net/http"
    "os"
)

func main() {
    greeting := "Hello"
    if len(os.Args) > 1 {
        greeting = os.Args[1]
    }
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        fmt.Fprintf(w, "<html><body>%s from the demo</body></html>\n", greeting)
    })
    log.Println("listening on 127.0.0.1:8080")
    log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
EOF
gofmt -w main.go
```

## Arráncalo y cambia el código

Lo habitual es dejar `air` en marcha en una terminal, desde la carpeta del proyecto, y editar en tu editor. Se detiene con Ctrl+C. Para seguir esta guía en una sola terminal, arráncalo en segundo plano, manda sus mensajes a `air.log` y anota su número de proceso:

```sh
air > air.log 2>&1 &
AIR_PID=$!
curl -s --retry 60 --retry-delay 1 --retry-connrefused http://127.0.0.1:8080
```

```text
<html><body>Hello from the demo</body></html>
```

Bash imprime además una línea como `[1] 784` al arrancar algo en segundo plano. `curl` pide la página y reintenta hasta que el servidor responde. La primera compilación puede tardar un rato. Ahora cambia el texto, espera unos segundos y vuelve a pedirla:

```sh
sed -i 's/from the demo/from air/' main.go
sleep 6
curl -s http://127.0.0.1:8080
tail -n 4 air.log
```

```text
<html><body>Hello from air</body></html>
main.go has changed
building...
running...
2026/12/29 05:35:46 listening on 127.0.0.1:8080
```

No compilaste ni reiniciaste nada. La fecha y la hora de la última línea serán las tuyas.

## Lee los errores de compilación

Mete una errata a propósito y mira qué dice air:

```sh
sed -i 's/log.Println/log.Printn/' main.go
sleep 6
grep -A2 '^# ' air.log
curl -s http://127.0.0.1:8080
```

```text
# example.com/demo
./main.go:18:6: undefined: log.Printn
failed to build, error: exit status 1
<html><body>Hello from air</body></html>
```

El error del compilador aparece en la salida de air y la última versión que sí compiló sigue respondiendo. Corrige la errata y detén air:

```sh
sed -i 's/log.Printn/log.Println/' main.go
sleep 6
kill $AIR_PID
wait $AIR_PID
```

## Pasa argumentos a tu programa

Lo que va después de `--` es para tu programa, no para air:

```sh
air -- Howdy > air.log 2>&1 &
AIR_PID=$!
curl -s --retry 60 --retry-delay 1 --retry-connrefused http://127.0.0.1:8080
kill $AIR_PID
wait $AIR_PID
```

```text
<html><body>Howdy from air</body></html>
```

## Guarda los ajustes en un archivo

`air init` escribe un archivo `.air.toml` con los valores predeterminados. air lo lee cada vez que arranca en esa carpeta. Estas órdenes dejan ahí el argumento y agregan `txt` a las extensiones que provocan una recompilación:

```sh
air init
sed -i 's/args_bin = \[\]/args_bin = ["Howdy"]/' .air.toml
sed -i 's/include_ext = \[/include_ext = ["txt", /' .air.toml
grep -E '^ *(args_bin|cmd|exclude_dir|include_ext) =' .air.toml
```

```text
…
.air.toml file created to the current directory with the default settings
  args_bin = ["Howdy"]
  cmd = "go build -o ./tmp/main ."
  exclude_dir = ["assets", "tmp", "vendor", "testdata"]
  include_ext = ["txt", "go", "tpl", "tmpl", "html"]
```

`cmd` es la orden que compila: cámbiala si tu paquete `main` está en otro sitio, por ejemplo en `./cmd/server`. `exclude_dir` son las carpetas que air no vigila. El programa compilado queda en `tmp`, así que agrega esa carpeta a tu `.gitignore`.

## Recarga también el navegador

air puede ponerse entre el navegador y tu programa. Abres el puerto de air y la página se recarga sola después de cada compilación correcta. Activa el proxy e indica los dos puertos: el que usa tu programa y el que vas a visitar.

```sh
sed -i 's/enabled = false/enabled = true/' .air.toml
sed -i 's/app_port = 0/app_port = 8080/' .air.toml
sed -i 's/proxy_port = 0/proxy_port = 8090/' .air.toml
air > air.log 2>&1 &
AIR_PID=$!
curl -s --retry 60 --retry-delay 1 --retry-connrefused http://127.0.0.1:8090 | grep -E 'Howdy|EventSource\('
kill $AIR_PID
wait $AIR_PID
```

```text
<html><body>Howdy from air<script>(() => {
        const eventSource = new EventSource("/__air_internal/sse");
```

La respuesta del puerto 8090 es tu página más un script que espera la señal de recarga. En el navegador, visita `http://127.0.0.1:8090`. La página necesita una etiqueta `</body>`, que es donde se inserta el script.

## Problemas comunes

**`bind: address already in use`.** Otro programa ocupa el puerto; suele ser una copia anterior de tu servidor o un segundo air. `ss -ltnp` muestra qué proceso escucha en cada puerto.

**Guardas un archivo y no pasa nada.** air solo vigila las extensiones de `include_ext`: de entrada `go`, `tpl`, `tmpl` y `html`. Agrega la tuya, como se ve más arriba.

**La página no cambia al guardar.** Revisa la salida de air: si la compilación falló, sigues viendo la versión anterior.

## Para seguir

- [Documentación de air](https://github.com/air-verse/air), con todos los ajustes de `.air.toml`.
- [Notas de cada versión](https://github.com/air-verse/air/releases).
