# Atajos de opentepache-site (specs/011-site-app de debfactory, contracts/cli.md).
# La lógica vive en el binario; aquí solo se encadenan órdenes.

export GOTOOLCHAIN := "local"
export PATH := "/usr/lib/go-1.26/bin:" + env_var("PATH")

# Versión del binario local: el tag exacto o `dev`. Los releases la fijan en
# .github/workflows/release.yml.
version := `git describe --tags --exact-match 2>/dev/null | sed 's/^v//' || echo dev`

# Compila bin/opentepache-site.
bin:
    go build -trimpath -ldflags "-X opentepache-site/internal/version.Version={{version}}" -o bin/opentepache-site ./cmd/opentepache-site

# Lo que debe pasar antes de un PR: formato, vet y pruebas.
check:
    #!/bin/sh
    set -eu
    test -z "$(gofmt -l .)" || { gofmt -l .; echo "gofmt: hay archivos sin formatear"; exit 1; }
    go vet ./...
    go test ./...

# Genera el sitio del fixture del contrato en dist/site para revisarlo.
site: bin
    rm -rf dist/site
    bin/opentepache-site preview --in testdata/site/site.json --out dist/site

# Sirve dist/site en http://127.0.0.1:8080.
site-serve: site
    bin/opentepache-site serve --dir dist/site

# Prueba de paridad con el generador de debfactory (SC-004): compila debfactory
# en el commit de testdata/parity/debfactory.version (necesita red y git).
parity:
    go test -tags parity -run TestParity -count=1 ./internal/render/
