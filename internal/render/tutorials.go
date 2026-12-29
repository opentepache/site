package render

import (
	"fmt"
	"html/template"
	"slices"
	"strings"

	"opentepache-site/internal/model"
	"opentepache-site/internal/tutorial"
)

// TutorialsPath es el índice de tutoriales, relativo a la raíz de cada idioma;
// cada tutorial cuelga de él (specs/020-tutorials de debfactory).
const TutorialsPath = "tutorials/"

// tutRef es un tutorial en una lista: apunta al idioma de la página o, si no
// existe, al que haya.
type tutRef struct {
	Title, Desc, Href string
	Lang              string // idioma del texto si no es el de la página
	Pkgs              []string
	Steps             []string // sus secciones, para la página del paquete
}

// tutGroup son los tutoriales de una categoría en el índice.
type tutGroup struct {
	ID   string
	Tuts []tutRef
}

// tutPkg es un paquete de un tutorial, con la versión probada y la publicada.
type tutPkg struct {
	P               *model.Package
	Tested, Current string
}

type tutView struct {
	Title   string
	Updated string
	Pkgs    []tutPkg
	Install string
	Own     bool // la distribución puede traer su propia versión
	Body    template.HTML
}

// published son los tutoriales con al menos un paquete en el catálogo. Un
// paquete que falta (retirado o aún sin publicar) no detiene la generación:
// se avisa y se omite (FR-017).
func published(m *model.Model, all []*tutorial.Tutorial, warn func(string)) []*tutorial.Tutorial {
	var out []*tutorial.Tutorial
	for _, t := range all {
		n := 0
		for _, name := range t.Packages {
			if findPackage(m, name) != nil {
				n++
			} else if warn != nil {
				warn(fmt.Sprintf("tutorial %s: el paquete %s no está en el catálogo; se omite", t.ID, name))
			}
		}
		if n > 0 {
			out = append(out, t)
		} else if warn != nil {
			warn(fmt.Sprintf("tutorial %s: ninguno de sus paquetes está en el catálogo; no se publica", t.ID))
		}
	}
	return out
}

func findPackage(m *model.Model, name string) *model.Package {
	for i := range m.Packages {
		if m.Packages[i].Name == name {
			return &m.Packages[i]
		}
	}
	return nil
}

func tutPath(id string) string { return TutorialsPath + id + "/" }

// tutLangs son los idiomas en que existe un tutorial, en el orden del sitio.
func tutLangs(t *tutorial.Tutorial) []string {
	var out []string
	for _, l := range Langs {
		if t.Pages[l] != nil {
			out = append(out, l)
		}
	}
	return out
}

func newTutRef(m *model.Model, t *tutorial.Tutorial, lang string) tutRef {
	l, mark := lang, ""
	if t.Pages[l] == nil {
		l = tutLangs(t)[0]
		mark = l
	}
	r := tutRef{Title: t.Pages[l].Title, Desc: t.Pages[l].Desc, Href: langRoot(l) + tutPath(t.ID), Lang: mark, Steps: t.Pages[l].Steps()}
	for _, name := range t.Packages {
		if findPackage(m, name) != nil {
			r.Pkgs = append(r.Pkgs, name)
		}
	}
	return r
}

// tutorialsOf son los tutoriales que usan un paquete, para su página.
func tutorialsOf(m *model.Model, all []*tutorial.Tutorial, name, lang string) []tutRef {
	var out []tutRef
	for _, t := range all {
		if slices.Contains(t.Packages, name) {
			out = append(out, newTutRef(m, t, lang))
		}
	}
	return out
}

// tutGroups agrupa el índice por la primera categoría del primer paquete de
// cada tutorial: cada uno aparece una vez.
func tutGroups(m *model.Model, all []*tutorial.Tutorial, lang string) []tutGroup {
	by := map[string][]tutRef{}
	for _, t := range all {
		r := newTutRef(m, t, lang)
		cat := ""
		if p := findPackage(m, r.Pkgs[0]); len(p.Categories) > 0 {
			cat = p.Categories[0]
		}
		by[cat] = append(by[cat], r)
	}
	var out []tutGroup
	for _, c := range append(m.CategoryIDs(), "") {
		if refs := by[c]; len(refs) > 0 {
			slices.SortStableFunc(refs, func(a, b tutRef) int { return strings.Compare(strings.ToLower(a.Title), strings.ToLower(b.Title)) })
			out = append(out, tutGroup{ID: c, Tuts: refs})
		}
	}
	return out
}

// tutInstall es la orden que instala los paquetes desde OpenTepache. Si la
// distribución puede traer alguno, APT prefiere el suyo y hay que pedir la
// suite de este repositorio; su nombre sale del archivo .sources que agregó la
// portada, y así una sola orden sirve en todas.
func tutInstall(m *model.Model, pkgs []tutPkg) (cmd string, own bool) {
	var names []string
	for _, p := range pkgs {
		names = append(names, p.P.Name)
		own = own || len(p.P.InstallOwn) > 0
	}
	if !own || m.Repo.OwnSuffix == "" {
		return "sudo apt install " + strings.Join(names, " "), false
	}
	return fmt.Sprintf("suite=$(awk '/^Suites:/ {print $2}' %s)\nsudo apt install -t \"$suite-%s\" %s",
		model.SourcesFile, m.Repo.OwnSuffix, strings.Join(names, " ")), true
}

func newTutView(m *model.Model, t *tutorial.Tutorial, lang string, s Strings) (*tutView, error) {
	pg := t.Pages[lang]
	body, err := pg.HTML(tutorial.Labels{Terminal: s["tut_terminal"], Output: s["tut_output"], Copy: s["copy"], Copied: s["copied"]})
	if err != nil {
		return nil, siteErr("tutorial %s/%s.md: %v", t.ID, lang, err)
	}
	v := &tutView{Title: pg.Title, Updated: t.Updated, Body: body}
	for _, name := range t.Packages {
		if p := findPackage(m, name); p != nil {
			v.Pkgs = append(v.Pkgs, tutPkg{P: p, Tested: t.Tested[name], Current: p.Versions[0].Upstream})
		}
	}
	v.Install, v.Own = tutInstall(m, v.Pkgs)
	return v, nil
}

// buildTutorials genera el índice y los tutoriales de un idioma.
func buildTutorials(files map[string][]byte, m *model.Model, tuts []*tutorial.Tutorial, strs map[string]Strings, base page, index, tmpl *template.Template) error {
	lang, t := base.Lang, base.T
	ix := base
	ix.Self, ix.Alt, ix.TutGroups = langRoot(lang)+TutorialsPath, alts(strs, lang, TutorialsPath), tutGroups(m, tuts, lang)
	ix.Title, ix.Desc, ix.JSONLD = tutorialsSEO(m, t, lang, ix.TutGroups, len(tuts))
	if err := render(files, index, ix); err != nil {
		return err
	}
	for _, tt := range tuts {
		if tt.Pages[lang] == nil {
			continue
		}
		v, err := newTutView(m, tt, lang, t)
		if err != nil {
			return err
		}
		pg := base
		pg.Tut, pg.Self = v, langRoot(lang)+tutPath(tt.ID)
		// Solo los idiomas que existen (FR-009).
		for _, a := range alts(strs, lang, tutPath(tt.ID)) {
			if tt.Pages[a.Lang] != nil {
				pg.Alt = append(pg.Alt, a)
			}
		}
		pg.Title, pg.Desc, pg.JSONLD = tutorialSEO(m, t, lang, tt, v, pg.Self)
		if err := render(files, tmpl, pg); err != nil {
			return err
		}
	}
	return nil
}

// tutorialsSEO es el título, la descripción y el JSON-LD del índice.
func tutorialsSEO(m *model.Model, t Strings, lang string, groups []tutGroup, n int) (title, desc string, ld template.JS) {
	title = fmt.Sprintf(t["tut_index_seo_title"], m.Name)
	desc = fmt.Sprintf(t["tut_index_seo_desc"], n)
	url := m.URL + langRoot(lang) + TutorialsPath
	var items []map[string]any
	for _, g := range groups {
		for _, r := range g.Tuts {
			items = append(items, map[string]any{"@type": "ListItem", "position": len(items) + 1, "url": m.URL + r.Href})
		}
	}
	pg := map[string]any{
		"@type":       "CollectionPage",
		"name":        t["tut_index_title"],
		"url":         url,
		"inLanguage":  lang,
		"description": desc,
		"isPartOf":    map[string]any{"@id": siteID(m, lang)},
		"publisher":   map[string]any{"@id": orgID(m)},
		"mainEntity":  map[string]any{"@type": "ItemList", "numberOfItems": len(items), "itemListElement": items},
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), pg,
		crumbs(m, lang, [2]string{t["tut_index_title"], url})}})
	return title, desc, ld
}

// tutorialSEO es el título, la descripción y el JSON-LD de un tutorial.
func tutorialSEO(m *model.Model, t Strings, lang string, tt *tutorial.Tutorial, v *tutView, self string) (title, desc string, ld template.JS) {
	p := tt.Pages[lang]
	url := m.URL + self
	var about []map[string]any
	for _, k := range v.Pkgs {
		about = append(about, map[string]any{"@type": "SoftwareApplication", "name": k.P.Name,
			"url": m.URL + langRoot(lang) + "packages/" + k.P.Name + "/", "applicationCategory": "DeveloperApplication", "operatingSystem": "Linux"})
	}
	art := map[string]any{
		"@type":        "TechArticle",
		"headline":     p.Title,
		"url":          url,
		"inLanguage":   lang,
		"description":  p.Desc,
		"dateModified": tt.Updated,
		"about":        about,
		"isPartOf":     map[string]any{"@id": siteID(m, lang)},
		"publisher":    map[string]any{"@id": orgID(m)},
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), art,
		crumbs(m, lang, [2]string{t["tut_index_title"], m.URL + langRoot(lang) + TutorialsPath}, [2]string{p.Title, url})}})
	return p.Title + " | " + m.Name, p.Desc, ld
}

// Stale es un paquete de un tutorial probado con otra versión que la
// publicada (FR-019).
type Stale struct{ ID, Package, Tested, Current, Updated string }

// StaleTutorials lista los tutoriales que conviene revisar.
func StaleTutorials(m *model.Model, all []*tutorial.Tutorial) []Stale {
	var out []Stale
	for _, t := range all {
		for _, name := range t.Packages {
			cur := "-" // ya no está en el catálogo
			if p := findPackage(m, name); p != nil {
				cur = p.Versions[0].Upstream
			}
			if t.Tested[name] != cur {
				out = append(out, Stale{t.ID, name, t.Tested[name], cur, t.Updated})
			}
		}
	}
	return out
}
