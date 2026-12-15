package render

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"opentepache-site/internal/model"
)

// loadFixture lee testdata/site/<name> (site.json si name es ""): el modelo
// que exporta debfactory para testdata/project (contracts/site-data.md).
func loadFixture(t *testing.T, name ...string) *model.Model {
	t.Helper()
	file := "site.json"
	if len(name) > 0 {
		file = name[0]
	}
	m, err := model.Read(filepath.Join("..", "..", "testdata", "site", file))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// testOpt son las opciones de las pruebas: versión fija y las rutas
// reservadas por defecto.
func testOpt() Options {
	return Options{Version: "1.2.3", Reserved: DefaultReserved()}
}

// build genera el sitio del modelo en un directorio nuevo.
func build(t *testing.T, m *model.Model) string {
	t.Helper()
	out := filepath.Join(t.TempDir(), "site")
	if err := Build(m, out, testOpt()); err != nil {
		t.Fatal(err)
	}
	return out
}

func read(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(name)))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// bigFixture es el fixture del contrato con n paquetes sintéticos: resumen
// de largo realista en los dos idiomas, dos categorías y la versión actual en
// todas las suites. Mide el presupuesto de 100 KB de las páginas que listan
// todo el catálogo (specs/015-site-catalog de debfactory, research D4).
func bigFixture(t *testing.T, n int) *model.Model {
	t.Helper()
	m := loadFixture(t)
	base := m.Packages[0]
	var suites []string
	for _, s := range m.Repo.Suites {
		suites = append(suites, s.Name)
	}
	m.Packages = nil
	for i := range n {
		p := base
		p.Name = fmt.Sprintf("pkg%03d", i) // el largo medio de los nombres reales
		es := "herramienta de línea de órdenes rápida y sencilla para tareas comunes"
		p.Summary = model.Text{EN: "fast and simple command-line tool for everyday tasks and more", ES: &es}
		p.Categories = []string{model.Categories[i%len(model.Categories)], model.Categories[(i+3)%len(model.Categories)]}
		v := base.Versions[0]
		v.Suites = suites
		v.ProvenanceFile = nil
		p.Versions = []model.Version{v}
		m.Packages = append(m.Packages, p)
	}
	return m
}
