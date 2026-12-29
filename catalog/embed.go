// Package catalog lleva dentro del binario los textos de cada paquete
// (specs/021-package-pages de debfactory): <paquete>.yaml, con el formato de
// contracts/catalogo.md de esa spec.
package catalog

import "embed"

//go:embed *.yaml
var FS embed.FS
