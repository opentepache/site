package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"opentepache-site/internal/model"
	"opentepache-site/internal/tutorial"
)

// homeSEO devuelve el título, la meta descripción y el JSON-LD de la portada
// (FR-025).
func homeSEO(m *model.Model, t Strings, lang string) (title, desc string, ld template.JS) {
	title = fmt.Sprintf(t["seo_home_title"], m.Name)
	// Lo que distingue al repositorio, en lo que muestra un buscador (~155
	// caracteres); los nombres de los paquetes van en el ItemList.
	desc = t["seo_home_desc"]
	site := map[string]any{
		"@type":               "WebSite",
		"@id":                 siteID(m, lang),
		"name":                m.Name,
		"url":                 m.URL + langRoot(lang),
		"inLanguage":          lang,
		"description":         desc,
		"isAccessibleForFree": true,
		"publisher":           map[string]any{"@id": orgID(m)},
	}
	// El ItemList del catálogo vive en /packages/ (catalogSEO): en la portada
	// no cabría con 150 paquetes en 100 KB (specs/015 de debfactory, D4).
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), site}})
	return title, desc, ld
}

// itemList es la lista de paquetes de una página de colección: cada uno con
// su página, para que buscadores y agentes los encuentren sin recorrer la
// tabla.
func itemList(m *model.Model, lang, name string, pkgs []model.Package) map[string]any {
	items := make([]map[string]any, 0, len(pkgs))
	for i, p := range pkgs {
		// Posición y URL bastan (el nombre está en la página enlazada): así
		// el catálogo de 150 paquetes cabe en 100 KB.
		items = append(items, map[string]any{"@type": "ListItem", "position": i + 1,
			"url": m.URL + langRoot(lang) + "packages/" + p.Name + "/"})
	}
	return map[string]any{"@type": "ItemList", "name": name, "numberOfItems": len(items), "itemListElement": items}
}

// catalogSEO devuelve el título, la meta descripción y el JSON-LD de
// /packages/: CollectionPage con el ItemList de todo el catálogo.
func catalogSEO(m *model.Model, t Strings, lang string) (title, desc string, ld template.JS) {
	title = fmt.Sprintf(t["catalog_seo_title"], m.Name)
	desc = fmt.Sprintf(t["catalog_seo_desc"], len(m.Packages))
	url := m.URL + langRoot(lang) + CatalogPath
	pg := map[string]any{
		"@type":       "CollectionPage",
		"name":        t["catalog_title"],
		"url":         url,
		"inLanguage":  lang,
		"description": desc,
		"isPartOf":    map[string]any{"@id": siteID(m, lang)},
		"publisher":   map[string]any{"@id": orgID(m)},
		"mainEntity":  itemList(m, lang, t["packages_title"], m.Packages),
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), pg,
		crumbs(m, lang, [2]string{t["packages_title"], url})}})
	return title, desc, ld
}

// categorySEO es el título, la meta descripción y el JSON-LD de la página
// de una categoría: CollectionPage con el ItemList de sus paquetes y
// BreadcrumbList portada → paquetes → categoría (contracts/pages.md).
func categorySEO(m *model.Model, t Strings, lang, id string, pkgs []model.Package) (title, desc string, ld template.JS) {
	name := catName(t, id)
	title = fmt.Sprintf(t["cat_seo_title"], name, m.Name)
	desc = catLede(t, id, len(pkgs))
	url := m.URL + langRoot(lang) + CategoryPath(id)
	pg := map[string]any{
		"@type":       "CollectionPage",
		"name":        name,
		"url":         url,
		"inLanguage":  lang,
		"description": desc,
		"isPartOf":    map[string]any{"@id": siteID(m, lang)},
		"publisher":   map[string]any{"@id": orgID(m)},
		"mainEntity":  itemList(m, lang, name, pkgs),
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), pg,
		crumbs(m, lang, [2]string{t["packages_title"], m.URL + langRoot(lang) + CatalogPath}, [2]string{name, url})}})
	return title, desc, ld
}

// latest es la publicación más reciente de unos paquetes (fechas ISO).
func latest(pkgs []model.Package) string {
	var d string
	for _, p := range pkgs {
		if len(p.Versions) > 0 && p.Versions[0].Published > d {
			d = p.Versions[0].Published
		}
	}
	return d
}

// orgID y siteID son los @id del repositorio como organización y del sitio
// en un idioma: las demás páginas los citan sin repetirlos enteros.
func orgID(m *model.Model) string               { return m.URL + "/#organization" }
func siteID(m *model.Model, lang string) string { return m.URL + langRoot(lang) + "#website" }

// org es OpenTepache como Organization: quien empaqueta y publica (el
// publisher de cada página), con su logo y su repositorio en GitHub.
func org(m *model.Model) map[string]any {
	o := map[string]any{
		"@type": "Organization",
		"@id":   orgID(m),
		"name":  m.Name,
		"url":   m.URL + "/",
		"logo":  m.URL + "/apple-touch-icon.png",
	}
	if m.Source != "" {
		o["sameAs"] = []string{m.Source}
	}
	return o
}

// crumbs es la BreadcrumbList de una página: la portada y luego cada nivel
// (nombre y URL absoluta).
func crumbs(m *model.Model, lang string, levels ...[2]string) map[string]any {
	items := []map[string]any{{"@type": "ListItem", "position": 1, "name": m.Name, "item": m.URL + langRoot(lang)}}
	for i, l := range levels {
		items = append(items, map[string]any{"@type": "ListItem", "position": i + 2, "name": l[0], "item": l[1]})
	}
	return map[string]any{"@type": "BreadcrumbList", "itemListElement": items}
}

// packageSEO devuelve el título, la meta descripción y el JSON-LD de la
// página de un paquete: SoftwareApplication y BreadcrumbList (FR-025).
func packageSEO(m *model.Model, p *model.Package, t Strings, lang string) (title, desc string, ld template.JS) {
	cur := p.Versions[0]
	title = fmt.Sprintf(t["seo_pkg_title"], p.Name, cur.Upstream, m.Name)
	summary := p.Summary.EN
	if lang != Langs[0] {
		// Sin traducción, la descripción va sin resumen: no mezcla idiomas.
		summary = ""
		if p.Summary.ES != nil {
			summary = *p.Summary.ES
		}
	}
	// Lo que se busca primero (nombre, versión y dónde está) y el resumen al
	// final: si el buscador corta, se pierde lo menos importante.
	desc = fmt.Sprintf(t["seo_pkg_desc"], p.Name, cur.Upstream, compactSuites(m, cur.Suites, t["seo_and"]),
		strings.Join(cur.Architectures, ", "))
	s := sentence(summary)
	// Las derivadas que usan sus suites, por nombre y sin versión, solo si
	// todo cabe en 170 caracteres (specs/015-site-catalog de debfactory).
	var names []string
	for _, d := range m.Derivatives {
		if slices.Contains(cur.Suites, d.Suite) && !slices.Contains(names, d.Name) {
			names = append(names, d.Name)
		}
	}
	if len(names) > 0 {
		with := desc + " " + fmt.Sprintf(t["seo_derived"], joinAnd(names, t["seo_and"]))
		if total := with + " " + s; utf8.RuneCountInString(strings.TrimSpace(total)) <= 170 {
			desc = with
		}
	}
	if s != "" {
		desc += " " + s
	}
	if summary == "" {
		summary = p.Name
	}
	var oses []string
	for _, s := range m.Repo.Suites {
		for _, in := range cur.Suites {
			if s.Name == in {
				oses = append(oses, s.Label)
			}
		}
	}
	for _, d := range m.Derivatives {
		if slices.Contains(cur.Suites, d.Suite) {
			oses = append(oses, d.Label)
		}
	}
	app := map[string]any{
		"@type":               "SoftwareApplication",
		"name":                p.Name,
		"softwareVersion":     cur.Upstream,
		"applicationCategory": "DeveloperApplication",
		"operatingSystem":     strings.Join(oses, ", "),
		"datePublished":       cur.Published,
		"url":                 m.URL + langRoot(lang) + "packages/" + p.Name + "/",
		"description":         summary,
		"offers":              map[string]any{"@type": "Offer", "price": "0", "priceCurrency": "USD"},
		"isAccessibleForFree": true,
		// Se instala con apt, no con un archivo suelto: installUrl lleva a la
		// orden de instalación (no hay downloadUrl de un .deb: cada suite y
		// arquitectura tiene el suyo en pool/).
		"installUrl": m.URL + langRoot(lang) + "packages/" + p.Name + "/#h-synopsis",
		"publisher":  map[string]any{"@id": orgID(m)},
	}
	if p.License != "" {
		app["license"] = "https://spdx.org/licenses/" + p.License
	}
	if p.Homepage != "" {
		app["sameAs"] = p.Homepage
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), app,
		crumbs(m, lang, [2]string{p.Name, app["url"].(string)})}})
	return title, desc, ld
}

// provenanceSEO devuelve la meta descripción y el JSON-LD de la página de
// procedencia de una versión: un WebPage sobre esa versión del programa y la
// BreadcrumbList hasta ella.
func provenanceSEO(m *model.Model, p *model.Package, v *model.Version, t Strings, lang, title string) (desc string, ld template.JS) {
	desc = fmt.Sprintf(t["prov_desc"], p.Name, v.Upstream, v.Version, v.Published)
	pkgURL := m.URL + langRoot(lang) + "packages/" + p.Name + "/"
	url := pkgURL + v.Version + "/"
	pg := map[string]any{
		"@type":         "WebPage",
		"name":          title,
		"url":           url,
		"inLanguage":    lang,
		"description":   desc,
		"datePublished": v.Published,
		"isPartOf":      map[string]any{"@id": siteID(m, lang)},
		"publisher":     map[string]any{"@id": orgID(m)},
		"about": map[string]any{
			"@type":           "SoftwareApplication",
			"name":            p.Name,
			"softwareVersion": v.Upstream,
			"url":             pkgURL,
		},
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), pg,
		crumbs(m, lang, [2]string{p.Name, pkgURL}, [2]string{v.Version, url})}})
	return desc, ld
}

// guideSEO devuelve el título, la meta descripción y el JSON-LD de la guía:
// un HowTo con sus pasos (cada uno con su ancla) y la BreadcrumbList.
func guideSEO(m *model.Model, t Strings, lang string) (title, desc string, ld template.JS) {
	title = fmt.Sprintf(t["guide_seo_title"], m.Name)
	desc = t["guide_seo_desc"]
	url := m.URL + langRoot(lang) + GuidePath
	var steps []map[string]any
	for i, s := range GuideSteps {
		steps = append(steps, map[string]any{"@type": "HowToStep", "position": i + 1, "name": t["guide_"+s+"_title"],
			"url": url + "#" + s})
	}
	howto := map[string]any{
		"@type":       "HowTo",
		"name":        t["guide_title"],
		"url":         url,
		"inLanguage":  lang,
		"description": desc,
		"step":        steps,
		"isPartOf":    map[string]any{"@id": siteID(m, lang)},
		"publisher":   map[string]any{"@id": orgID(m)},
	}
	ld = jsonLD(map[string]any{"@context": "https://schema.org", "@graph": []any{org(m), howto,
		crumbs(m, lang, [2]string{t["guide_crumb"], url})}})
	return title, desc, ld
}

// compactSuites resume en qué versiones está una versión publicada, por
// distribución y en el orden de la configuración: un tramo seguido de 3 o
// más versiones va como rango ("Debian 12–sid"), si no se listan ("Ubuntu
// 26.04, 26.10"). Las distribuciones se unen con and.
func compactSuites(m *model.Model, published []string, and string) string {
	var distros []string
	byDistro := map[string][]model.Suite{}
	for _, s := range m.Repo.Suites {
		if _, ok := byDistro[s.Distro]; !ok {
			distros = append(distros, s.Distro)
		}
		byDistro[s.Distro] = append(byDistro[s.Distro], s)
	}
	var parts []string
	for _, d := range distros {
		var idx []int
		for i, s := range byDistro[d] {
			if slices.Contains(published, s.Name) {
				idx = append(idx, i)
			}
		}
		if len(idx) == 0 {
			continue
		}
		suites := byDistro[d]
		// "Debian 14 (testing)" → "Debian": la primera palabra de la etiqueta.
		name := d
		if f := strings.Fields(suites[0].Label); len(f) > 0 {
			name = f[0]
		}
		if len(idx) >= 3 && idx[len(idx)-1]-idx[0] == len(idx)-1 {
			parts = append(parts, name+" "+suites[idx[0]].Version+"–"+suites[idx[len(idx)-1]].Version)
			continue
		}
		var vs []string
		for _, i := range idx {
			vs = append(vs, suites[i].Version)
		}
		parts = append(parts, name+" "+strings.Join(vs, ", "))
	}
	return strings.Join(parts, and)
}

// sentence pone un resumen como frase: mayúscula inicial y punto final.
func sentence(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	r, n := utf8.DecodeRuneInString(s)
	s = string(unicode.ToUpper(r)) + s[n:]
	if !strings.HasSuffix(s, ".") {
		s += "."
	}
	return s
}

// jsonLD serializa los datos estructurados. encoding/json escapa <, > y &,
// así que el resultado no puede cerrar el <script> que lo contiene.
func jsonLD(v any) template.JS {
	data, err := json.Marshal(v)
	if err != nil {
		return template.JS("{}")
	}
	return template.JS(data)
}

// sitemap lista todas las páginas en todos los idiomas, con sus alternativas
// y la fecha de publicación más reciente (FR-026).
func sitemap(m *model.Model, tuts []*tutorial.Tutorial) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` + "\n")
	entryIn := func(langs []string, rel, lastmod string) {
		for _, lang := range langs {
			fmt.Fprintf(&b, "  <url>\n    <loc>%s</loc>\n", xmlEscape(m.URL+langRoot(lang)+rel))
			if lastmod != "" {
				fmt.Fprintf(&b, "    <lastmod>%s</lastmod>\n", lastmod)
			}
			for _, alt := range langs {
				fmt.Fprintf(&b, "    <xhtml:link rel=\"alternate\" hreflang=\"%s\" href=\"%s\"/>\n", alt, xmlEscape(m.URL+langRoot(alt)+rel))
			}
			fmt.Fprintf(&b, "    <xhtml:link rel=\"alternate\" hreflang=\"x-default\" href=\"%s\"/>\n", xmlEscape(m.URL+langRoot(langs[0])+rel))
			b.WriteString("  </url>\n")
		}
	}
	entry := func(rel, lastmod string) { entryIn(Langs, rel, lastmod) }
	entry("", m.Updated)
	entry(GuidePath, m.Updated)
	entry(CatalogPath, m.Updated)
	for _, c := range m.CategoryIDs() {
		entry(CategoryPath(c), latest(m.CategoryPackages(c)))
	}
	for _, p := range m.Packages {
		// Las de procedencia no: llevan noindex.
		entry("packages/"+p.Name+"/", p.Versions[0].Published)
	}
	if len(tuts) > 0 {
		last := ""
		for _, t := range tuts {
			last = max(last, t.Updated)
		}
		entry(TutorialsPath, last)
		for _, t := range tuts {
			entryIn(tutLangs(t), tutPath(t.ID), t.Updated)
		}
	}
	b.WriteString("</urlset>\n")
	return b.Bytes()
}

// robots permite todo el sitio, deja fuera del índice el repositorio APT y
// anuncia el sitemap.
func robots(m *model.Model) []byte {
	return []byte("User-agent: *\nDisallow: /dists/\nDisallow: /pool/\nAllow: /\n\nSitemap: " + m.URL + "/sitemap.xml\n")
}

// llms es /llms.txt (https://llmstxt.org/): lo que un agente de IA necesita
// para responder sobre el repositorio sin recorrer el HTML. Markdown en
// inglés, generado desde lo publicado: qué es, la llave, las suites, cómo
// agregarlo e instalar, y cada paquete con su versión y disponibilidad. t son
// los textos en inglés.
func llms(m *model.Model, t Strings, tuts []*tutorial.Tutorial) []byte {
	var b strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&b, format, a...) }
	w("# %s\n\n", m.Name)
	w("> Free, signed APT repository with recent versions of free software for Debian and Ubuntu "+
		"(%s). Each package comes from its project's official stable release, passes lintian and is "+
		"install-tested on every supported release before it is signed and published.\n\n",
		strings.Join(m.Repo.Architectures, " and "))
	w("- Website: %s/ (English) and %s/es/ (Spanish), with a page per package.\n", m.URL, m.URL)
	w("- All packages, with search and categories: %s/%s\n", m.URL, CatalogPath)
	w("- Step-by-step guide (add, install, upgrade, downgrade, source, remove, troubleshooting): %s/%s\n", m.URL, GuidePath)
	for _, f := range m.Repo.Keyring.Fingerprints {
		w("- Signing key (master key) fingerprint: `%s`\n", f)
	}
	w("- Key: %s/%s, installed as `%s` and trusted only for this repository (`Signed-By`).\n",
		m.URL, m.Repo.Keyring.Path, m.Repo.Keyring.InstalledAs)
	w("- %s\n\n", t["free_now"])

	w("## Supported releases\n\n| Release | Suite |\n|---|---|\n")
	for _, s := range m.Repo.Suites {
		w("| %s | `%s` |\n", s.Label, s.Name)
	}
	w("\nOn Linux Mint, Pop!_OS and other derivatives, use the suite of the Ubuntu or Debian release " +
		"they are based on.\n\n")
	if len(m.Derivatives) > 0 {
		w("## Derivatives\n\nNamed here because they use the packages of a supported release; they are not built or tested separately.\n\n| Derivative | Based on | Suite |\n|---|---|---|\n")
		for _, d := range m.Derivatives {
			label := d.Suite
			for _, s := range m.Repo.Suites {
				if s.Name == d.Suite {
					label = s.Label
				}
			}
			w("| %s | %s | `%s` |\n", d.Label, label, d.Suite)
		}
		w("\n")
	}

	if len(m.Commands.Suites) > 0 {
		first := m.Commands.Suites[0]
		script := strings.Replace(first.Script, "Suites: "+first.Suite+"\n", "Suites: <suite>\n", 1)
		w("## Add the repository\n\nReplace `<suite>` with the suite from the table above:\n\n```sh\n%s\n```\n\n", script)
	}

	w("## Install\n\n```sh\nsudo apt install <package>\n```\n\n")
	w("Like backports, the repository has low priority (`NotAutomatic: yes`, `ButAutomaticUpgrades: yes`): "+
		"if the distribution also has the package, apt installs the distribution's. To install this "+
		"repository's version, use its own suite; it keeps being upgraded from here:\n\n"+
		"```sh\nsudo apt install -t <suite>-%s <package>\n```\n\n", m.Repo.OwnSuffix)

	w("## Packages\n\n")
	for _, p := range m.Packages {
		cur := p.Versions[0]
		summary := p.Summary.EN
		if summary == "" {
			summary = p.Name
		}
		w("- [%s](%s/packages/%s/): %s. Version %s (%s). Available on %s", p.Name, m.URL, p.Name,
			strings.TrimSuffix(summary, "."), cur.Upstream, cur.Published, cur.Available)
		if cur.Missing != "" {
			w("; not on %s", cur.Missing)
		}
		w(".")
		if p.License != "" {
			w(" License: %s.", p.License)
		}
		for _, e := range p.EmbeddedIn(cur.Upstream) {
			w(" Embeds its own copy of %s %s (official binary; system security updates do not reach it).", e.Library, e.Version)
		}
		if len(p.Categories) > 0 {
			var names []string
			for _, c := range p.Categories {
				names = append(names, catName(t, c))
			}
			w(" Categories: %s.", strings.Join(names, ", "))
		}
		if p.Homepage != "" {
			w(" Project: %s", p.Homepage)
		}
		w("\n")
	}

	if ids := m.CategoryIDs(); len(ids) > 0 {
		w("\n## Categories\n\n")
		for _, c := range ids {
			w("- [%s](%s/%s): %d packages.\n", catName(t, c), m.URL, CategoryPath(c), len(m.CategoryPackages(c)))
		}
	}

	if len(tuts) > 0 {
		w("\n## Tutorials\n\n")
		for _, tt := range tuts {
			r := newTutRef(m, tt, Langs[0])
			w("- [%s](%s%s): %s\n", r.Title, m.URL, r.Href, r.Desc)
		}
	}

	w("\n## Remove the repository\n\n```sh\n%s\n```\n\nInstalled packages are kept.\n\n", m.Commands.Remove.Script)

	w("## Optional\n\n")
	w("- Provenance: each published version has a page at `%s/packages/<package>/<version>/` and a "+
		"`provenance.json` next to it, with the commit, the build and the attestations.\n", m.URL)
	w("- [Machine-readable catalog](%s/%s): every package, version and command as JSON.\n", m.URL, ModelFile)
	if m.Source != "" {
		w("- [User guide](%s/blob/main/docs/user.md)\n", m.Source)
		w("- [Request a package](%s/issues/new?template=solicitar-paquete.yml)\n", m.Source)
		w("- [Source of the recipes](%s)\n", m.Source)
	}
	return []byte(b.String())
}

func xmlEscape(s string) string {
	var b bytes.Buffer
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// joinAnd une una lista con comas y la conjunción del idioma antes del
// último: "Linux Mint, LMDE and Pop!_OS".
func joinAnd(list []string, and string) string {
	if len(list) < 2 {
		return strings.Join(list, "")
	}
	return strings.Join(list[:len(list)-1], ", ") + and + list[len(list)-1]
}
