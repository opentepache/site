// Package shell marca las líneas de un bloque de órdenes para mostrarlo como
// una terminal (specs/021-package-pages de debfactory, D7 y D8).
package shell

import (
	"fmt"
	"html/template"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

// HTML envuelve cada línea de script en un <span class="l">. Las que empiezan
// una orden llevan data-p="$ " y sus continuaciones, data-p="> "; los
// comentarios y las líneas vacías, nada. El símbolo lo pinta el CSS, así que
// el texto del bloque es exactamente script (FR-014, SC-004).
func HTML(script string) (template.HTML, error) {
	f, err := syntax.NewParser(syntax.Variant(syntax.LangBash)).Parse(strings.NewReader(script), "")
	if err != nil {
		return "", fmt.Errorf("el bloque de órdenes no es shell válido: %v", err)
	}
	lines := strings.Split(script, "\n")
	const start, inside = 1, 2
	kind := make([]int, len(lines)+2)
	for _, s := range f.Stmts {
		for l := s.Pos().Line(); l <= s.End().Line() && l < uint(len(kind)); l++ {
			if kind[l] == 0 {
				kind[l] = inside
			}
		}
		kind[s.Pos().Line()] = start
	}
	var b strings.Builder
	for i, line := range lines {
		k, text := kind[i+1], strings.TrimSpace(line)
		// El cierre de un documento incrustado queda fuera de la orden.
		if k == 0 && text != "" && !strings.HasPrefix(text, "#") {
			k = inside
		}
		switch {
		case k == start:
			b.WriteString(`<span class="l" data-p="$ ">`)
		case k == inside:
			b.WriteString(`<span class="l c" data-p="&gt; ">`)
		case text != "":
			b.WriteString(`<span class="l n">`)
		default:
			b.WriteString(`<span class="l">`)
		}
		b.WriteString(template.HTMLEscapeString(line))
		if i < len(lines)-1 {
			b.WriteByte('\n')
		}
		b.WriteString("</span>")
	}
	return template.HTML(b.String()), nil
}
