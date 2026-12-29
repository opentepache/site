---
title: Envía peticiones HTTP desde la terminal con xh
description: Prueba una API web con xh. Revisa la petición, envía JSON, comprueba el estado y conserva cabeceras, contra un servidor de práctica local.
packages: [xh]
tested: {xh: 0.26.3}
updated: 2026-12-28
---
Al trabajar con una API web hay que mandarle peticiones y leer lo que responde: saber si una dirección contesta, ver qué cabeceras devuelve o crear un registro con unos pocos campos. xh permite hacerlo con una orden corta, sin escribir a mano el JSON ni las cabeceras.

Esta guía es para quien desarrolla o administra sistemas y prueba APIs desde la terminal. Los ejemplos hablan con un servidor pequeño que corre en tu propio equipo, así que nada sale de él. El servidor está escrito en Python, que se instala con APT en el primer bloque.

## Levanta un servidor de práctica

Este bloque crea una carpeta, escribe un servidor con una lista de dos usuarios y lo deja corriendo en segundo plano en el puerto 8000:

```sh
sudo apt-get install -y python3
mkdir -p ~/xh-demo && cd ~/xh-demo
cat > server.py <<'EOF'
import json
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from urllib.parse import parse_qs, urlsplit

USERS = [{"name": "Ada", "role": "admin"}, {"name": "Grace", "role": "dev"}]


class Demo(BaseHTTPRequestHandler):
    def reply(self, status, data, headers={}):
        body = (json.dumps(data, indent=4) + "\n").encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        for name, value in headers.items():
            self.send_header(name, value)
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        url = urlsplit(self.path)
        role = parse_qs(url.query).get("role")
        if url.path == "/users":
            self.reply(200, [u for u in USERS if not role or u["role"] in role])
        elif url.path == "/people":
            self.reply(301, {}, {"Location": "/users"})
        else:
            self.reply(404, {"error": "not found"})

    def do_POST(self):
        data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
        self.reply(201, {"received": data, "team": self.headers.get("X-Team")})

    def log_message(self, *args):
        pass


ThreadingHTTPServer(("127.0.0.1", 8000), Demo).serve_forever()
EOF
python3 server.py &
sleep 1
```

Dos opciones se repiten en casi todos los ejemplos. `-I` (`--ignore-stdin`) le dice a xh que no lea la entrada estándar, algo importante cuando la orden corre dentro de un script. `-b` muestra solo el cuerpo de la respuesta. Sin `-b`, en una terminal xh muestra además el estado y las cabeceras, y colorea la salida.

## Revisa la petición antes de enviarla

`--offline` arma la petición y la imprime sin mandar nada. Sirve para confirmar qué entendió xh. Primero va la dirección; después, `nombre==valor` agrega un parámetro a la consulta, y xh se encarga de codificarlo.

```sh
xh -I --offline example.com/search q=='zapatos rojos' page==2
```

```text
GET /search?q=zapatos+rojos&page=2 HTTP/1.1
Accept-Encoding: gzip, deflate, br, zstd
User-Agent: xh/0.26.3
Connection: keep-alive
Accept: */*
Host: example.com
```

Si vas a pasarle la petición a alguien que usa curl, `--curl` imprime la orden equivalente:

```sh
xh -I --curl https://api.example.com/items name=pen price:=2
```

```text
curl https://api.example.com/items -H 'content-type: application/json' -H 'accept: application/json, */*;q=0.5' -d '{"name":"pen","price":2}'
```

## Pide datos

Una petición sin datos es un GET. Una dirección que empieza con `:` apunta a tu equipo, de modo que `:8000/users` equivale a `http://localhost:8000/users`.

```sh
xh -I -b :8000/users role==dev
```

```text
[
    {
        "name": "Grace",
        "role": "dev"
    }
]
```

Con `-h` ves solo la línea de estado y las cabeceras. La fecha será la tuya:

```sh
xh -I -h :8000/users
```

```text
HTTP/1.0 200 OK
Server: BaseHTTP/0.6 Python/3.13.5
Date: Tue, 29 Dec 2026 04:44:08 GMT
Content-Type: application/json
Content-Length: 123
```

## Envía JSON

Cuando agregas datos, xh manda un POST con cuerpo JSON. El separador decide qué es cada elemento: `nombre=valor` es un campo de texto, `nombre:=valor` es un valor JSON tal cual (un número, `true`, una lista) y `Nombre:valor` es una cabecera.

```sh
xh -I -b :8000/users name=Linus role=dev active:=true X-Team:core
```

```text
{
    "received": {
        "name": "Linus",
        "role": "dev",
        "active": true
    },
    "team": "core"
}
```

Para un cuerpo más grande, escríbelo en un archivo y pásalo con `@`:

```sh
echo '{"name": "Margaret", "role": "admin"}' > new.json
xh -I -b :8000/users @new.json
```

```text
{
    "received": {
        "name": "Margaret",
        "role": "admin"
    },
    "team": null
}
```

## Usa el resultado en un script

xh termina con estado de error cuando el servidor responde con un error: 4 para un código 4xx y 5 para un 5xx. Un script puede fiarse de eso sin leer el texto.

```sh
xh -I -b :8000/missing
echo "estado $?"
```

```text
xh: warning: HTTP 404 Not Found
{
    "error": "not found"
}
estado 4
```

Una redirección que no se sigue también cuenta, con estado 3. Agrega `--follow` para ir a la dirección nueva:

```sh
xh -I -b --follow :8000/people
```

```text
[
    {
        "name": "Ada",
        "role": "admin"
    },
    {
        "name": "Grace",
        "role": "dev"
    }
]
```

## Conserva cabeceras entre peticiones

Una sesión guarda en un archivo las cabeceras propias, las credenciales y las cookies, y las vuelve a enviar. Aquí la cabecera se escribe solo en la primera petición y la segunda la lleva igual. El `./` hace que xh use un archivo de esta carpeta.

```sh
xh -I -b --session=./session.json :8000/users role==admin X-Team:core
xh -I -b --session=./session.json :8000/users name=Alan
```

```text
[
    {
        "name": "Ada",
        "role": "admin"
    }
]
{
    "received": {
        "name": "Alan"
    },
    "team": "core"
}
```

El archivo de sesión es texto sin cifrar. Si guarda un token o una contraseña, no lo compartas ni lo subas a un repositorio.

## Guarda una respuesta en un archivo

`-d` descarga el cuerpo en lugar de imprimirlo y `-o` pone el nombre del archivo. Si ya existe uno con ese nombre, lo reemplaza sin preguntar.

```sh
xh -I -d -o users.json :8000/users
```

Mientras trabaja, xh muestra las cabeceras, el tamaño y la velocidad. `-d` además sigue las redirecciones.

Al terminar, detén el servidor de práctica:

```sh
kill %1
```

## Problemas comunes

**En un script o en cron, xh se queja del cuerpo de la petición.** Fuera de una terminal, xh toma como cuerpo lo que llegue por la entrada estándar, y no puede combinarlo con elementos `nombre=valor`. Agrega `-I`:

```sh
echo '{}' | xh --offline example.com name=Ada || echo "estado $?"
```

```text
xh: error: Request body (from stdin) and request data (key=value) cannot be mixed. Pass --ignore-stdin to ignore standard input.
estado 1
```

**Un sitio seguro responde con un error o una redirección.** Una dirección sin esquema usa `http://`. Escribe `https://` delante o agrega `--https`.

**`:=` falla con un error al leer el JSON.** Lo que sigue a `:=` tiene que ser JSON válido, y la shell no debe tocar sus comillas. Pon el valor entre comillas simples; `--print=B` muestra solo el cuerpo que se enviaría:

```sh
xh -I --offline --print=B example.com tags:='["a","b"]'
```

```text
{"tags":["a","b"]}
```

## Para seguir

- [README de xh](https://github.com/ducaale/xh), en inglés, con todos los tipos de elementos y más ejemplos.
- [Documentación de HTTPie sobre JSON anidado](https://httpie.io/docs/cli/nested-json), para cuerpos con objetos dentro de otros; xh usa la misma sintaxis.
- `xh help` imprime la descripción completa de cada opción.
