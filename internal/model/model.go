// Package model lee el archivo de datos del sitio, site.json (schema 1), que
// exporta debfactory en <data>/site/site.json (specs/011-site-app de
// debfactory, contracts/site-data.md), y describe la generación vigente del
// repositorio APT (data-model §2). Los tipos son los de internal/site de
// debfactory: un cambio incompatible sube Schema.
package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
)

// Model es el contenido completo del sitio (site.json, data-model.md §1). Es
// el único insumo de Build: las plantillas no leen manifiestos ni estado.
type Model struct {
	Schema   int       `json:"schema"`
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	Source   string    `json:"source"` // repositorio de paquetes en GitHub (pie)
	Serial   int       `json:"serial"`
	Updated  string    `json:"updated"` // fecha UTC YYYY-MM-DD de la publicación más reciente
	Repo     Repo      `json:"repo"`
	Commands Commands  `json:"commands"`
	Packages []Package `json:"packages"`
	// Derivatives son distribuciones basadas en una suite soportada que el
	// sitio nombra (site.derivatives de la configuración; specs/015 de
	// debfactory, research D3). No se compilan ni se prueban aparte.
	Derivatives []Derivative `json:"derivatives,omitempty"`
	// DistroChecked es la fecha de la última consulta correcta de las
	// versiones de cada distribución (specs/021-package-pages de debfactory).
	DistroChecked map[string]string `json:"distro_checked,omitempty"`
}

// Derivative es una distribución derivada basada en una suite: "Linux Mint
// 22" usa los paquetes de noble.
type Derivative struct {
	Name    string `json:"name"`    // "Linux Mint"
	Version string `json:"version"` // "22"
	Suite   string `json:"suite"`   // una de repo.suites
	Label   string `json:"label"`   // "Linux Mint 22"
}

// DerivativesOf son las derivadas basadas en una suite, en el orden de la
// configuración.
func (m *Model) DerivativesOf(suite string) []Derivative {
	var out []Derivative
	for _, d := range m.Derivatives {
		if d.Suite == suite {
			out = append(out, d)
		}
	}
	return out
}

// Categories es la lista cerrada de categorías, en el orden en que el sitio
// las presenta. Es la copia de manifest.Categories de debfactory: si cambia en
// un repositorio, cambia en el otro en el mismo ciclo, primero aquí
// (specs/015-site-catalog de debfactory, contracts/site-data.md).
var Categories = []string{"terminal", "shell", "editors", "tui", "files", "git", "ci",
	"containers", "programming", "system", "web", "security"}

// CategoryIDs son las categorías con al menos un paquete, en el orden de
// Categories y después las que esta versión no conoce, por nombre.
func (m *Model) CategoryIDs() []string {
	used := map[string]bool{}
	for _, p := range m.Packages {
		for _, c := range p.Categories {
			used[c] = true
		}
	}
	var out, unknown []string
	for _, c := range Categories {
		if used[c] {
			out = append(out, c)
			delete(used, c)
		}
	}
	for c := range used {
		unknown = append(unknown, c)
	}
	slices.Sort(unknown)
	return append(out, unknown...)
}

// CategoryPackages son los paquetes de una categoría, en el orden del
// catálogo.
func (m *Model) CategoryPackages(id string) []Package {
	var out []Package
	for _, p := range m.Packages {
		if slices.Contains(p.Categories, id) {
			out = append(out, p)
		}
	}
	return out
}

// KnownCategory dice si una categoría está en la lista cerrada.
func KnownCategory(id string) bool { return slices.Contains(Categories, id) }

// categoryID es un identificador de categoría válido como segmento de ruta.
var categoryID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Repo describe el repositorio APT.
type Repo struct {
	Suites        []Suite  `json:"suites"`
	Architectures []string `json:"architectures"`
	Component     string   `json:"component"`
	Keyring       Keyring  `json:"keyring"`
	// OwnSuffix da nombre a la suite propia de cada suite (<suite>-<sufijo>),
	// con la que se piden los paquetes del repositorio frente a los de la
	// distribución (prioridad como backports).
	OwnSuffix string `json:"own_suffix"`
}

// Suite es una suite soportada, tal como la describe la configuración
// (specs/007-configurable-suites, data-model §1).
type Suite struct {
	Name     string `json:"name"`
	Distro   string `json:"distro"`   // debian | ubuntu
	Label    string `json:"label"`    // "Debian 14 (testing)", "Ubuntu 24.04"
	Version  string `json:"version"`  // "14", "24.04"
	Catchall bool   `json:"catchall"` // recibe cualquier versión de su distribución que no coincida con otra
}

// Keyring es la llave pública del repositorio.
type Keyring struct {
	Path         string   `json:"path"`         // relativa a la URL del repositorio
	InstalledAs  string   `json:"installed_as"` // ruta en la máquina del usuario
	Fingerprints []string `json:"fingerprints"` // llaves maestras, agrupadas como gpg
}

// Commands son los bloques que el visitante copia (research D8).
type Commands struct {
	Detect Command `json:"detect"` // detecta la suite (FR-002)
	// Suites tiene una orden por suite, con la suite escrita tal cual, en el
	// orden de la configuración: se lee sin saber shell.
	Suites []SuiteCommand `json:"suites"`
	Verify Command        `json:"verify"`
	Remove Command        `json:"remove"`
}

// SuiteCommand agrega el repositorio para una suite concreta.
type SuiteCommand struct {
	Suite  string `json:"suite"`
	Distro string `json:"distro"`
	Label  string `json:"label"` // "Debian 13", "Ubuntu 24.04"
	Command
}

// Command es un bloque de comandos; Step es su data-debfactory-step.
type Command struct {
	Step   string `json:"step"`
	Script string `json:"script"`
}

// Package es un paquete publicado.
type Package struct {
	Name        string      `json:"name"`
	Summary     Text        `json:"summary"`
	Description Paragraphs  `json:"description"`
	License     string      `json:"license"`
	Homepage    string      `json:"homepage"`
	Upstream    string      `json:"upstream"` // owner/repo en GitHub
	Excluded    []Exclusion `json:"excluded"`
	// ExcludedArches son las arquitecturas que el manifiesto excluye, con su
	// motivo (specs/009, constitución 1.9.0).
	ExcludedArches []ArchExclusion `json:"excluded_arches,omitempty"`
	Install        string          `json:"install"`
	// InstallOwn instala el del repositorio aunque la distribución tenga un
	// paquete con el mismo nombre: una orden por suite (OwnInstall).
	InstallOwn []OwnCmd  `json:"install_own"`
	Versions   []Version `json:"versions"` // de mayor a menor; la primera es la actual
	// Embedded son las copias embebidas declaradas en el manifiesto
	// (constitución VII, 1.16.0): el sitio MUST mostrarlas.
	Embedded []Embedded `json:"embedded,omitempty"`
	// Categories son las del manifiesto, en el orden de Categories
	// (specs/015-site-catalog de debfactory, research D1). Vacío en un
	// site.json anterior a esa fase o si el paquete no tiene manifiesto.
	Categories []string `json:"categories,omitempty"`
	// Contents es lo que instala la versión actual y Distro, lo que trae cada
	// distribución por suite (specs/021-package-pages de debfactory,
	// contracts/site-data.md). Vacíos en un site.json anterior.
	Contents *Contents                `json:"contents,omitempty"`
	Distro   map[string]DistroVersion `json:"distro,omitempty"`
}

// Contents es lo que instala un paquete en la arquitectura Arch.
type Contents struct {
	Arch        string   `json:"arch"`
	Commands    []string `json:"commands"`
	Completions []string `json:"completions"` // bash, fish, zsh
	ManPages    int      `json:"man_pages"`
	Depends     []string `json:"depends"`
	Download    int64    `json:"download"`  // bytes del .deb
	Installed   int64    `json:"installed"` // KiB
}

// DistroVersion es el paquete equivalente de la distribución en una suite.
// Version vacía: lo incluye con una numeración propia.
type DistroVersion struct {
	Package string `json:"package"`
	Version string `json:"version"`
}

// Embedded es una copia embebida de una biblioteca en el binario oficial: la
// biblioteca, su versión y la versión upstream del manifiesto que la declara
// (solo se muestra si es la publicada).
type Embedded struct {
	Library  string `json:"library"`
	Version  string `json:"version"`
	Upstream string `json:"upstream"`
}

// EmbeddedIn devuelve las copias embebidas declaradas para la versión
// upstream dada.
func (p Package) EmbeddedIn(upstream string) []Embedded {
	var out []Embedded
	for _, e := range p.Embedded {
		if e.Upstream == upstream {
			out = append(out, e)
		}
	}
	return out
}

// Text es un texto en inglés con su traducción opcional al español.
type Text struct {
	EN string  `json:"en"`
	ES *string `json:"es"`
}

// Paragraphs es una descripción en párrafos, en inglés y opcionalmente en
// español.
type Paragraphs struct {
	EN []string `json:"en"`
	ES []string `json:"es"`
}

// Exclusion es una suite excluida por el manifiesto, con su motivo.
type Exclusion struct {
	Suite  string `json:"suite"`
	Reason string `json:"reason"`
}

// ArchExclusion es una arquitectura excluida por el manifiesto, con su motivo.
type ArchExclusion struct {
	Arch   string `json:"arch"`
	Reason string `json:"reason"`
}

// Version es una versión publicada de un paquete.
type Version struct {
	Version       string   `json:"version"`
	Upstream      string   `json:"upstream"`
	Published     string   `json:"published"` // fecha UTC YYYY-MM-DD
	Suites        []string `json:"suites"`
	Architectures []string `json:"architectures"`
	Available     string   `json:"available"` // "Debian 12, 13, sid · Ubuntu 24.04, 26.04"
	Missing       string   `json:"missing"`   // suites soportadas donde no está: "Debian 12"
	Install       string   `json:"install"`
	// Nivel 2 (specs/008-source-builds, research D13): la versión de cada
	// suite (lleva su sufijo) y la orden para bajar el código fuente.
	SuiteVersions map[string]string `json:"suite_versions,omitempty"`
	Source        string            `json:"source,omitempty"`
	// ProvenanceFile es provenance.json de la versión, byte a byte como en
	// <data> (su sha256 está en la auditoría; specs/009 T035/T036). El sitio
	// lo publica en packages/<p>/<versión>/provenance.json y lo muestra.
	ProvenanceFile []byte `json:"provenance_file,omitempty"`
}

// SuiteVersion es la versión del paquete en una suite.
func (v Version) SuiteVersion(suite string) string {
	if sv, ok := v.SuiteVersions[suite]; ok {
		return sv
	}
	return v.Version
}

// Constantes de la fase 002 de debfactory (docs/usuario.md del repositorio
// de paquetes).
const (
	KeyringFile = "debfactory.gpg"
	SourcesFile = "/etc/apt/sources.list.d/debfactory.sources"
)

// OwnCmd es la orden que instala el paquete de este repositorio en una suite
// aunque la distribución tenga uno con el mismo nombre, con su nombre visible.
type OwnCmd struct {
	Suite string `json:"suite"`
	Label string `json:"label"` // "Debian 13", "Ubuntu 24.04"
	Cmd   string `json:"cmd"`
}

// Schema es la versión de site.json que entiende esta versión de la
// aplicación.
const Schema = 1

// ReservedNames son nombres de paquete que chocan con rutas del sitio:
// assets/, es/ y guide/ en la raíz, y category en packages/category/, las
// páginas de categoría. Es la copia de manifest.ReservedNames de debfactory:
// si cambia en un repositorio, cambia en el otro en el mismo ciclo
// (contracts/site-data.md).
var ReservedNames = []string{"assets", "es", "guide", "category"}

// SchemaError es un site.json con un schema que esta versión no entiende
// (código de salida 5, contracts/cli.md).
type SchemaError struct{ Got int }

func (e *SchemaError) Error() string {
	return fmt.Sprintf("site.json: schema %d no soportado (esta versión entiende: %d)", e.Got, Schema)
}

// Read lee y valida site.json. Los campos desconocidos se ignoran (cambio
// compatible); un schema distinto de Schema es un *SchemaError.
func Read(path string) (*Model, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse es Read sobre bytes.
func Parse(data []byte) (*Model, error) {
	var head struct {
		Schema int `json:"schema"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("site.json: %v", err)
	}
	if head.Schema != Schema {
		return nil, &SchemaError{Got: head.Schema}
	}
	m := &Model{}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, fmt.Errorf("site.json: %v", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}

// Validate comprueba lo que el render necesita: URL y nombres de paquete
// válidos como ruta del sitio y no reservados.
func (m *Model) Validate() error {
	if m.URL == "" {
		return errors.New("site.json: url está vacía")
	}
	for _, p := range m.Packages {
		if p.Name == "" || strings.ContainsAny(p.Name, "/\\") || p.Name == "." || p.Name == ".." {
			return fmt.Errorf("site.json: nombre de paquete %q no válido para una ruta del sitio", p.Name)
		}
		if slices.Contains(ReservedNames, p.Name) {
			return fmt.Errorf("site.json: el paquete %q usa un nombre reservado por el sitio", p.Name)
		}
		for _, c := range p.Categories {
			if !categoryID.MatchString(c) {
				return fmt.Errorf("site.json: el paquete %q tiene una categoría %q no válida para una ruta del sitio", p.Name, c)
			}
		}
	}
	return nil
}
