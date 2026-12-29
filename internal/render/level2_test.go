package render

import (
	"strings"
	"testing"
)

// TestLevel2Page (FR-012, research D13): la página de un paquete de nivel 2
// muestra la versión de cada suite y cómo bajar el código fuente. El modelo
// es testdata/site/level2.json (la verificación contra los índices la hace
// debfactory al exportar).
func TestLevel2Page(t *testing.T) {
	m := loadFixture(t, "level2.json")
	m.Derivatives = nil // las derivadas, en TestDerivatives
	page := read(t, build(t, m), "packages/tepache-hello/index.html")
	for _, want := range []string{
		`(bookworm)</span> <code>1.0.0-0~tepache1&#43;deb12</code></th><td class="yes">`, // html/template escapa "+"
		`(trixie)</span> <code>1.0.0-0~tepache1&#43;deb13</code></th>`,
		`<code id="cmd-source"><span class="l" data-p="$ ">apt-get source tepache-hello</span></code>`,
		`<h2 id="h-source">source code</h2>`, "<code>1.0.0-0~tepache1+…</code>",
		`<code id="cmd-install"><span class="l" data-p="$ ">sudo apt install tepache-hello</span></code>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("falta %q en la página de tepache-hello", want)
		}
	}
	if strings.Contains(read(t, build(t, m), "packages/bob/index.html"), "cmd-source") {
		t.Error("un paquete de nivel 1 no muestra código fuente")
	}
}
