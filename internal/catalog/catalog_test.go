package catalog

import (
	"fmt"
	"strings"
	"testing"
	"testing/fstest"

	texts "opentepache-site/catalog"
)

func file(change ...string) string {
	about := strings.Repeat("texto de prueba ", 11) + "fin"
	f := "[\"Una función concreta del programa\", \"Otra función concreta del programa\", \"Tercera función concreta del programa\", \"Cuarta función concreta del programa\"]"
	s := fmt.Sprintf("checked: \"1.0\"\nrelated: [b, c, d]\nen:\n  about: %q\n  features: %s\nes:\n  summary: resumen\n  about: %q\n  features: %s\n", about, f, about, f)
	for i := 0; i+1 < len(change); i += 2 {
		s = strings.ReplaceAll(s, change[i], change[i+1])
	}
	return s
}

func load(a string) error {
	fsys := fstest.MapFS{"a.yaml": {Data: []byte(a)}}
	for _, n := range []string{"b", "c", "d"} {
		fsys[n+".yaml"] = &fstest.MapFile{Data: []byte(file("related: [b, c, d]", "related: ["+strings.ReplaceAll("a, b, c, d", n+", ", "")+"]", "a, b, c, d]", "a, b, c]"))}
	}
	_, err := Load(fsys)
	return err
}

func TestLoad(t *testing.T) {
	if err := load(file()); err != nil {
		t.Fatal(err)
	}
	for name, c := range map[string][]string{
		"no tiene textos":  {"[b, c, d]", "[b, c, x]"},
		"related repite":   {"[b, c, d]", "[a, b, c]"},
		"related tiene":    {"[b, c, d]", "[b, c]"},
		"falta checked":    {"checked: \"1.0\"\n", ""},
		"otro repositorio": {"texto de prueba fin", "texto de deb.griffo.io"},
		"texto plano":      {"Una función concreta", "Una `función` concreta"},
		"punto final":      {"del programa\"]", "del programa.\"]"},
		"es.summary":       {"  summary: resumen\n", ""},
		"field otro":       {"checked:", "otro: 1\nchecked:"},
	} {
		if err := load(file(c...)); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: error = %v", name, err)
		}
	}
}

// TestRepoCatalog: los textos del repositorio son válidos y todo paquete con
// textos recibe el enlace de otro (FR-010, SC-003).
func TestRepoCatalog(t *testing.T) {
	all, err := Load(texts.FS)
	if err != nil {
		t.Fatal(err)
	}
	linked := map[string]bool{}
	for _, e := range all {
		for _, r := range e.Related {
			linked[r] = true
		}
	}
	for p := range all {
		if !linked[p] {
			t.Errorf("ningún paquete enlaza a %s en related", p)
		}
	}
}
