package render

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"opentepache-site/internal/catalog"
	"opentepache-site/internal/model"
	"opentepache-site/internal/shell"
	"opentepache-site/internal/tutorial"
)

// MaxPageBytes es el presupuesto de cada página con su CSS (FR-022).
const MaxPageBytes = 100 * 1024

// ModelFile es el modelo publicado junto a las páginas (research D1).
const ModelFile = "site.json"

// GuidePath es la ruta de la guía paso a paso, relativa a la raíz de cada
// idioma. "guide" está en model.ReservedNames: ningún paquete la pisa.
const GuidePath = "guide/"

// CatalogPath es la página con todos los paquetes (specs/015-site-catalog
// de debfactory, research D6); las de cada paquete cuelgan de ella.
const CatalogPath = "packages/"

// CategoryPath es la página de una categoría, relativa a la raíz de un
// idioma (specs/015-site-catalog de debfactory, contracts/pages.md).
func CategoryPath(id string) string { return CatalogPath + "category/" + id + "/" }

// GuideSteps son las secciones de la guía, en orden: cada una es un ancla de
// la página, un HowToStep de su JSON-LD y las claves guide_<paso>_* de las
// traducciones.
var GuideSteps = []string{"suite", "add", "key", "install", "own", "upgrade", "downgrade", "source", "remove", "trouble"}

// reservedDirs son los directorios del repositorio APT que el sitio nunca
// pisa (FR-016a): por prefijo. Los archivos del repositorio los da
// Options.Reserved (files de gen-N.json).
var reservedDirs = []string{"dists/", "pool/"}

// Protected son los archivos de la raíz que el sitio genera y que nunca se
// borran, aunque una versión deje de generarlos (FR-016c).
var Protected = []string{"favicon.ico", "apple-touch-icon.png", "robots.txt"}

// Options es lo que Build recibe además del modelo.
type Options struct {
	// Version es la de opentepache-site: va en la meta generator y en el pie
	// (FR-018).
	Version string
	// Reserved son las rutas del repositorio APT de la generación vigente
	// (files de gen-N.json): el sitio nunca las genera (FR-016a). Sin
	// generación (preview), basta con model.KeyringFile.
	Reserved map[string]bool
	// Keep son archivos subidos a mano (verificaciones de buscadores): el
	// sitio nunca los genera (FR-016c).
	Keep []string
	// Warn recibe los avisos que no detienen la generación, como una
	// categoría que esta versión no conoce (specs/015-site-catalog de
	// debfactory). Nil los descarta.
	Warn func(string)
	// Tutorials son los tutoriales del binario (specs/020-tutorials de
	// debfactory). Sin ninguno, el sitio no tiene esa sección.
	Tutorials []*tutorial.Tutorial
	// Catalog son los textos de cada paquete (specs/021-package-pages de
	// debfactory). Un paquete sin ellos muestra la descripción del .deb.
	Catalog map[string]*catalog.Entry
}

// DefaultReserved son las rutas reservadas sin generación (preview).
func DefaultReserved() map[string]bool { return map[string]bool{model.KeyringFile: true} }

// page es lo que recibe cada plantilla.
type page struct {
	M    *model.Model
	P    *model.Package  // nil en la portada
	Cat  string          // página de categoría
	Pkgs []model.Package // los paquetes de la categoría
	V    *model.Version  // página de procedencia
	Prov *provView       // página de procedencia
	Lang string
	T    Strings
	I18n map[string]Strings // los textos de todos los idiomas (buscador)
	Home string             // ruta de la portada en este idioma: "/" o "/es/"
	Self string             // ruta de esta página
	Alt  []alt              // la misma página en cada idioma
	CSS  string             // ruta de la hoja de estilos
	JS   string             // ruta del script opcional (FR-018)
	OG   string             // URL absoluta de la imagen Open Graph (FR-026)
	Icon string             // ruta del favicon SVG
	// Tutoriales (specs/020-tutorials de debfactory).
	HasTuts   bool       // hay alguno: enlace en la navegación
	TutGroups []tutGroup // índice
	Tut       *tutView   // página de un tutorial
	PkgTuts   []tutRef   // los de un paquete, en su página
	// Página de un paquete (specs/021-package-pages de debfactory).
	Text    *catalog.Text    // sus textos en este idioma; nil si no tiene
	Related []*model.Package // relacionados
	Release string           // novedades de la versión, en upstream
	// NoIndex pide a los buscadores no indexar la página (sí seguir sus
	// enlaces): las de procedencia.
	NoIndex bool
	Title   string // <title> (FR-025)
	Gen     string // opentepache-site X.Y.Z (FR-018)
	Desc    string // meta descripción (FR-025)
	JSONLD  template.JS
}

// tableView es lo que recibe la plantilla pkgtable.
type tableView struct {
	Page page
	Pkgs []model.Package
	Cats bool
	Rel  string // ruta de packages/category/ relativa a la página
}

type alt struct {
	Lang, Name, Href string
	Current          bool
}

// Localized es un texto con el idioma en que está, si difiere del de la
// página (un paquete sin traducción muestra el inglés con lang="en").
type Localized struct {
	Text string
	Lang string
}

// LocalizedParas es una descripción en párrafos con su idioma.
type LocalizedParas struct {
	Paras []string
	Lang  string
}

// langRoot es la ruta de un idioma: el primero en la raíz, los demás bajo
// /<código>/.
func langRoot(lang string) string {
	if lang == Langs[0] {
		return "/"
	}
	return "/" + lang + "/"
}

// hashed es la ruta de un recurso con el hash de su contenido: inmutable
// (research D6).
func hashed(name, ext string, data []byte) string {
	sum := sha256.Sum256(data)
	return "assets/" + name + "." + hex.EncodeToString(sum[:])[:12] + ext
}

// Build genera el árbol completo del sitio desde m en out, que no debe
// existir o estar vacío (data-model §2). Escribe en un directorio temporal
// junto a out y lo renombra al terminar: nunca queda un árbol a medias. Con
// el mismo modelo produce los mismos bytes (FR-014).
func Build(m *model.Model, out string, opt Options) (err error) {
	if entries, err := os.ReadDir(out); err == nil && len(entries) > 0 {
		return siteErr("%s no está vacío", out)
	}
	strs, err := LoadI18n()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return siteErr("%v", err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(out), "."+filepath.Base(out)+".tmp-")
	if err != nil {
		return siteErr("%v", err)
	}
	defer func() {
		if err != nil {
			os.RemoveAll(tmp)
		}
	}()
	if err := os.Chmod(tmp, 0o755); err != nil {
		return siteErr("%v", err)
	}

	cssPath, jsPath, ogPath := hashed("site", ".css", styleCSS), hashed("site", ".js", scriptJS), hashed("og", ".png", ogPNG)
	iconPath := hashed("favicon", ".svg", faviconSVG)
	files := map[string][]byte{cssPath: styleCSS, jsPath: scriptJS, ogPath: ogPNG, iconPath: faviconSVG,
		"favicon.ico": faviconICO, "apple-touch-icon.png": appleTouchPNG}

	index, err := parse("index.html")
	if err != nil {
		return err
	}
	pkgTmpl, err := parse("package.html")
	if err != nil {
		return err
	}
	provTmpl, err := parse("provenance.html")
	if err != nil {
		return err
	}
	guideTmpl, err := parse("guide.html")
	if err != nil {
		return err
	}
	catalogTmpl, err := parse("catalog.html")
	if err != nil {
		return err
	}
	categoryTmpl, err := parse("category.html")
	if err != nil {
		return err
	}
	tutIndexTmpl, err := parse("tutorials.html")
	if err != nil {
		return err
	}
	tutTmpl, err := parse("tutorial.html")
	if err != nil {
		return err
	}
	m = withSummaries(m, opt.Catalog)
	tuts := published(m, opt.Tutorials, opt.Warn)
	for _, c := range m.CategoryIDs() {
		if !model.KnownCategory(c) && opt.Warn != nil {
			opt.Warn(fmt.Sprintf("categoría desconocida %q: se muestra con su identificador (actualiza opentepache-site)", c))
		}
	}
	for _, lang := range Langs {
		t := strs[lang]
		base := page{M: m, Lang: lang, T: t, I18n: strs, Home: langRoot(lang), CSS: "/" + cssPath, JS: "/" + jsPath, OG: m.URL + "/" + ogPath,
			Icon: "/" + iconPath, Gen: "opentepache-site " + opt.Version, HasTuts: len(tuts) > 0}
		home := base
		home.Self, home.Alt = langRoot(lang), alts(strs, lang, "")
		home.Title, home.Desc, home.JSONLD = homeSEO(m, t, lang)
		if err := render(files, index, home); err != nil {
			return err
		}
		catalog := base
		catalog.Self, catalog.Alt = langRoot(lang)+CatalogPath, alts(strs, lang, CatalogPath)
		catalog.Title, catalog.Desc, catalog.JSONLD = catalogSEO(m, t, lang)
		if err := render(files, catalogTmpl, catalog); err != nil {
			return err
		}
		for _, c := range m.CategoryIDs() {
			cp := base
			rel := CategoryPath(c)
			cp.Cat, cp.Pkgs = c, m.CategoryPackages(c)
			cp.Self, cp.Alt = langRoot(lang)+rel, alts(strs, lang, rel)
			cp.Title, cp.Desc, cp.JSONLD = categorySEO(m, t, lang, c, cp.Pkgs)
			if err := render(files, categoryTmpl, cp); err != nil {
				return err
			}
		}
		guide := base
		guide.Self, guide.Alt = langRoot(lang)+GuidePath, alts(strs, lang, GuidePath)
		guide.Title, guide.Desc, guide.JSONLD = guideSEO(m, t, lang)
		if err := render(files, guideTmpl, guide); err != nil {
			return err
		}
		if len(tuts) > 0 {
			if err := buildTutorials(files, m, tuts, strs, base, tutIndexTmpl, tutTmpl); err != nil {
				return err
			}
		}
		for i := range m.Packages {
			p := &m.Packages[i]
			if slices.Contains(model.ReservedNames, p.Name) || strings.ContainsAny(p.Name, "/\\") || p.Name == "" {
				return siteErr("nombre de paquete %q no válido para una ruta del sitio", p.Name)
			}
			pg := base
			rel := "packages/" + p.Name + "/"
			pg.P, pg.Self, pg.Alt = p, langRoot(lang)+rel, alts(strs, lang, rel)
			pg.PkgTuts = tutorialsOf(m, tuts, p.Name, lang)
			if e := opt.Catalog[p.Name]; e != nil {
				text, warn := e.In(lang), opt.Warn
				if lang != Langs[0] {
					warn = nil // un aviso por paquete, no por idioma
				}
				pg.Text, pg.Related = &text, relatedOf(m, p.Name, e, warn)
			}
			var cur *provView
			if len(p.Versions[0].ProvenanceFile) > 0 {
				cur = &provView{}
				if err := json.Unmarshal(p.Versions[0].ProvenanceFile, cur); err != nil {
					return siteErr("provenance.json de %s %s: %v", p.Name, p.Versions[0].Version, err)
				}
			}
			pg.Release = releaseURL(p, cur)
			pg.Title, pg.Desc, pg.JSONLD = packageSEO(m, p, t, lang)
			if err := render(files, pkgTmpl, pg); err != nil {
				return err
			}
			// Procedencia de cada versión (specs/009, T036).
			for j := range p.Versions {
				v := &p.Versions[j]
				if len(v.ProvenanceFile) == 0 {
					continue
				}
				var pv provView
				if err := json.Unmarshal(v.ProvenanceFile, &pv); err != nil {
					return siteErr("provenance.json de %s %s: %v", p.Name, v.Version, err)
				}
				vrel := rel + v.Version + "/"
				pp := pg
				pp.V, pp.Prov, pp.Self, pp.Alt = v, &pv, langRoot(lang)+vrel, alts(strs, lang, vrel)
				pp.Title = fmt.Sprintf(t["prov_title"], p.Name, v.Version)
				// Una por versión y casi iguales entre sí: fuera de los
				// resultados de búsqueda (la del paquete es la que se indexa),
				// pero se siguen sus enlaces y se pueden leer.
				pp.NoIndex = true
				pp.Desc, pp.JSONLD = provenanceSEO(m, p, v, t, lang, pp.Title)
				if err := render(files, provTmpl, pp); err != nil {
					return err
				}
				if lang == Langs[0] {
					files[vrel+"provenance.json"] = v.ProvenanceFile // byte a byte (su sha256 está en la auditoría)
				}
			}
		}
	}
	files["sitemap.xml"] = sitemap(m, tuts)
	files["robots.txt"] = robots(m)
	files["llms.txt"] = llms(m, strs[Langs[0]], tuts)
	js, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return siteErr("%v", err)
	}
	files[ModelFile] = append(js, '\n')

	assets := len(styleCSS) + len(scriptJS)
	for name, data := range files {
		if err := checkPath(name, opt); err != nil {
			return err
		}
		if strings.HasSuffix(name, ".html") && len(data)+assets > MaxPageBytes {
			return siteErr("%s pesa %d bytes con su CSS y su script; el máximo es %d (FR-022)", name, len(data)+assets, MaxPageBytes)
		}
		dst := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return siteErr("%v", err)
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return siteErr("%v", err)
		}
	}
	if err := os.Remove(out); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return siteErr("%v", err)
	}
	if err := os.Rename(tmp, out); err != nil {
		return siteErr("%v", err)
	}
	return nil
}

// checkPath rechaza las rutas que pisarían el repositorio APT (FR-016a) o un
// archivo subido a mano (Keep, FR-016c).
func checkPath(name string, opt Options) error {
	clean := path.Clean(name)
	if clean != name || strings.HasPrefix(name, "/") || strings.HasPrefix(name, "../") {
		return siteErr("ruta del sitio no válida: %q", name)
	}
	for _, d := range reservedDirs {
		if strings.HasPrefix(name, d) {
			return siteErr("la ruta %s pisaría el repositorio APT (%s)", name, d)
		}
	}
	if opt.Reserved[name] {
		return siteErr("la ruta %s pisaría el repositorio APT", name)
	}
	if slices.Contains(opt.Keep, name) {
		return siteErr("la ruta %s está en keep: se sube a mano y el sitio no la genera", name)
	}
	return nil
}

// alts devuelve la página rel (relativa a la raíz de cada idioma) en todos
// los idiomas.
func alts(strs map[string]Strings, cur, rel string) []alt {
	var out []alt
	for _, l := range Langs {
		out = append(out, alt{Lang: l, Name: strs[l]["lang_name"], Href: langRoot(l) + rel, Current: l == cur})
	}
	return out
}

func parse(name string) (*template.Template, error) {
	t, err := template.New(name).Option("missingkey=error").Funcs(funcs).
		ParseFS(templatesFS, "templates/base.html", "templates/rows.html", "templates/"+name)
	if err != nil {
		return nil, siteErr("plantilla %s: %v", name, err)
	}
	return t, nil
}

var funcs = template.FuncMap{
	// sourcesFile es el archivo .sources que escribe la portada.
	"sourcesFile": func() string { return model.SourcesFile },
	// ogLocale es el og:locale de un idioma del sitio.
	"ogLocale": func(lang string) string {
		if l, ok := ogLocales[lang]; ok {
			return l
		}
		return lang
	},
	// list arma una lista de textos en la plantilla.
	"list": func(v ...string) []string { return v },
	// t devuelve un texto fijo; una clave inexistente es un error de render.
	"t": func(s Strings, key string) (string, error) {
		v, ok := s[key]
		if !ok {
			return "", fmt.Errorf("falta la traducción %q", key)
		}
		return v, nil
	},
	"summary": func(p *model.Package, lang string) Localized {
		switch {
		case lang == "en":
			return Localized{Text: p.Summary.EN}
		case lang == "es" && p.Summary.ES != nil:
			return Localized{Text: *p.Summary.ES}
		}
		return Localized{Text: p.Summary.EN, Lang: "en"}
	},
	"description": func(p *model.Package, lang string) LocalizedParas {
		if lang == "es" && len(p.Description.ES) > 0 {
			return LocalizedParas{Paras: p.Description.ES}
		}
		if lang == "en" {
			return LocalizedParas{Paras: p.Description.EN}
		}
		return LocalizedParas{Paras: p.Description.EN, Lang: "en"}
	},
	"suitesOf": func(m *model.Model, distro string) []string {
		var out []string
		for _, s := range m.Repo.Suites {
			if s.Distro == distro {
				out = append(out, s.Name)
			}
		}
		return out
	},
	"has": func(list []string, v string) bool { return slices.Contains(list, v) },
	// fromSource son los paquetes cuya versión actual se compila desde el
	// código fuente (nivel 2: traen la orden para bajarlo).
	"fromSource": func(m *model.Model) []string {
		var out []string
		for _, p := range m.Packages {
			if len(p.Versions) > 0 && p.Versions[0].Source != "" {
				out = append(out, p.Name)
			}
		}
		return out
	},
	// examplePkg es el paquete de los ejemplos de la guía: el primero del
	// catálogo, para que cada orden se pueda copiar tal cual.
	"examplePkg": func(m *model.Model) string {
		if len(m.Packages) == 0 {
			return "neovim"
		}
		return m.Packages[0].Name
	},
	// table arma la tabla compacta del catálogo (rows.html): la página, los
	// paquetes y si cada fila muestra sus categorías.
	"table": func(pg page, pkgs []model.Package, cats bool, rel string) tableView {
		return tableView{Page: pg, Pkgs: pkgs, Cats: cats, Rel: rel}
	},
	"catIndex":   catIndex,
	"searchText": searchText,
	"catName":    catName,
	"guidePath":  func() string { return GuidePath },
	"guideSteps": func() []string { return GuideSteps },
	// key arma una clave de traducción: key "guide_" paso "_title".
	"key":   func(parts ...string) string { return strings.Join(parts, "") },
	"join":  strings.Join,
	"upper": strings.ToUpper,
	// suiteLabel es el nombre legible de una suite ("Debian 12").
	"suiteLabel": func(m *model.Model, name string) string {
		for _, s := range m.Repo.Suites {
			if s.Name == name {
				return s.Label
			}
		}
		return name
	},
	// tf es t con argumentos: el texto fijo es un formato de fmt (%s).
	"catLede": catLede,
	"tf": func(s Strings, key string, args ...any) (string, error) {
		v, ok := s[key]
		if !ok {
			return "", fmt.Errorf("falta la traducción %q", key)
		}
		return fmt.Sprintf(v, args...), nil
	},
	// sh pinta un bloque de órdenes como una terminal, sin cambiar su texto.
	"sh":          shell.HTML,
	"distroOf":    distroOf,
	"distroDate":  distroDate,
	"distroAlias": distroAlias,
	"size":        size,
	"kib":         func(n int64) string { return size(n * 1024) },
	"older": func(p *model.Package) []model.Version {
		if len(p.Versions) < 2 {
			return nil
		}
		return p.Versions[1:]
	},
}

func render(files map[string][]byte, t *template.Template, pg page) error {
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", pg); err != nil {
		return siteErr("render de %s: %v", pg.Self, err)
	}
	name := strings.TrimPrefix(pg.Self, "/") + "index.html"
	files[name] = buf.Bytes()
	return nil
}

// Digest es el SHA-256 de un árbol generado: rutas y contenido, en orden
// (data-model §3). Nombra <data>/site/<digest>/ y decide si hay algo que
// subir.
func Digest(dir string) (string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		names = append(names, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return "", err
	}
	slices.Sort(names)
	h := sha256.New()
	for _, n := range names {
		data, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(n)))
		if err != nil {
			return "", err
		}
		fs := sha256.Sum256(data)
		fmt.Fprintf(h, "%s\x00%x\n", n, fs)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// BuildDigest genera el sitio de m en parent/<digest>/ (research D5): lo
// construye en un temporal, calcula su digest y lo renombra. Si ya existe un
// árbol con ese digest, lo reutiliza. Conserva solo el resultante y el más
// reciente de los anteriores. Devuelve el directorio.
func BuildDigest(m *model.Model, parent string, opt Options) (string, error) {
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return "", siteErr("%v", err)
	}
	tmp, err := os.MkdirTemp(parent, ".build-")
	if err != nil {
		return "", siteErr("%v", err)
	}
	defer os.RemoveAll(tmp)
	out := filepath.Join(tmp, "site")
	if err := Build(m, out, opt); err != nil {
		return "", err
	}
	digest, err := Digest(out)
	if err != nil {
		return "", siteErr("%v", err)
	}
	dir := filepath.Join(parent, digest)
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		if err := os.Rename(out, dir); err != nil {
			return "", siteErr("%v", err)
		}
	}
	now := time.Now()
	os.Chtimes(dir, now, now)
	prune(parent, digest)
	return dir, nil
}

// prune borra los árboles de parent salvo keep y el más reciente de los demás.
func prune(parent, keep string) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return
	}
	type gen struct {
		name string
		mod  time.Time
	}
	var others []gen
	for _, e := range entries {
		if !e.IsDir() || e.Name() == keep || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if info, err := e.Info(); err == nil {
			others = append(others, gen{e.Name(), info.ModTime()})
		}
	}
	slices.SortFunc(others, func(a, b gen) int { return b.mod.Compare(a.mod) })
	for i, g := range others {
		if i > 0 {
			os.RemoveAll(filepath.Join(parent, g.name))
		}
	}
}

// Files lista los archivos de un árbol generado, relativos y en orden.
func Files(dir string) ([]string, error) {
	var names []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		names = append(names, filepath.ToSlash(rel))
		return nil
	})
	slices.Sort(names)
	return names, err
}

// provRun es el run de GitHub de una atestación o una prueba; en una versión
// ampliada puede no ser el de la publicación (specs/010, data-model §8).
type provRun struct {
	Repo   string `json:"repo"`
	Commit string `json:"commit"`
}

// Short es el commit abreviado.
func (r *provRun) Short() string {
	if len(r.Commit) > 7 {
		return r.Commit[:7]
	}
	return r.Commit
}

// provView es lo que la página de procedencia lee de provenance.json
// (data-model §8); el archivo se publica tal cual.
type provView struct {
	Upstream struct {
		Files map[string]string `json:"files"`
	} `json:"upstream"`
	ManifestCommit string `json:"manifest_commit"`
	RunURL         string `json:"run_url"`
	Attestations   []struct {
		Subject  string   `json:"subject"`
		Digest   string   `json:"digest"`
		RekorURL string   `json:"rekor_url"`
		Run      *provRun `json:"run"`
	} `json:"attestations"`
	Tests []struct {
		Suite  string   `json:"suite"`
		Arch   string   `json:"arch"`
		Status string   `json:"status"`
		Run    *provRun `json:"run"`
	} `json:"tests"`
	Run          *provRun `json:"run"`
	AuditSeq     int      `json:"audit_seq"`
	ExtendSeqs   []int    `json:"extend_seqs"`
	VerifiedByPC struct {
		Mode          string `json:"mode"`
		Attestations  bool   `json:"attestations"`
		Lintian       bool   `json:"lintian"`
		RebuildLevel1 bool   `json:"rebuild_level1"`
		TwoVariants   bool   `json:"two_variants"`
		SmokeAMD64    bool   `json:"smoke_amd64"`
	} `json:"verified_by_pc"`
	Supply []struct {
		Arch      string `json:"arch"`
		Signature struct {
			Type string `json:"type"`
			OK   bool   `json:"ok"`
		} `json:"signature"`
		Provenance struct {
			Present bool     `json:"present"`
			OK      bool     `json:"ok"`
			Kinds   []string `json:"kinds"` // slsa, release (vacío en informes anteriores)
		} `json:"provenance"`
		TarballVsTag *struct {
			Extra []string `json:"extra"`
		} `json:"tarball_vs_tag"`
		Toolchain *struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"toolchain"`
		Deps *struct {
			Count int `json:"count"`
		} `json:"deps"`
	} `json:"supply"`
}

// CheckPath es checkPath para quien sube o borra (internal/upload).
func CheckPath(name string, opt Options) error { return checkPath(name, opt) }

func siteErr(format string, args ...any) error {
	return fmt.Errorf("site: "+format, args...)
}
