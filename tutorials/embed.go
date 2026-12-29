// Package tutorials lleva dentro del binario los textos de los tutoriales
// (specs/020-tutorials de debfactory): <id>/en.md y <id>/es.md. El formato y
// la guía de estilo están en contracts/estilo.md de esa spec.
package tutorials

import "embed"

//go:embed */*.md
var FS embed.FS
