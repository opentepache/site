---
title: Call gRPC services from the terminal with grpcurl
description: Explore a gRPC server with grpcurl. List services, describe messages, call methods with JSON and read error codes, with a practice server.
packages: [grpcurl]
tested: {grpcurl: 1.9.4}
updated: 2026-12-28
---
gRPC is a way for programs to call each other over the network. Its messages travel in a binary format, so curl is of little use to try a service by hand. grpcurl does it: you write the request as JSON and it prints the answer as JSON.

This guide is for people who build or operate gRPC services. The examples use a small server on your own machine that manages a list of books. It is written in Python, and the first block installs what it needs with APT.

## Start a practice server

The `.proto` file describes the service: its methods and the shape of each message. `protoc` turns it into Python code:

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

The server has two methods: `GetBook` returns one book and `ListBooks` sends several, one after another (a stream). It also turns on reflection, a standard gRPC service that lets a client ask what the server offers:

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

## Find out what a server offers

`-plaintext` connects without TLS, which is right for a server on your own machine. `list` shows the services, and `list` followed by a service shows its methods:

```sh
grpcurl -plaintext 127.0.0.1:50051 list
grpcurl -plaintext 127.0.0.1:50051 list library.v1.Library
```

```text
library.v1.Library
library.v1.Library.GetBook
library.v1.Library.ListBooks
```

`describe` shows the definition of a service or a message, so you know which fields to send:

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

## Call a method

`-d` holds the request in JSON. After the address comes the method, as service and method joined with `/`:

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

With `-d @` the request is read from standard input, which helps when it is long or produced by another program. This call returns a stream, and grpcurl prints each message as a separate JSON object:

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

## Send headers and see the whole exchange

`-H` adds a header (gRPC calls it metadata), for example a token or a request identifier. `-v` shows what is sent and received:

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

To keep a token out of your command history, put it in an environment variable and add `-expand-headers`; then `-H 'authorization: Bearer ${TOKEN}'`, in single quotes, is expanded by grpcurl.

## Handle errors in a script

When the server rejects a call, grpcurl prints the gRPC code and message. `-max-time` limits the seconds the whole call may take, so that a script does not hang.

```sh
grpcurl -plaintext -max-time 5 -d '{"id": "9"}' 127.0.0.1:50051 library.v1.Library/GetBook
echo "status $?"
```

```text
ERROR:
  Code: NotFound
  Message: no book with that id
status 69
```

The exit status is 64 plus the gRPC code. NotFound is code 5, so the status is 69.

## Work without reflection

Many servers have reflection turned off. In that case give grpcurl the `.proto` file with `-proto`. Listing from the file does not even contact a server:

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

If the file imports others from another folder, add one `-import-path` for the folder of your file and another for the folder of the imported ones, as in `-import-path . -import-path common`.

## Common problems

**The connection fails with a TLS error.** By default grpcurl uses TLS. Against a server without it, add `-plaintext`:

```sh
grpcurl 127.0.0.1:50051 list || echo "status $?"
```

```text
Failed to dial target host "127.0.0.1:50051": tls: first record does not look like a TLS handshake
status 1
```

**The request has an unknown field.** The JSON must use the field names of the message. Check them with `describe`:

```sh
grpcurl -plaintext -d '{"isbn": "9"}' 127.0.0.1:50051 library.v1.Library/GetBook || echo "status $?"
```

```text
Error invoking method "library.v1.Library/GetBook": error getting request data: message type library.v1.GetBookRequest has no known field named isbn
status 1
```

**`list` fails but calls should work.** The server probably has no reflection. Use `-proto`, as shown above.

When you finish, stop the practice server:

```sh
kill %1
```

## Next steps

- [grpcurl README](https://github.com/fullstorydev/grpcurl), with TLS, streaming from the client and descriptor sets.
- [gRPC status codes](https://grpc.io/docs/guides/status-codes/), what each code means.
