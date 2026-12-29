---
title: Check Protocol Buffers files with buf
description: Lint and format your .proto files, catch changes that break existing clients before you commit them, and generate Go code from them.
packages: [buf]
tested: {buf: 1.76.0}
updated: 2026-12-28
---
Protocol Buffers describe the messages that programs send each other in `.proto` files. A careless change there, such as giving a field another type, can break programs that are already running. buf checks those files for style and for incompatible changes, formats them and runs the code generators.

This guide is for people who maintain `.proto` files. Everything happens on your machine; no account is needed. One section uses Git, and the last one generates Go code.

## Set up a sample module

Install Git and the Go code generator with APT. The `sudo` is there because APT changes the system:

```sh
sudo apt-get install -y git protoc-gen-go
```

Create a folder with a configuration file and a `.proto` file that has some problems on purpose:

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

`buf.yaml` sits at the root of the project. `modules` says where the `.proto` files are, `STANDARD` is the recommended set of style rules, and `FILE` is the strictest level of compatibility checks: it also protects the generated code, file by file.

## Find style problems

Run this from the folder that holds `buf.yaml`:

```sh
buf lint
```

```text
proto/shop/v1/order.proto:6:9:Message name "order" should be PascalCase, such as "Order".
proto/shop/v1/order.proto:7:10:Field name "orderID" should be lower_snake_case, such as "order_id".
proto/shop/v1/order.proto:12:3:Enum value name "PAID" should be prefixed with "STATUS_".
proto/shop/v1/order.proto:12:3:Enum zero value name "PAID" should be suffixed with "_UNSPECIFIED".
```

Each line gives the file, the line, the column and what to change. The command returns an error status when there are problems, so a continuous integration (CI) job fails. Fix the names and check again:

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

This time there is no output, which means everything passes. `buf config ls-lint-rules` lists the rules and what each one checks.

## Format the files

`format -d` shows, as a diff, what would change. The first lines of the answer name the file and are cut here:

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

Once you agree, `-w` rewrites the files:

```sh
buf format -w
```

## Catch changes that break clients

buf compares your files with an earlier version, here the `main` branch of Git. Save the current state, then change the type of a field:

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

A program built with the old definition expects a 32-bit number, so buf reports it. Undo the change and add a new field instead, with a number that was never used:

```sh
git restore proto
sed -i 's/int32 quantity = 2;/int32 quantity = 2;\n  string note = 3;/' proto/shop/v1/order.proto
buf breaking --against '.git#branch=main' && echo "compatible"
```

```text
compatible
```

## Generate Go code

`buf.gen.yaml` says which generators to run and where to write. `local` is a program installed on your machine, here the `protoc-gen-go` you installed above. `paths=source_relative` keeps the same folders as your `.proto` files. You do not need `protoc`: buf reads the files itself.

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

`buf generate` overwrites the files it generated before, so do not edit them by hand. To compile them, your Go module also needs `google.golang.org/protobuf`.

A plugin can also be `remote`: it runs on the Buf Schema Registry, an online service, and your definitions are sent there.

## Common problems

**Lint complains about the directory.** The folders of a file must match its package: `shop.v1` goes in `shop/v1`. With the file directly in `proto`, the message is:

```text
proto/order.proto:2:1:Files with package "shop.v1" must be within a directory "shop/v1" relative to root but were in directory ".".
```

Move the file, or check that `path` in `buf.yaml` points to the folder where the package folders start.

**`executable file not found in $PATH` when generating.** The plugin named in `buf.gen.yaml` is not installed or is misspelled. `command -v protoc-gen-go` tells you whether your shell finds it.

**`couldn't find remote ref` in `buf breaking`.** The branch you gave in `--against` does not exist in that repository, or has no commits yet. `git branch` shows the names.

**`imported file does not exist`.** Imports are written from the module folder, not from the file that imports: here `import "shop/v1/order.proto";`.

## Next steps

- [buf documentation](https://buf.build/docs/), with every rule and option.
- [Source code and release notes](https://github.com/bufbuild/buf).
