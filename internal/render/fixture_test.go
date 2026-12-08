package render

import (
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
