---
title: Encuentra errores en código Go con golangci-lint
description: Revisa un proyecto Go, limita el informe al código nuevo, elige los linters, calla un aviso con su motivo y deja el formato en orden.
packages: [golangci-lint]
tested: {golangci-lint: 2.16.0}
updated: 2026-12-28
---
Un programa en Go puede compilar y aun así ignorar un error, asignar un valor que nadie usa o arrastrar código que ya no se llama. Un linter lee el código fuente y señala esos lugares sin ejecutarlo. golangci-lint ejecuta muchos linters de una vez y entrega un solo informe.

Esta guía es para quien programa en Go y quiere hacer esa revisión en su propio equipo. golangci-lint necesita las herramientas de Go para leer un proyecto, y una de las secciones usa Git.

## Prepara un proyecto de ejemplo

Instala Go y Git con APT. Hace falta `sudo` porque APT modifica el sistema:

```sh
sudo apt-get install -y golang-go git
```

Crea un módulo pequeño con algunos descuidos puestos a propósito. La última línea usa `gofmt`, que viene con Go, para sangrar el archivo de la forma estándar:

```sh
mkdir -p ~/lint-demo && cd ~/lint-demo
cat > go.mod <<'EOF'
module example.com/demo

go 1.24
EOF
cat > main.go <<'EOF'
package main

import (
    "fmt"
    "os"
    "strings"
)

type config struct {
    name   string
    legacy bool
}

func load(path string) config {
    f, _ := os.Open(path)
    defer f.Close()
    name := "demo"
    name = strings.TrimSpace("  service  ")
    return config{name: name}
}

func main() {
    c := load("app.conf")
    os.Setenv("APP_NAME", c.name)
    fmt.Println(c.name)
}
EOF
gofmt -w main.go
```

## Revisa todo el proyecto

Ejecuta la orden desde la carpeta que contiene `go.mod`:

```sh
golangci-lint run
```

```text
main.go:16:15: Error return value of `f.Close` is not checked (errcheck)
	defer f.Close()
	             ^
main.go:24:11: Error return value of `os.Setenv` is not checked (errcheck)
	os.Setenv("APP_NAME", c.name)
	         ^
main.go:17:2: ineffectual assignment to name (ineffassign)
	name := "demo"
	^
main.go:11:2: field legacy is unused (unused)
	legacy bool
	^
4 issues:
* errcheck: 2
* ineffassign: 1
* unused: 1
```

Cada aviso indica el archivo, la línea, la columna y, entre paréntesis, el linter que lo encontró. Sin archivo de configuración se ejecutan cinco: `errcheck`, `govet`, `ineffassign`, `staticcheck` y `unused`. Cuando hay avisos, la orden termina con estado 1: una tarea de integración continua falla y un script puede detectarlo.

## Muestra solo lo que acabas de escribir

Un proyecto con años puede tener cientos de avisos. Puedes dejarlos para después y mirar únicamente lo que cambió desde un commit de Git. Guarda primero el estado actual y luego agrega una función:

```sh
git init -q
git add .
git -c user.name=ana -c user.email=ana@example.com commit -qm "first version"
cat >> main.go <<'EOF'

func save(path string) {
    os.Remove(path)
}
EOF
gofmt -w main.go
golangci-lint run --new-from-rev=HEAD
```

```text
main.go:29:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(path)
	         ^
main.go:28:6: func save is unused (unused)
func save(path string) {
     ^
2 issues:
* errcheck: 1
* unused: 1
```

`--new-from-rev=HEAD` deja solo los avisos de las líneas que difieren del último commit. Si trabajas en una rama, puedes darle el nombre de tu rama principal.

## Elige los linters

La configuración va en un archivo `.golangci.yml` en la raíz del proyecto. Este suma `revive`, un linter de estilo y convenciones, a los que ya venían activos:

```sh
cat > .golangci.yml <<'EOF'
version: "2"
linters:
  enable:
    - revive
EOF
golangci-lint config verify
golangci-lint run --enable-only=revive
```

```text
main.go:1:1: package-comments: should have a package comment (revive)
package main
^
1 issues:
* revive: 1
```

`config verify` compara el archivo con su esquema y no imprime nada si es válido. `--enable-only` ejecuta únicamente los linters que nombres, útil para probar uno nuevo. Con `golangci-lint linters` ves cuáles están activos y cuáles más existen.

## Calla un aviso concreto

A veces el aviso tiene razón y aun así quieres dejar el código como está. Un comentario `//nolint` al final de la línea lo silencia. Indica el linter y añade el motivo, para que quien lea después lo entienda:

```sh
sed -i 's|defer f.Close()|defer f.Close() //nolint:errcheck // read only|' main.go
golangci-lint run --enable-only=errcheck
```

```text
main.go:24:11: Error return value of `os.Setenv` is not checked (errcheck)
	os.Setenv("APP_NAME", c.name)
	         ^
main.go:29:11: Error return value of `os.Remove` is not checked (errcheck)
	os.Remove(path)
	         ^
2 issues:
* errcheck: 2
```

El aviso sobre `f.Close` desaparece y los otros dos siguen.

## Da formato a los archivos

La orden `fmt` reescribe el código con los formateadores que indica la configuración o, si no hay ninguno, con el estilo estándar de `gofmt`. Incluir `gofmt` tiene otro efecto: `run` también avisa de los archivos mal formateados. Agrégalo y crea un archivo con espacios desparejos:

```sh
cat >> .golangci.yml <<'EOF'
formatters:
  enable:
    - gofmt
EOF
printf 'package main\n\nfunc add(a, b int) int {\n\treturn a+b\n}\n' > util.go
golangci-lint fmt --diff
```

```text
diff util.go.orig util.go
--- util.go.orig
+++ util.go
@@ -1,5 +1,5 @@
 package main
 
 func add(a, b int) int {
-	return a+b
+	return a + b
 }
```

`--diff` enseña los cambios sin tocar nada. Sin esa opción, `golangci-lint fmt` sobrescribe los archivos, así que haz antes un commit de tu trabajo:

```sh
golangci-lint fmt
cat util.go
```

```text
package main

func add(a, b int) int {
	return a + b
}
```

## Problemas comunes

**Faltan avisos.** De forma predeterminada el informe muestra como máximo 3 avisos con el mismo texto y 50 por linter. Para verlos todos:

```sh
golangci-lint run --max-same-issues=0 --max-issues-per-linter=0
```

**Dice `0 issues` después de un error sobre el módulo principal.** El mensaje `directory prefix . does not contain main module` indica que no hay un `go.mod` en esa carpeta ni en las superiores, así que no se revisó nada. Entra en el proyecto o crea el módulo con `go mod init`.

**`go command required, not found`.** golangci-lint llama a `go` para cargar los paquetes. Comprueba que `go version` funcione en la misma terminal.

**`unsupported version of the configuration`.** El proyecto tiene un `.golangci.yml` escrito para la versión 1. `golangci-lint migrate` lo convierte y guarda el anterior como `.golangci.bck.yml`. Los comentarios no se conservan, así que copia los que necesites.

## Para seguir

- [Documentación de golangci-lint](https://golangci-lint.run/docs/), con todos los linters y sus ajustes.
- [Código fuente y notas de cada versión](https://github.com/golangci/golangci-lint).
