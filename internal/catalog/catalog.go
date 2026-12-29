// Package catalog lee los textos propios del sitio para cada paquete: resumen
// en español, descripción, funciones y relacionados (specs/021-package-pages
// de debfactory, contracts/catalogo.md).
package catalog

import (
	"bytes"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// Entry son los textos de un paquete.
type Entry struct {
	Checked string   `yaml:"checked"` // versión de upstream con la que se comprobaron
	Related []string `yaml:"related"`
	EN      Text     `yaml:"en"`
	ES      Text     `yaml:"es"`
}

// Text son los textos en un idioma. Summary solo existe en español: el inglés
// es el del paquete.
type Text struct {
	Summary  string   `yaml:"summary"`
	About    string   `yaml:"about"`
	Features []string `yaml:"features"`
}

// In son los textos en un idioma del sitio.
func (e *Entry) In(lang string) Text {
	if lang == "es" {
		return e.ES
	}
	return e.EN
}

// Límites de contracts/catalogo.md, en caracteres.
const (
	maxSummary             = 80
	minAbout, maxAbout     = 150, 420
	minFeature, maxFeature = 25, 110
	minFeatures            = 4
	maxFeatures            = 6
	minRelated, maxRelated = 3, 5
)

// others son repositorios de la comunidad, que los textos no nombran (FR-004).
var others = regexp.MustCompile(`(?i)griffo|pkg\.haus`)

// Load lee <paquete>.yaml de fsys. Falla con el primer archivo que no cumple
// el formato o con un relacionado que no tiene textos.
func Load(fsys fs.FS) (map[string]*Entry, error) {
	names, err := fs.Glob(fsys, "*.yaml")
	if err != nil {
		return nil, err
	}
	out := map[string]*Entry{}
	for _, name := range names {
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		e := &Entry{}
		dec := yaml.NewDecoder(bytes.NewReader(data))
		dec.KnownFields(true)
		if err := dec.Decode(e); err != nil {
			return nil, fmt.Errorf("catalog/%s: %v", name, err)
		}
		pkg := strings.TrimSuffix(name, ".yaml")
		if err := e.check(pkg); err != nil {
			return nil, fmt.Errorf("catalog/%s: %v", name, err)
		}
		out[pkg] = e
	}
	for _, name := range names {
		pkg := strings.TrimSuffix(name, ".yaml")
		for _, r := range out[pkg].Related {
			if out[r] == nil {
				return nil, fmt.Errorf("catalog/%s: el relacionado %q no tiene textos", name, r)
			}
		}
	}
	return out, nil
}

func (e *Entry) check(pkg string) error {
	if e.Checked == "" {
		return fmt.Errorf("falta checked")
	}
	if n := len(e.Related); n < minRelated || n > maxRelated {
		return fmt.Errorf("related tiene %d paquetes; de %d a %d", n, minRelated, maxRelated)
	}
	for i, r := range e.Related {
		if r == pkg || slices.Contains(e.Related[:i], r) {
			return fmt.Errorf("related repite %q", r)
		}
	}
	if e.EN.Summary != "" {
		return fmt.Errorf("en.summary sobra: es el resumen del paquete")
	}
	if err := size("es.summary", e.ES.Summary, 1, maxSummary); err != nil {
		return err
	}
	if len(e.EN.Features) != len(e.ES.Features) {
		return fmt.Errorf("features: %d en inglés y %d en español", len(e.EN.Features), len(e.ES.Features))
	}
	for lang, t := range map[string]Text{"en": e.EN, "es": e.ES} {
		if err := size(lang+".about", t.About, minAbout, maxAbout); err != nil {
			return err
		}
		if n := len(t.Features); n < minFeatures || n > maxFeatures {
			return fmt.Errorf("%s.features tiene %d; de %d a %d", lang, n, minFeatures, maxFeatures)
		}
		for i, f := range t.Features {
			if err := size(fmt.Sprintf("%s.features[%d]", lang, i), f, minFeature, maxFeature); err != nil {
				return err
			}
			if r, _ := utf8.DecodeRuneInString(f); !unicode.IsUpper(r) || strings.HasSuffix(f, ".") {
				return fmt.Errorf("%s.features[%d] empieza con mayúscula y no lleva punto final", lang, i)
			}
		}
	}
	return nil
}

func size(field, s string, lo, hi int) error {
	if n := utf8.RuneCountInString(s); n < lo || n > hi {
		return fmt.Errorf("%s tiene %d caracteres; de %d a %d", field, n, lo, hi)
	}
	if s != strings.TrimSpace(s) || strings.ContainsAny(s, "\n`<>*") {
		return fmt.Errorf("%s: solo texto plano en una línea", field)
	}
	if m := others.FindString(s); m != "" {
		return fmt.Errorf("%s nombra otro repositorio (%s)", field, m)
	}
	return nil
}
