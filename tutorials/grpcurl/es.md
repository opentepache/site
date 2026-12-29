---
title: Llama a servicios gRPC desde la terminal con grpcurl
description: Explora un servidor gRPC con grpcurl. Lista servicios, describe mensajes, llama métodos con JSON y lee códigos de error, con un servidor de práctica.
packages: [grpcurl]
tested: {grpcurl: 1.9.4}
updated: 2026-12-28
---
gRPC es una forma de que un programa llame a otro por la red. Sus mensajes viajan en un formato binario, así que curl sirve de poco para probar un servicio a mano. Para eso está grpcurl: escribes la petición en JSON y muestra la respuesta en JSON.

Esta guía es para quien desarrolla u opera servicios gRPC. Los ejemplos usan un servidor pequeño en tu equipo que maneja una lista de libros. Está escrito en Python, y el primer bloque instala con APT lo que necesita.

## Levanta un servidor de práctica

El archivo `.proto` describe el servicio: sus métodos y la forma de cada mensaje. `protoc` lo convierte en código de Python:

```sh
sudo apt-get install -y python3-grpclib python3-protobuf protoc-grpclib protobuf-compiler
mkdir -p ~/grpcurl-demo && cd ~/grpcurl-demo
cat > library.proto <<'EOF'
syntax = "proto3";

package library.v1;

service Library {
  rpc GetBook(GetBookRequest) returns (Book);
  rpc ListBooks(ListBooksRequest) returns (stream Book);
}

message GetBookRequest {
  string id = 1;
}

message ListBooksRequest {
  string author = 1;
}

message Book {
  string id = 1;
  string title = 2;
  string author = 3;
  int32 year = 4;
}
EOF
protoc --python_out=. --grpclib_python_out=. library.proto
```

El servidor tiene dos métodos: `GetBook` devuelve un libro y `ListBooks` envía varios, uno tras otro (un flujo, o stream). Además activa la reflexión (reflection), un servicio estándar de gRPC con el que un cliente pregunta qué ofrece el servidor:

```sh
cat > server.py <<'EOF'
import asyncio

from grpclib.const import Status
from grpclib.exceptions import GRPCError
from grpclib.reflection.service import ServerReflection
from grpclib.server import Server

import library_grpc
import library_pb2

BOOKS = [
    library_pb2.Book(id="1", title="Emma", author="Austen", year=1815),
    library_pb2.Book(id="2", title="Persuasion", author="Austen", year=1817),
    library_pb2.Book(id="3", title="Dracula", author="Stoker", year=1897),
]


class Library(library_grpc.LibraryBase):
    async def GetBook(self, stream):
        request = await stream.recv_message()
        for book in BOOKS:
            if book.id == request.id:
                await stream.send_message(book)
                return
        raise GRPCError(Status.NOT_FOUND, "no book with that id")

    async def ListBooks(self, stream):
        request = await stream.recv_message()
        for book in BOOKS:
            if request.author in ("", book.author):
                await stream.send_message(book)


async def main():
    server = Server(ServerReflection.extend([Library()]))
    await server.start("127.0.0.1", 50051)
    await server.wait_closed()


asyncio.run(main())
EOF
python3 server.py &
sleep 2
```

## Averigua qué ofrece un servidor

`-plaintext` conecta sin TLS, lo que corresponde a un servidor de tu propio equipo. `list` muestra los servicios, y `list` seguido de un servicio muestra sus métodos:

```sh
grpcurl -plaintext 127.0.0.1:50051 list
grpcurl -plaintext 127.0.0.1:50051 list library.v1.Library
```

```text
library.v1.Library
library.v1.Library.GetBook
library.v1.Library.ListBooks
```

`describe` muestra la definición de un servicio o de un mensaje, para saber qué campos enviar:

```sh
grpcurl -plaintext 127.0.0.1:50051 describe library.v1.Library
grpcurl -plaintext 127.0.0.1:50051 describe library.v1.Book
```

```text
library.v1.Library is a service:
service Library {
  rpc GetBook ( .library.v1.GetBookRequest ) returns ( .library.v1.Book );
  rpc ListBooks ( .library.v1.ListBooksRequest ) returns ( stream .library.v1.Book );
}
library.v1.Book is a message:
message Book {
  string id = 1;
  string title = 2;
  string author = 3;
  int32 year = 4;
}
```

## Llama a un método

`-d` lleva la petición en JSON. Después de la dirección va el método, como servicio y método unidos con `/`:

```sh
grpcurl -plaintext -d '{"id": "3"}' 127.0.0.1:50051 library.v1.Library/GetBook
```

```text
{
  "id": "3",
  "title": "Dracula",
  "author": "Stoker",
  "year": 1897
}
```

Con `-d @` la petición se lee de la entrada estándar, útil cuando es larga o la produce otro programa. Esta llamada devuelve un flujo, y grpcurl imprime cada mensaje como un objeto JSON aparte:

```sh
echo '{"author": "Austen"}' > query.json
grpcurl -plaintext -d @ 127.0.0.1:50051 library.v1.Library/ListBooks < query.json
```

```text
{
  "id": "1",
  "title": "Emma",
  "author": "Austen",
  "year": 1815
}
{
  "id": "2",
  "title": "Persuasion",
  "author": "Austen",
  "year": 1817
}
```

## Envía cabeceras y mira todo el intercambio

`-H` agrega una cabecera (gRPC las llama metadata), por ejemplo un token o un identificador de la petición. `-v` muestra lo que se envía y lo que se recibe:

```sh
grpcurl -plaintext -v -H 'x-request-id: demo' -d '{"id": "1"}' 127.0.0.1:50051 library.v1.Library/GetBook
```

```text

Resolved method descriptor:
rpc GetBook ( .library.v1.GetBookRequest ) returns ( .library.v1.Book );

Request metadata to send:
x-request-id: demo

Response headers received:
content-type: application/grpc+proto

Response contents:
{
  "id": "1",
  "title": "Emma",
  "author": "Austen",
  "year": 1815
}

Response trailers received:
(empty)
Sent 1 request and received 1 response
```

Para que un token no quede en el historial de órdenes, guárdalo en una variable de entorno y agrega `-expand-headers`; así grpcurl expande `-H 'authorization: Bearer ${TOKEN}'`, escrito entre comillas simples.

## Trata los errores en un script

Cuando el servidor rechaza una llamada, grpcurl imprime el código y el mensaje de gRPC. `-max-time` limita los segundos que puede durar la llamada entera, para que un script no se quede colgado.

```sh
grpcurl -plaintext -max-time 5 -d '{"id": "9"}' 127.0.0.1:50051 library.v1.Library/GetBook
echo "estado $?"
```

```text
ERROR:
  Code: NotFound
  Message: no book with that id
estado 69
```

El estado de salida es 64 más el código de gRPC. NotFound es el código 5, por eso el estado es 69.

## Trabaja sin reflexión

Muchos servidores tienen la reflexión apagada. En ese caso, dale a grpcurl el archivo `.proto` con `-proto`. Para listar desde el archivo ni siquiera se conecta a un servidor:

```sh
grpcurl -proto library.proto list
grpcurl -plaintext -proto library.proto -d '{"id": "2"}' 127.0.0.1:50051 library.v1.Library/GetBook
```

```text
library.v1.Library
{
  "id": "2",
  "title": "Persuasion",
  "author": "Austen",
  "year": 1817
}
```

Si el archivo importa otros de otra carpeta, agrega un `-import-path` con la carpeta de tu archivo y otro con la de los importados, como en `-import-path . -import-path common`.

## Problemas comunes

**La conexión falla con un error de TLS.** Por omisión grpcurl usa TLS. Contra un servidor que no lo usa, agrega `-plaintext`:

```sh
grpcurl 127.0.0.1:50051 list || echo "estado $?"
```

```text
Failed to dial target host "127.0.0.1:50051": tls: first record does not look like a TLS handshake
estado 1
```

**La petición tiene un campo desconocido.** El JSON debe usar los nombres de campo del mensaje. Consúltalos con `describe`:

```sh
grpcurl -plaintext -d '{"isbn": "9"}' 127.0.0.1:50051 library.v1.Library/GetBook || echo "estado $?"
```

```text
Error invoking method "library.v1.Library/GetBook": error getting request data: message type library.v1.GetBookRequest has no known field named isbn
estado 1
```

**`list` falla aunque las llamadas deberían funcionar.** Lo probable es que el servidor no tenga reflexión. Usa `-proto`, como se muestra arriba.

Al terminar, detén el servidor de práctica:

```sh
kill %1
```

## Para seguir

- [README de grpcurl](https://github.com/fullstorydev/grpcurl), en inglés, con TLS, flujos desde el cliente y conjuntos de descriptores.
- [Códigos de estado de gRPC](https://grpc.io/docs/guides/status-codes/), en inglés, con el significado de cada uno.
