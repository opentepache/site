package render

import (
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestDerivatives (specs/015-site-catalog de debfactory, US3, SC-005): las
// derivadas de la configuración se nombran en la portada, la guía, la página
// de cada paquete en su suite y el JSON-LD; nunca donde el paquete no está.
func TestDerivatives(t *testing.T) {
	m := loadFixture(t)
	if len(m.Derivatives) != 2 || m.Derivatives[0].Label != "Linux Mint 22" || m.Derivatives[0].Suite != "noble" {
		t.Fatalf("derivadas del fixture = %+v", m.Derivatives)
	}
	// aqua deja de estar en noble: no puede nombrar Linux Mint.
	cur := &m.Packages[0].Versions[0]
	cur.Suites = slices.DeleteFunc(slices.Clone(cur.Suites), func(s string) bool { return s == "noble" })
	out := build(t, m)

	for _, lang := range []string{"", "es/"} {
		home := read(t, out, lang+"index.html")
		for _, want := range []string{"Linux Mint 22 → Ubuntu 24.04 <span class=\"when\">(noble)</span>", "LMDE 7 → Debian 13 <span class=\"when\">(trixie)</span>"} {
			if !strings.Contains(home, want) {
				t.Errorf("%sindex.html: falta %q", lang, want)
			}
		}
		guide := read(t, out, lang+"guide/index.html")
		if !strings.Contains(guide, `<tr><th scope="row">Linux Mint 22</th><td>Ubuntu 24.04</td><td><code>noble</code></td></tr>`) {
			t.Errorf("%sguide: falta la tabla derivada → suite", lang)
		}
		bob := read(t, out, lang+"packages/bob/index.html")
		if !regexp.MustCompile(`\(noble\)</span><span class="except">[^<]* Linux Mint 22</span></th>`).MatchString(bob) {
			t.Errorf("%spackages/bob: la fila de noble no nombra Linux Mint 22", lang)
		}
		if !strings.Contains(bob, `"operatingSystem":"Debian 13, Debian 14 (testing), Debian sid, Ubuntu 24.04, Ubuntu 26.04, Linux Mint 22, LMDE 7"`) {
			t.Errorf("%spackages/bob: operatingSystem sin las derivadas", lang)
		}
		aqua := read(t, out, lang+"packages/aqua/index.html")
		if strings.Contains(aqua, "Linux Mint 22") || strings.Contains(aqua, "Linux Mint and") || strings.Contains(aqua, "Linux Mint y") {
			t.Errorf("%spackages/aqua: nombra Linux Mint sin estar en noble", lang)
		}
		if !strings.Contains(aqua, "LMDE 7") {
			t.Errorf("%spackages/aqua: no nombra LMDE 7, que usa trixie", lang)
		}
	}
	// Una meta descripción solo suma las derivadas si queda en 170
	// caracteres o menos.
	desc := regexp.MustCompile(`<meta name="description" content="([^"]*)">`)
	filepath.WalkDir(out, func(path string, d os.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(path, ".html") {
			return err
		}
		b, _ := os.ReadFile(path)
		if d := desc.FindSubmatch(b); d != nil && (strings.Contains(string(d[1]), "Also for") || strings.Contains(string(d[1]), "También para")) &&
			utf8.RuneCountInString(html.UnescapeString(string(d[1]))) > 170 {
			t.Errorf("%s: descripción larga: %s", path, d[1])
		}
		if strings.Contains(string(b), "Kali") {
			t.Errorf("%s: nombra Kali", path)
		}
		return nil
	})
	if !strings.Contains(read(t, out, "es/packages/bob/index.html"), "También para Linux Mint y LMDE.") {
		t.Error("es/packages/bob: la meta descripción no nombra las derivadas")
	}
	llms := read(t, out, "llms.txt")
	if !strings.Contains(llms, "## Derivatives") || !strings.Contains(llms, "| Linux Mint 22 | Ubuntu 24.04 | `noble` |") {
		t.Error("llms.txt sin la sección de derivadas")
	}
	if strings.Contains(llms, "Kali") {
		t.Error("llms.txt nombra Kali")
	}
}

// TestDerivativesAbsent: sin derivadas en el modelo, nada las nombra.
func TestDerivativesAbsent(t *testing.T) {
	m := loadFixture(t)
	m.Derivatives = nil
	out := build(t, m)
	for _, n := range []string{"index.html", "es/guide/index.html", "packages/bob/index.html", "llms.txt"} {
		if p := read(t, out, n); strings.Contains(p, "LMDE 7") || strings.Contains(p, "## Derivatives") || strings.Contains(p, `id="h-derived"`) {
			t.Errorf("%s nombra derivadas sin tenerlas", n)
		}
	}
}
