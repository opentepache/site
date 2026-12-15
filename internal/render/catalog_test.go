package render

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// TestCatalogPage (specs/015-site-catalog de debfactory, US1): /packages/ en
// los dos idiomas, con cada paquete una vez, su SEO y en el sitemap; la
// portada deja el ItemList al catálogo y el menú lleva a él.
func TestCatalogPage(t *testing.T) {
	m := loadFixture(t)
	out := build(t, m)
	for _, lang := range []string{"", "es/"} {
		n := lang + "packages/index.html"
		page := read(t, out, n)
		for _, p := range m.Packages {
			if c := strings.Count(page, `<a href="/`+lang+`packages/`+p.Name+`/">`+p.Name+`</a>`); c != 1 {
				t.Errorf("%s: %s aparece %d veces", n, p.Name, c)
			}
		}
		for _, want := range []string{
			`<link rel="canonical" href="https://apt.opentepache.org/` + lang + `packages/">`,
			`hreflang="es"`, `hreflang="en"`,
			`"@type":"CollectionPage"`, `"@type":"ItemList"`, `"@type":"BreadcrumbList"`,
			`"numberOfItems":4`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: falta %q", n, want)
			}
		}
		d := regexp.MustCompile(`<meta name="description" content="([^"]*)">`).FindStringSubmatch(page)
		if d == nil || utf8.RuneCountInString(d[1]) > 170 {
			t.Errorf("%s: meta descripción ausente o larga: %v", n, d)
		}
		home := read(t, out, lang+"index.html")
		if strings.Contains(home, `"@type":"ItemList"`) {
			t.Errorf("%sindex.html: el ItemList es del catálogo, no de la portada", lang)
		}
		if !strings.Contains(home, `href="/`+lang+`packages/"`) {
			t.Errorf("%sindex.html: no enlaza al catálogo", lang)
		}
	}
	if sm := read(t, out, "sitemap.xml"); !strings.Contains(sm, "<loc>https://apt.opentepache.org/packages/</loc>\n    <lastmod>"+m.Updated+"</lastmod>") {
		t.Error("el catálogo falta en el sitemap o sin lastmod = updated")
	}
	if !strings.Contains(read(t, out, "guide/index.html"), `<nav class="nav" aria-label="Site">`) ||
		!regexp.MustCompile(`<nav class="nav"[^>]*>(?s:.*?)<a href="/packages/">`).MatchString(read(t, out, "guide/index.html")) {
		t.Error(`el menú "packages" no lleva a /packages/`)
	}
}

// TestSearchMarkup (US1): el buscador viene oculto (lo muestra site.js) con
// su etiqueta y su región viva, y cada fila tiene nombre, resumen, versión y
// disponibilidad, sin fecha ni arquitecturas.
func TestSearchMarkup(t *testing.T) {
	m := loadFixture(t)
	out := build(t, m)
	for _, n := range []string{"index.html", "es/index.html", "packages/index.html", "es/packages/index.html"} {
		page := read(t, out, n)
		for _, want := range []string{
			`<form class="search" role="search" hidden`, `<label for="q">`, `<input id="q" type="search"`,
			`aria-live="polite"`,
		} {
			if !strings.Contains(page, want) {
				t.Errorf("%s: falta %q", n, want)
			}
		}
		rows := regexp.MustCompile(`(?s)<tr data-q="[^"]*">.*?</tr>`).FindAllString(page, -1)
		if len(rows) != len(m.Packages) {
			t.Fatalf("%s: %d filas, se esperaban %d", n, len(rows), len(m.Packages))
		}
		for _, r := range rows {
			if strings.Contains(r, `<time`) || strings.Contains(r, `class="arch"`) {
				t.Errorf("%s: la fila lleva fecha o arquitecturas: %s", n, r)
			}
			if !strings.Contains(r, `class="summary"`) || !strings.Contains(r, `class="ver"`) {
				t.Errorf("%s: la fila no tiene resumen o versión: %s", n, r)
			}
		}
	}
	// Sin traducción, el resumen en inglés va marcado como tal y el texto de
	// búsqueda de la página en español lo incluye normalizado.
	es := read(t, out, "es/index.html")
	if !strings.Contains(es, `<span class="summary" lang="en">version manager for Neovim</span>`) {
		t.Error("el resumen sin traducir de bob debe ir con lang=en en la fila")
	}
}

// TestSearchText: lo que el buscador compara se normaliza como en site.js
// (sin diacríticos, en minúsculas).
func TestSearchText(t *testing.T) {
	for in, want := range map[string]string{
		"Edición ÑANDÚ Über": "edicion nandu uber",
		"GIT y CI":           "git y ci",
	} {
		if got := normalize(in); got != want {
			t.Errorf("normalize(%q) = %q, se esperaba %q", in, got, want)
		}
	}
}
