package render

import (
	"html"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"opentepache-site/internal/catalog"
	"opentepache-site/internal/model"
)

var tags = regexp.MustCompile(`<[^>]*>`)

// TestPackageFull (specs/021-package-pages de debfactory): textos propios,
// contenido, versiones de la distribución, relacionados y ayuda.
func TestPackageFull(t *testing.T) {
	m := loadFixture(t)
	p := findPackage(m, "bob")
	p.Contents = &model.Contents{Arch: "amd64", Commands: []string{"bob"}, Completions: []string{"bash", "fish"},
		Depends: []string{"libc6"}, Download: 8300000, Installed: 21441}
	p.Distro = map[string]model.DistroVersion{"trixie": {Package: "bob-nvim", Version: "3.0"}, "noble": {Package: "bob-nvim"}}
	m.DistroChecked = map[string]string{"debian": "2026-12-28", "ubuntu": "2026-12-27"}
	opt := testOpt()
	opt.Catalog = map[string]*catalog.Entry{"bob": {Checked: "0", Related: []string{"fnm", "retirado"},
		EN: catalog.Text{About: "About <bob>", Features: []string{"Switch versions"}},
		ES: catalog.Text{Summary: "gestor de versiones", About: "Sobre bob", Features: []string{"Cambiar de versión"}}}}
	var warns []string
	opt.Warn = func(s string) { warns = append(warns, s) }
	out := filepath.Join(t.TempDir(), "site")
	if err := Build(m, out, opt); err != nil {
		t.Fatal(err)
	}
	if m.Packages[0].Summary.ES != nil && *m.Packages[0].Summary.ES == "gestor de versiones" {
		t.Error("Build modificó el modelo")
	}
	es := read(t, out, "es/packages/bob/index.html")
	for _, want := range []string{"gestor de versiones", "<p>Sobre bob</p>", "Con bob puedes:", "<li>Cambiar de versión</li>",
		"<code>bob</code>", "bash, fish", "8.3 MB de descarga, 22 MB instalado (amd64)", "<td>libc6</td>",
		"<td>3.0</td>", "<td>lo incluye</td>", `<td class="no">no lo incluye</td>`, "es el paquete bob-nvim", "consultadas el 2026-12-27",
		`<a href="/es/packages/fnm/">fnm</a>`, "/issues\"", "/releases"} {
		if !strings.Contains(es, want) {
			t.Errorf("falta %q en la página en español", want)
		}
	}
	if en := read(t, out, "packages/bob/index.html"); !strings.Contains(en, "<p>About &lt;bob&gt;</p>") {
		t.Error("falta la descripción en inglés, escapada")
	}
	if n := strings.Count(strings.Join(warns, "\n"), "retirado"); n != 1 {
		t.Errorf("avisos por el relacionado que falta: %d", n)
	}
	// Sin datos nuevos, la página se genera sin esas secciones.
	old := read(t, build(t, loadFixture(t)), "es/packages/bob/index.html")
	for _, no := range []string{"h-contents", "h-related", "En la distribución", "Con bob puedes"} {
		if strings.Contains(old, no) {
			t.Errorf("sobra %q sin los datos nuevos", no)
		}
	}
}

// TestCommandText (SC-004): el texto de los bloques es el de las órdenes.
func TestCommandText(t *testing.T) {
	m := loadFixture(t)
	home := read(t, build(t, m), "index.html")
	i := strings.Index(home, `<code id="cmd-add"`)
	block := home[i : i+strings.Index(home[i:], "</code>")]
	if got := html.UnescapeString(tags.ReplaceAllString(block, "")); got != m.Commands.Detect.Script {
		t.Errorf("el bloque cambió:\n%s\n--- se esperaba\n%s", got, m.Commands.Detect.Script)
	}
}

func TestReleaseURL(t *testing.T) {
	p := &model.Package{Upstream: "a/b"}
	pv := &provView{}
	for file, want := range map[string]string{
		"https://github.com/a/b/releases/download/v1.2/x.tar.gz":  "https://github.com/a/b/releases/tag/v1.2",
		"https://github.com/a/b/archive/refs/tags/v1.2.tar.gz":    "https://github.com/a/b/releases/tag/v1.2",
		"https://github.com/otro/b/releases/download/v9/x.tar.gz": "https://github.com/a/b/releases",
	} {
		pv.Upstream.Files = map[string]string{file: "x"}
		if got := releaseURL(p, pv); got != want {
			t.Errorf("%s: %s, se esperaba %s", file, got, want)
		}
	}
}
