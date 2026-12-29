package render

import (
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"golang.org/x/net/html"

	"opentepache-site/internal/tutorial"
)

func tutFixture(t *testing.T) []*tutorial.Tutorial {
	t.Helper()
	page := func(title, pkgs, tested string) *fstest.MapFile {
		return &fstest.MapFile{Data: []byte("---\ntitle: " + title + "\ndescription: Una descripción de prueba que tiene el largo que pide la guía de estilo del sitio.\n" +
			"packages: [" + pkgs + "]\ntested: {" + tested + "}\nupdated: 2026-12-28\n---\n\nEntrada.\n\n## Paso\n\n```sh\nls\n```\n")}
	}
	all, err := tutorial.Load(fstest.MapFS{
		"node/en.md":    page("Use Node", "fnm", "fnm: 0.0.1"),
		"node/es.md":    page("Usa Node", "fnm", "fnm: 0.0.1"),
		"solo/es.md":    page("Solo en español", "bob, fnm", "bob: 4.3.0, fnm: 0.0.1"),
		"parcial/en.md": page("Partial", "fnm, retirado", "fnm: 0.0.1, retirado: 1.0.0"),
		"ausente/en.md": page("Gone", "retirado", "retirado: 1.0.0"),
	}, Langs)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func TestTutorials(t *testing.T) {
	m := loadFixture(t)
	var warns []string
	opt := testOpt()
	opt.Tutorials, opt.Warn = tutFixture(t), func(s string) { warns = append(warns, s) }
	out := filepath.Join(t.TempDir(), "site")
	if err := Build(m, out, opt); err != nil {
		t.Fatal(err)
	}
	has := func(file string, want ...string) {
		t.Helper()
		s := read(t, out, file)
		for _, w := range want {
			if !strings.Contains(s, w) {
				t.Errorf("%s: falta %q", file, w)
			}
		}
	}
	hasNot := func(file string, bad ...string) {
		t.Helper()
		s := read(t, out, file)
		for _, w := range bad {
			if strings.Contains(s, w) {
				t.Errorf("%s: sobra %q", file, w)
			}
		}
	}
	// Los dos idiomas: canonical y alternativas (FR-009).
	has("tutorials/node/index.html", "<h1>Use Node</h1>", `rel="canonical" href="`+m.URL+`/tutorials/node/"`,
		`hreflang="es" href="`+m.URL+`/es/tutorials/node/"`, `"@type":"TechArticle"`, "tested with 0.0.1", `<a href="/packages/fnm/">fnm</a>`)
	has("es/tutorials/node/index.html", "<h1>Usa Node</h1>", "probado con 0.0.1")
	// Solo español: no se anuncia el inglés, y en inglés aparece marcado.
	hasNot("es/tutorials/solo/index.html", `hreflang="en"`)
	has("tutorials/index.html", `<a href="/es/tutorials/solo/" lang="es" hreflang="es">Solo en español</a> <span class="when">(in Spanish)</span>`)
	has("packages/bob/index.html", `href="/es/tutorials/solo/"`)
	has("es/packages/fnm/index.html", `href="/es/tutorials/node/"`, `href="/es/tutorials/solo/"`, `href="/tutorials/parcial/" lang="en"`)
	hasNot("es/packages/buf/index.html", "h-tutorials")
	has("index.html", `<a href="/tutorials/">`)
	// Paquetes que ya no están (FR-017).
	hasNot("tutorials/parcial/index.html", "retirado")
	hasNot("tutorials/index.html", "Gone")
	if len(warns) != 3 {
		t.Errorf("avisos: %q", warns)
	}
	has("sitemap.xml", "<loc>"+m.URL+"/tutorials/</loc>", "<loc>"+m.URL+"/es/tutorials/solo/</loc>")
	hasNot("sitemap.xml", m.URL+"/tutorials/solo/", "ausente")
	has("llms.txt", "## Tutorials", "[Use Node]("+m.URL+"/tutorials/node/)")

	for _, n := range []string{"tutorials/index.html", "es/tutorials/index.html", "tutorials/node/index.html", "es/tutorials/solo/index.html"} {
		doc, err := html.Parse(strings.NewReader(read(t, out, n)))
		if err != nil {
			t.Fatal(err)
		}
		checkPage(t, n, doc, m.URL)
	}
	if got := StaleTutorials(m, opt.Tutorials); len(got) != 5 { // fnm en tres; retirado en dos
		t.Errorf("por revisar: %v", got)
	}
}

// TestTutorialsAbsent: sin tutoriales, el sitio no cambia.
func TestTutorialsAbsent(t *testing.T) {
	out := build(t, loadFixture(t))
	for _, n := range []string{"index.html", "packages/fnm/index.html", "sitemap.xml", "llms.txt"} {
		if strings.Contains(strings.ToLower(read(t, out, n)), "tutorials/") {
			t.Errorf("%s menciona los tutoriales", n)
		}
	}
}

func TestTutorialInstall(t *testing.T) {
	m := loadFixture(t)
	p := findPackage(m, "fnm")
	p.InstallOwn = nil
	if cmd, own := tutInstall(m, []tutPkg{{P: p}}); own || cmd != "sudo apt install fnm" {
		t.Errorf("sin versión de la distribución: %q %v", cmd, own)
	}
	q := findPackage(m, "bob")
	q.InstallOwn = append(q.InstallOwn, q.InstallOwn...)
	if len(q.InstallOwn) == 0 {
		t.Skip("el fixture no trae install_own")
	}
	cmd, own := tutInstall(m, []tutPkg{{P: p}, {P: q}})
	if !own || !strings.HasSuffix(cmd, `-t "$suite-`+m.Repo.OwnSuffix+`" fnm bob`) || !strings.Contains(cmd, "debfactory.sources") {
		t.Errorf("con versión de la distribución: %q %v", cmd, own)
	}
}
