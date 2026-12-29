---
title: Revisa archivos de Protocol Buffers con buf
description: Valida y da formato a tus archivos .proto, detecta cambios que rompen a los clientes antes de confirmarlos y genera código Go a partir de ellos.
packages: [buf]
tested: {buf: 1.76.0}
updated: 2026-12-28
---
Protocol Buffers describe en archivos `.proto` los mensajes que unos programas envían a otros. Un cambio hecho sin cuidado, como darle otro tipo a un campo, puede romper programas que ya están funcionando. buf revisa el estilo de esos archivos y los cambios incompatibles, les da formato y ejecuta los generadores de código.

Esta guía es para quien mantiene archivos `.proto`. Todo ocurre en tu equipo y no hace falta ninguna cuenta. Una sección usa Git y la última genera código Go.

## Prepara un módulo de ejemplo

Instala con APT Git y el generador de código Go. Hace falta `sudo` porque APT modifica el sistema:

```sh
sudo apt-get install -y git protoc-gen-go
```

Crea una carpeta con un archivo de configuración y un `.proto` que tiene algunos defectos puestos a propósito:

```sh
mkdir -p ~/buf-demo/proto/shop/v1 && cd ~/buf-demo
cat > buf.yaml <<'EOF'
version: v2
modules:
  - path: proto
lint:
  use:
    - STANDARD
breaking:
  use:
    - FILE
EOF
cat > proto/shop/v1/order.proto <<'EOF'
syntax = "proto3";
package shop.v1;

option go_package = "example.com/demo/gen/shop/v1;shopv1";

message order {
  string orderID = 1;
    int32   quantity=2;
}

enum Status {
  PAID = 0;
}
EOF
```

`buf.yaml` va en la raíz del proyecto. `modules` dice dónde están los archivos `.proto`, `STANDARD` es el conjunto recomendado de reglas de estilo y `FILE` es el nivel más estricto de compatibilidad: protege también el código generado, archivo por archivo.

## Encuentra defectos de estilo

Ejecuta la orden desde la carpeta que contiene `buf.yaml`:

```sh
buf lint
```

```text
proto/shop/v1/order.proto:6:9:Message name "order" should be PascalCase, such as "Order".
proto/shop/v1/order.proto:7:10:Field name "orderID" should be lower_snake_case, such as "order_id".
proto/shop/v1/order.proto:12:3:Enum value name "PAID" should be prefixed with "STATUS_".
proto/shop/v1/order.proto:12:3:Enum zero value name "PAID" should be suffixed with "_UNSPECIFIED".
```

Cada línea indica el archivo, la línea, la columna y qué cambiar. Cuando hay defectos, la orden termina con error, y eso hace fallar una tarea de integración continua. Corrige los nombres y vuelve a revisar:

```sh
cat > proto/shop/v1/order.proto <<'EOF'
syntax = "proto3";
package shop.v1;

option go_package = "example.com/demo/gen/shop/v1;shopv1";

message Order {
  string order_id = 1;
    int32   quantity=2;
}

enum OrderStatus {
  ORDER_STATUS_UNSPECIFIED = 0;
  ORDER_STATUS_PAID = 1;
}
EOF
buf lint
```

Esta vez no hay salida: todo pasa. `buf config ls-lint-rules` enumera las reglas y qué comprueba cada una.

## Da formato a los archivos

`format -d` muestra, como diferencia, lo que cambiaría. Las primeras líneas de la respuesta nombran el archivo y aquí se omiten:

```sh
buf format -d
```

```text
…
@@ -5,7 +5,7 @@
 
 message Order {
   string order_id = 1;
-    int32   quantity=2;
+  int32 quantity = 2;
 }
 
 enum OrderStatus {
```

Si estás de acuerdo, `-w` reescribe los archivos:

```sh
buf format -w
```

## Detecta cambios que rompen a los clientes

buf compara tus archivos con una versión anterior, en este caso la rama `main` de Git. Guarda el estado actual y luego cambia el tipo de un campo:

```sh
git init -q -b main
git add .
git -c user.name=ana -c user.email=ana@example.com commit -qm "first version"
sed -i 's/int32 quantity/int64 quantity/' proto/shop/v1/order.proto
buf breaking --against '.git#branch=main'
```

```text
proto/shop/v1/order.proto:8:3:Field "2" with name "quantity" on message "Order" changed type from "int32" to "int64".
```

Un programa compilado con la definición anterior espera un número de 32 bits, y por eso buf lo señala. Deshaz el cambio y agrega en su lugar un campo nuevo, con un número que nunca se haya usado:

```sh
git restore proto
sed -i 's/int32 quantity = 2;/int32 quantity = 2;\n  string note = 3;/' proto/shop/v1/order.proto
buf breaking --against '.git#branch=main' && echo "compatible"
```

```text
compatible
```

## Genera código Go

`buf.gen.yaml` dice qué generadores ejecutar y dónde escribir. `local` es un programa instalado en tu equipo, aquí el `protoc-gen-go` que instalaste antes. `paths=source_relative` conserva las mismas carpetas que tus `.proto`. No necesitas `protoc`: buf lee los archivos por su cuenta.

```sh
cat > buf.gen.yaml <<'EOF'
version: v2
plugins:
  - local: protoc-gen-go
    out: gen
    opt: paths=source_relative
EOF
buf generate
find gen -type f
grep -A3 '^type Order struct' gen/shop/v1/order.pb.go
```

```text
gen/shop/v1/order.pb.go
type Order struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	OrderId       string                 `protobuf:"bytes,1,opt,name=order_id,json=orderId,proto3" json:"order_id,omitempty"`
	Quantity      int32                  `protobuf:"varint,2,opt,name=quantity,proto3" json:"quantity,omitempty"`
```

`buf generate` sobrescribe los archivos que generó antes, así que no los edites a mano. Para compilarlos, tu módulo de Go necesita además `google.golang.org/protobuf`.

Un generador también puede ser `remote`: se ejecuta en Buf Schema Registry, un servicio en línea, y tus definiciones se envían allí.

## Problemas comunes

**`buf lint` se queja de la carpeta.** Las carpetas de un archivo deben coincidir con su paquete: `shop.v1` va en `shop/v1`. Con el archivo directamente en `proto`, el mensaje es:

```text
proto/order.proto:2:1:Files with package "shop.v1" must be within a directory "shop/v1" relative to root but were in directory ".".
```

Mueve el archivo o comprueba que `path` en `buf.yaml` apunte a la carpeta donde empiezan las carpetas del paquete.

**`executable file not found in $PATH` al generar.** El generador que nombra `buf.gen.yaml` no está instalado o está mal escrito. `command -v protoc-gen-go` dice si tu terminal lo encuentra.

**`couldn't find remote ref` en `buf breaking`.** La rama que diste en `--against` no existe en ese repositorio o todavía no tiene commits. `git branch` muestra los nombres.

**`imported file does not exist`.** Las importaciones se escriben desde la carpeta del módulo, no desde el archivo que importa: aquí sería `import "shop/v1/order.proto";`.

## Para seguir

- [Documentación de buf](https://buf.build/docs/), con todas las reglas y opciones.
- [Código fuente y notas de cada versión](https://github.com/bufbuild/buf).
