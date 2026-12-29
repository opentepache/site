---
title: Prueba la carga de un servidor web con vegeta
description: Envía peticiones a un ritmo fijo con vegeta, lee latencias y códigos de estado, busca el límite del servicio y grafica los resultados.
packages: [vegeta]
tested: {vegeta: 12.13.0}
updated: 2026-12-28
---
Antes de que un servicio reciba tráfico real conviene saber cómo responde bajo carga: cuánto tarda, si aparecen errores y cuántas peticiones por segundo atiende. vegeta las envía al ritmo que elijas y resume lo que volvió.

Esta guía es para quien desarrolla o administra sistemas. Una prueba de carga puede dejar fuera de servicio a lo que prueba, así que hazla solo contra servidores propios o con permiso. Los ejemplos usan un servidor pequeño en tu equipo, escrito en Python, que se instala con APT en el primer bloque.

## Levanta un servidor de práctica

El servidor contesta `/` de inmediato, espera 0.2 segundos antes de contestar `/slow` y devuelve 404 para lo demás:

```sh
sudo apt-get install -y python3
mkdir -p ~/vegeta-demo && cd ~/vegeta-demo
cat > server.py <<'EOF'
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer


class Demo(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/slow":
            time.sleep(0.2)
        self.send_response(200 if self.path in ("/", "/slow") else 404)
        self.send_header("Content-Length", "3")
        self.end_headers()
        self.wfile.write(b"ok\n")

    def log_message(self, *args):
        pass


ThreadingHTTPServer.request_queue_size = 128
ThreadingHTTPServer(("127.0.0.1", 8000), Demo).serve_forever()
EOF
python3 server.py 2>/dev/null &
sleep 1
```

## Haz una primera prueba

`vegeta attack` envía las peticiones y `vegeta report` lee los resultados. Un destino es una línea con el método y la dirección. `-rate=50` pide 50 peticiones por segundo y `-duration=5s` indica durante cuánto tiempo. Los resultados van a un archivo en formato binario:

```sh
echo "GET http://127.0.0.1:8000/" | vegeta attack -rate=50 -duration=5s > first.bin
vegeta report first.bin
```

```text
Requests      [total, rate, throughput]         250, 50.21, 50.20
Duration      [total, attack, wait]             4.98s, 4.979s, 991.579µs
Latencies     [min, mean, 50, 90, 95, 99, max]  553.59µs, 987.703µs, 856.287µs, 1.156ms, 1.575ms, 4.763ms, 5.322ms
Bytes In      [total, mean]                     750, 3.00
Bytes Out     [total, mean]                     0, 0.00
Success       [ratio]                           100.00%
Status Codes  [code:count]                      200:250
Error Set:
```

Tus tiempos serán otros. Estas líneas son las que más importan:

| Línea | Qué dice |
| --- | --- |
| Requests | Cuántas se enviaron, el ritmo alcanzado y el rendimiento (throughput), que solo cuenta las respuestas correctas |
| Latencies | Tiempo por petición: mínimo, media, percentiles y máximo. 99 es el tiempo que no superaron 99 de cada 100 |
| Success | Parte de las respuestas con estado 2xx o 3xx |
| Status Codes | Cuántas hubo de cada código; 0 significa que no hubo respuesta |

## Prueba varias direcciones

Un archivo puede tener varios destinos, que vegeta usa por turnos. Una línea `Nombre: valor` debajo de un destino le agrega esa cabecera.

```sh
cat > targets.txt <<'EOF'
GET http://127.0.0.1:8000/
GET http://127.0.0.1:8000/slow
GET http://127.0.0.1:8000/missing
X-Test: load
EOF
vegeta attack -targets=targets.txt -rate=30 -duration=4s > mixed.bin
vegeta report mixed.bin
```

```text
Requests      [total, rate, throughput]         120, 30.25, 19.35
Duration      [total, attack, wait]             4.134s, 3.966s, 168.039ms
Latencies     [min, mean, 50, 90, 95, 99, max]  542.099µs, 67.552ms, 915.979µs, 201.034ms, 201.154ms, 201.288ms, 201.351ms
Bytes In      [total, mean]                     360, 3.00
Bytes Out     [total, mean]                     0, 0.00
Success       [ratio]                           66.67%
Status Codes  [code:count]                      200:80  404:40
Error Set:
404 Not Found
```

Un tercio de las peticiones fue a una ruta que no existe, y el informe lo dice. También muestra por qué no basta la media: ronda los 68 ms, pero ninguna petición tardó eso. La mayoría terminó en cerca de un milisegundo y las lentas tardaron 200 ms.

## Mira la distribución

El mismo archivo de resultados se puede leer otra vez sin repetir la prueba. Un histograma agrupa las peticiones por tiempo; tú eliges los límites de cada grupo:

```sh
vegeta report -type='hist[0,5ms,100ms,300ms]' mixed.bin
```

```text
Bucket           #   %       Histogram
[0s,     5ms]    80  66.67%  ##################################################
[5ms,    100ms]  0   0.00%
[100ms,  300ms]  40  33.33%  #########################
[300ms,  +Inf]   0   0.00%
```

Para un script, `-type=json` entrega el informe completo. Los tiempos están en nanosegundos, por eso aquí se dividen entre un millón:

```sh
vegeta report -type=json mixed.bin |
  python3 -c 'import json, sys; r = json.load(sys.stdin); print(r["success"], r["latencies"]["99th"] / 1e6, "ms")'
```

```text
0.6666666666666666 201.287875 ms
```

## Encuentra el límite

vegeta abre tantos trabajadores (workers), o emisores en paralelo, como necesite para sostener el ritmo. Con `-max-workers` pones un tope, que equivale a un número fijo de clientes que esperan cada respuesta. `-workers` es con cuántos empieza.

```sh
echo "GET http://127.0.0.1:8000/slow" |
  vegeta attack -rate=100 -duration=3s -max-workers=5 -workers=5 |
  vegeta report
```

```text
Requests      [total, rate, throughput]         76, 25.20, 23.63
Duration      [total, attack, wait]             3.216s, 3.016s, 200.818ms
…
Success       [ratio]                           100.00%
Status Codes  [code:count]                      200:76
…
```

Pediste 100 por segundo y salieron unas 25: cinco trabajadores ocupados 0.2 segundos cada vez no dan para más. Con `-rate=0` no hay ritmo objetivo y cada trabajador envía en cuanto recibe respuesta:

```sh
echo "GET http://127.0.0.1:8000/slow" |
  vegeta attack -rate=0 -max-workers=20 -duration=3s |
  vegeta report | grep -E 'Requests|Success'
```

Con 20 trabajadores y 0.2 segundos por respuesta, espera un ritmo cercano a 100 por segundo. Sube el número poco a poco y observa dónde crecen las latencias o aparecen errores.

## Grafica los resultados

`vegeta plot` escribe una página web con una gráfica de la latencia a lo largo del tiempo. `-title` pone el título de la página. Ábrela en un navegador:

```sh
vegeta plot -title=Demo mixed.bin > plot.html
```

Los errores salen como una serie aparte, así se ve cuándo empezaron. Al terminar, detén el servidor:

```sh
kill %1
```

## Problemas comunes

**vegeta rechaza el destino.** Cada destino necesita el método delante, como en `GET http://127.0.0.1:8000/`:

```sh
echo "127.0.0.1:8000" | vegeta attack -rate=5 -duration=1s > bad.bin || echo "estado $?"
```

```text
… bad target: 127.0.0.1:8000
estado 1
```

**Success es 0% y el único código es 0.** No llegó ninguna respuesta. `Error Set` dice por qué: nada escucha en ese puerto, el nombre no se resuelve o la respuesta tardó más que `-timeout`, que por omisión son 30 segundos. Esta prueba fuerza el último caso:

```sh
python3 server.py 2>/dev/null &
sleep 1
echo "GET http://127.0.0.1:8000/slow" |
  vegeta attack -rate=10 -duration=2s -timeout=100ms |
  vegeta report | grep -E 'Success|Status|deadline'
kill %1
```

```text
Success       [ratio]                           0.00%
Status Codes  [code:count]                      0:20
Get "http://127.0.0.1:8000/slow": context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

**El ritmo alcanzado es menor que `-rate`.** Revisa si `-max-workers` es bajo o si el que está saturado es el equipo que envía. Probar desde otro equipo evita que el generador de carga compita con el servicio.

## Para seguir

- [README de vegeta](https://github.com/tsenart/vegeta), en inglés, con todas las opciones del ataque, el formato de destinos y los tipos de informe.
- `vegeta -h` enumera las órdenes y sus opciones.
