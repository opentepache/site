package render

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"

	"opentepache-site/internal/model"
)

// TestCategoryPages (specs/015-site-catalog de debfactory, US2): una página
// por categoría con paquetes, en los dos idiomas, con su SEO, en el sitemap
// con la publicación más reciente de sus paquetes, y enlazada desde el
// catálogo, las filas y la ficha de cada paquete.
func TestCategoryPages(t *testing.T) {
	m := loadFixture(t)
	m.Packages[0].Versions[0].Published = "2026-12-01" // aqua: programming
	out := build(t, m)
	if got := strings.Join(m.CategoryIDs(), ","); got != "shell,editors,programming" {
		t.Fatalf("categorías del fixture = %s", got)
	}
	for _, lang := range []string{"", "es/"} {
		for _, c := range m.CategoryIDs() {
			n := lang + "packages/category/" + c + "/index.html"
			page := read(t, out, n)
			for _, p := range m.Packages {
				in := strings.Contains(page, `<a href="/`+lang+`packages/`+p.Name+`/">`+p.Name+`</a>`)
				if want := contains(p.Categories, c); in != want {
					t.Errorf("%s: %s aparece = %v", n, p.Name, in)
				}
			}
			for _, want := range []string{
				`<link rel="canonical" href="https://apt.opentepache.org/` + lang + `packages/category/` + c + `/">`,
				`"@type":"CollectionPage"`, `"@type":"ItemList"`, `"@type":"BreadcrumbList"`,
				`"item":"https://apt.opentepache.org/` + lang + `packages/","name":`,
				`"item":"https://apt.opentepache.org/` + lang + `packages/category/` + c + `/","name":`, `"position":3}`,
				`<span aria-current="page">`,
			} {
				if !strings.Contains(page, want) {
					t.Errorf("%s: falta %q", n, want)
				}
			}
			d := regexp.MustCompile(`<meta name="description" content="([^"]*)">`).FindStringSubmatch(page)
			if d == nil || utf8.RuneCountInString(d[1]) > 170 {
				t.Errorf("%s: meta descripción ausente o larga: %v", n, d)
			}
		}
		for _, c := range model.Categories {
			if _, err := os.Stat(filepath.Join(out, lang+"packages/category/"+c)); (err == nil) != contains(m.CategoryIDs(), c) {
				t.Errorf("%spackages/category/%s: existe = %v", lang, c, err == nil)
			}
		}
	}
	if p := read(t, out, "packages/category/programming/index.html"); !strings.Contains(p, "<title>Programming tools for Debian and Ubuntu (.deb) | OpenTepache</title>") ||
		!strings.Contains(p, `<h1 id="h-category">Programming tools</h1>`) {
		t.Error("packages/category/programming: título o h1 sin el nombre traducido")
	}
	if p := read(t, out, "es/packages/category/programming/index.html"); !strings.Contains(p, "<title>Herramientas de programación para Debian y Ubuntu (.deb) | OpenTepache</title>") {
		t.Error("es/packages/category/programming: título sin el nombre en español")
	}
	sm := read(t, out, "sitemap.xml")
	for c, d := range map[string]string{"programming": "2026-12-01", "editors": "2026-11-13"} {
		if !strings.Contains(sm, "<loc>https://apt.opentepache.org/packages/category/"+c+"/</loc>\n    <lastmod>"+d+"</lastmod>") {
			t.Errorf("sitemap: %s sin lastmod %s", c, d)
		}
	}
	cat := read(t, out, "packages/index.html")
	if !strings.Contains(cat, `<a href="/packages/category/programming/">Programming tools</a> <span class="when">3</span>`) {
		t.Error("el catálogo no tiene el índice de categorías con su número de paquetes")
	}
	if !strings.Contains(cat, `<a href="category/shell/">Shell &amp; prompt</a>`) {
		t.Error("la fila de fnm no enlaza a sus categorías")
	}
	if !strings.Contains(read(t, out, "es/packages/fnm/index.html"), `<a href="/es/packages/category/shell/">Shell y línea de órdenes</a>, <a href="/es/packages/category/programming/">`) {
		t.Error("la ficha de fnm no enlaza a sus categorías en orden")
	}
	llms := read(t, out, "llms.txt")
	for _, want := range []string{"Categories: Shell & prompt, Programming tools.", "## Categories",
		"- [Programming tools](https://apt.opentepache.org/packages/category/programming/): 3 packages."} {
		if !strings.Contains(llms, want) {
			t.Errorf("llms.txt: falta %q", want)
		}
	}
}

// TestCategoryUnknown: una categoría que esta versión no conoce se muestra
// con su identificador, con un aviso, y el sitio se genera igual.
func TestCategoryUnknown(t *testing.T) {
	m := loadFixture(t)
	m.Packages[1].Categories = []string{"editors", "games"}
	var warns []string
	opt := testOpt()
	opt.Warn = func(s string) { warns = append(warns, s) }
	out := filepath.Join(t.TempDir(), "site")
	if err := Build(m, out, opt); err != nil {
		t.Fatal(err)
	}
	if p := read(t, out, "packages/category/games/index.html"); !strings.Contains(p, `<h1 id="h-category">games</h1>`) {
		t.Error("la categoría desconocida no se muestra con su identificador")
	}
	if len(warns) != 1 || !strings.Contains(warns[0], `"games"`) {
		t.Errorf("avisos = %q", warns)
	}
}

// TestCategoryBudget: una categoría con 150 paquetes sigue bajo el límite.
func TestCategoryBudget(t *testing.T) {
	m := bigFixture(t, 150)
	for i := range m.Packages {
		m.Packages[i].Categories = []string{"tui", "programming"}
	}
	out := build(t, m)
	for _, n := range []string{"packages/category/tui/index.html", "es/packages/category/tui/index.html"} {
		if size := len(read(t, out, n)) + len(styleCSS) + len(scriptJS); size >= MaxPageBytes {
			t.Errorf("%s pesa %d bytes con CSS y JS", n, size)
		}
	}
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
