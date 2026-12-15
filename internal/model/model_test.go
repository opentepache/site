package model

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

const fixture = "../../testdata/site/site.json"

// TestReadFixture: el fixture del contrato se lee y, al volver a escribirlo,
// queda byte a byte igual (el sitio publica site.json tal cual).
func TestReadFixture(t *testing.T) {
	m, err := Read(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if m.Schema != 1 || m.Name != "OpenTepache" || len(m.Packages) == 0 {
		t.Fatalf("modelo inesperado: schema %d, nombre %q, %d paquetes", m.Schema, m.Name, len(m.Packages))
	}
	want, _ := os.ReadFile(fixture)
	got, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(append(got, '\n'), want) {
		t.Error("site.json no sobrevive a la ida y vuelta: falta un campo en los tipos")
	}
}

// TestSchema: un schema desconocido es un *SchemaError con el mensaje del
// contrato.
func TestSchema(t *testing.T) {
	_, err := Parse([]byte(`{"schema": 99, "url": "https://x"}`))
	var se *SchemaError
	if !errors.As(err, &se) || se.Got != 99 {
		t.Fatalf("err = %v, quería SchemaError 99", err)
	}
	if want := "site.json: schema 99 no soportado (esta versión entiende: 1)"; err.Error() != want {
		t.Errorf("mensaje %q, quería %q", err, want)
	}
}

// TestUnknownField: un campo nuevo es un cambio compatible y se ignora.
func TestUnknownField(t *testing.T) {
	m, err := Parse([]byte(`{"schema": 1, "url": "https://x", "nuevo": {"a": 1}, "packages": []}`))
	if err != nil || m.URL != "https://x" {
		t.Fatalf("m = %+v, err = %v", m, err)
	}
}

// TestReservedNames (T013): un paquete con nombre de ruta del sitio o no
// válido como ruta se rechaza.
func TestReservedNames(t *testing.T) {
	for _, name := range []string{"assets", "es", "guide", "category", "", "a/b", ".."} {
		data := `{"schema": 1, "url": "https://x", "packages": [{"name": "` + name + `"}]}`
		if _, err := Parse([]byte(data)); err == nil || !strings.Contains(err.Error(), "paquete") {
			t.Errorf("%q: err = %v", name, err)
		}
	}
}
