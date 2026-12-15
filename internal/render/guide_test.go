package render

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestGuide: la guía paso a paso en los dos idiomas, con un ancla por paso,
// su HowTo en el JSON-LD, en el menú y en el sitemap; "guide" no puede ser un
// paquete.
func TestGuide(t *testing.T) {
	m := loadFixture(t, "level2.json")
	out := build(t, m)
	for _, n := range []string{"guide/index.html", "es/guide/index.html"} {
		page := read(t, out, n)
		for _, s := range GuideSteps {
			if !strings.Contains(page, `<section class="section" id="`+s+`"`) || !strings.Contains(page, `href="#`+s+`"`) {
				t.Errorf("%s: falta el paso %s o su enlace en el índice", n, s)
			}
		}
		ld := regexp.MustCompile(`(?s)<script type="application/ld\+json">(.*?)</script>`).FindStringSubmatch(page)
		var v struct {
			Graph []struct {
				Type string `json:"@type"`
				Step []any  `json:"step"`
			} `json:"@graph"`
		}
		if ld == nil || json.Unmarshal([]byte(ld[1]), &v) != nil {
			t.Fatalf("%s: JSON-LD inválido", n)
		}
		howto := false
		for _, g := range v.Graph {
			if g.Type == "HowTo" && len(g.Step) == len(GuideSteps) {
				howto = true
			}
		}
		if !howto {
			t.Errorf("%s: falta el HowTo con %d pasos", n, len(GuideSteps))
		}
		// Los paquetes de nivel 2 se listan en el paso del código fuente.
		if !strings.Contains(page, `<a href="`+strings.TrimSuffix("/"+strings.TrimSuffix(n, "guide/index.html"), "/")+`/packages/tepache-hello/">tepache-hello</a>`) {
			t.Errorf("%s: falta tepache-hello entre los que se compilan desde el fuente", n)
		}
	}
	es := read(t, out, "es/guide/index.html")
	for _, want := range []string{
		"<title>Guía: instalar y mantener paquetes de OpenTepache en Debian y Ubuntu</title>",
		`<link rel="canonical" href="https://apt.opentepache.org/es/guide/">`,
		`<meta property="og:image:alt" content="OpenTepache: repositorio APT`,
		"apt-get source tepache-hello",
	} {
		if !strings.Contains(es, want) {
			t.Errorf("falta %q en es/guide", want)
		}
	}
	if !strings.Contains(read(t, out, "index.html"), `<a href="/guide/">guide</a>`) {
		t.Error("la portada no enlaza la guía en el menú")
	}
	if sm := read(t, out, "sitemap.xml"); !strings.Contains(sm, "<loc>https://apt.opentepache.org/guide/</loc>") ||
		!strings.Contains(sm, "<loc>https://apt.opentepache.org/es/guide/</loc>") {
		t.Error("la guía falta en el sitemap")
	}

	m.Packages[0].Name = "guide"
	if err := Build(m, filepath.Join(t.TempDir(), "s"), testOpt()); err == nil {
		t.Error(`un paquete llamado "guide" pisaría la guía`)
	}
}
