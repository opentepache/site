package shell

import (
	"html"
	"regexp"
	"strings"
	"testing"
)

var (
	tag    = regexp.MustCompile(`<[^>]*>`)
	prompt = regexp.MustCompile(`(?m)<span class="l[ cn]*"(?: data-p="([^"]*)")?>`)
)

// TestHTML (FR-014): `$` solo donde empieza una orden y `>` en lo que la
// continúa; el texto que se copia es el original.
func TestHTML(t *testing.T) {
	for _, c := range []struct{ name, script, want string }{
		{"dos órdenes", "cd x\nls", "$$"},
		{"documento incrustado", "cat > a <<'EOF'\n# no es un comentario\n\nb: <c>\nEOF\nls", "$>>>>$"},
		{"continuación", "curl \\\n  -s x\n\n# nota\nls", "$>..$"},
		{"comillas de varias líneas", "awk '\nls\n' f", "$>>"},
		{"bucle", "for i in 1 2; do\n  echo $i\ndone", "$>>"},
		{"una", "sudo apt install yq", "$"},
	} {
		out, err := HTML(c.script)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		var got strings.Builder
		for _, m := range prompt.FindAllStringSubmatch(string(out), -1) {
			p := strings.TrimSpace(html.UnescapeString(m[1]))
			if p == "" {
				p = "."
			}
			got.WriteString(p)
		}
		if got.String() != c.want {
			t.Errorf("%s: marcas %q, se esperaba %q", c.name, got.String(), c.want)
		}
		if text := html.UnescapeString(tag.ReplaceAllString(string(out), "")); text != c.script {
			t.Errorf("%s: el texto cambió: %q", c.name, text)
		}
	}
	if _, err := HTML("echo 'sin cerrar"); err == nil {
		t.Error("un bloque que no es shell debe fallar")
	}
}
