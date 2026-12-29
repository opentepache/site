// Package tutorial lee los tutoriales en Markdown y los convierte a HTML
// (specs/020-tutorials de debfactory, contracts/estilo.md). No conoce el
// catálogo: enlazar cada tutorial con sus paquetes lo hace render.
package tutorial

import (
	"bytes"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"go.yaml.in/yaml/v3"
)

// Tutorial es un tutorial en los idiomas en que existe. Los paquetes, las
// versiones probadas y la fecha son los mismos en todos.
type Tutorial struct {
	ID       string
	Packages []string
	Tested   map[string]string // paquete → versión de upstream con la que se probó
	Updated  string            // última revisión, YYYY-MM-DD
	Pages    map[string]*Page  // por idioma
}

// Page es el texto de un tutorial en un idioma.
type Page struct {
	Lang  string
	Title string
	Desc  string
	body  []byte // Markdown sin los metadatos
}

// front son los metadatos: todos obligatorios, y ninguno más.
type front struct {
	Title       string            `yaml:"title"`
	Description string            `yaml:"description"`
	Packages    []string          `yaml:"packages"`
	Tested      map[string]string `yaml:"tested"`
	Updated     string            `yaml:"updated"`
}

var idRE = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const (
	maxTitle = 60
	minDesc  = 70
	maxDesc  = 155
)

// Load lee <id>/<idioma>.md de fsys, en orden de id. langs son los idiomas del
// sitio. Falla con el primer archivo que no cumple el formato (FR-018).
func Load(fsys fs.FS, langs []string) ([]*Tutorial, error) {
	names, err := fs.Glob(fsys, "*/*.md")
	if err != nil {
		return nil, err
	}
	slices.Sort(names)
	var out []*Tutorial
	for _, name := range names {
		id, file := path.Split(name)
		id = strings.TrimSuffix(id, "/")
		lang := strings.TrimSuffix(file, ".md")
		if !idRE.MatchString(id) {
			return nil, fmt.Errorf("tutorial %s: identificador no válido", name)
		}
		if !slices.Contains(langs, lang) {
			return nil, fmt.Errorf("tutorial %s: idioma desconocido %q", name, lang)
		}
		data, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, err
		}
		f, body, err := parseFront(data)
		if err != nil {
			return nil, fmt.Errorf("tutorial %s: %v", name, err)
		}
		if err := check(body); err != nil {
			return nil, fmt.Errorf("tutorial %s: %v", name, err)
		}
		var t *Tutorial
		if n := len(out); n > 0 && out[n-1].ID == id {
			t = out[n-1]
			if !slices.Equal(t.Packages, f.Packages) || t.Updated != f.Updated || !equal(t.Tested, f.Tested) {
				return nil, fmt.Errorf("tutorial %s: packages, tested o updated no coinciden con el otro idioma", name)
			}
		} else {
			t = &Tutorial{ID: id, Packages: f.Packages, Tested: f.Tested, Updated: f.Updated, Pages: map[string]*Page{}}
			out = append(out, t)
		}
		t.Pages[lang] = &Page{Lang: lang, Title: f.Title, Desc: f.Description, body: body}
	}
	// Un enlace a otro tutorial tiene que llevar a uno que exista en ese idioma.
	for _, t := range out {
		for lang, p := range t.Pages {
			for _, dst := range internalLinks(p.body) {
				if !slices.ContainsFunc(out, func(o *Tutorial) bool { return o.ID == dst && o.Pages[lang] != nil }) {
					return nil, fmt.Errorf("tutorial %s/%s.md: enlaza a ../%s/, que no existe en ese idioma", t.ID, lang, dst)
				}
			}
		}
	}
	return out, nil
}

func parseFront(data []byte) (*front, []byte, error) {
	rest, ok := bytes.CutPrefix(data, []byte("---\n"))
	head, body, ok2 := bytes.Cut(rest, []byte("\n---\n"))
	if !ok || !ok2 {
		return nil, nil, fmt.Errorf("faltan los metadatos entre líneas ---")
	}
	var f front
	dec := yaml.NewDecoder(bytes.NewReader(head))
	dec.KnownFields(true)
	if err := dec.Decode(&f); err != nil {
		return nil, nil, fmt.Errorf("metadatos: %v", err)
	}
	if n := utf8.RuneCountInString(f.Title); n == 0 || n > maxTitle {
		return nil, nil, fmt.Errorf("title tiene %d caracteres; de 1 a %d", n, maxTitle)
	}
	if n := utf8.RuneCountInString(f.Description); n < minDesc || n > maxDesc {
		return nil, nil, fmt.Errorf("description tiene %d caracteres; de %d a %d", n, minDesc, maxDesc)
	}
	if len(f.Packages) == 0 {
		return nil, nil, fmt.Errorf("packages está vacío")
	}
	if len(f.Tested) != len(f.Packages) {
		return nil, nil, fmt.Errorf("tested debe tener una versión por cada paquete de packages")
	}
	for _, p := range f.Packages {
		if f.Tested[p] == "" {
			return nil, nil, fmt.Errorf("falta la versión de %s en tested", p)
		}
	}
	if _, err := time.Parse(time.DateOnly, f.Updated); err != nil {
		return nil, nil, fmt.Errorf("updated %q no es una fecha YYYY-MM-DD", f.Updated)
	}
	return &f, body, nil
}

func equal(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}
