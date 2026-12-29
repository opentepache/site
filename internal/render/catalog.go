package render

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"opentepache-site/internal/catalog"
	"opentepache-site/internal/model"
)

// withSummaries copia la lista de paquetes de m y pone en cada uno el resumen
// en español de sus textos, que tiene preferencia sobre el del manifiesto
// (specs/021-package-pages de debfactory, D1). No modifica m.
func withSummaries(m *model.Model, entries map[string]*catalog.Entry) *model.Model {
	c := *m
	c.Packages = slices.Clone(m.Packages)
	for i := range c.Packages {
		if e := entries[c.Packages[i].Name]; e != nil {
			c.Packages[i].Summary.ES = &e.ES.Summary
		}
	}
	return &c
}

// relatedOf son los relacionados de un paquete que siguen en el catálogo.
func relatedOf(m *model.Model, name string, e *catalog.Entry, warn func(string)) []*model.Package {
	var out []*model.Package
	for _, r := range e.Related {
		if p := findPackage(m, r); p != nil {
			out = append(out, p)
		} else if warn != nil {
			warn(fmt.Sprintf("catalog/%s.yaml: el relacionado %s no está en el catálogo; se omite", name, r))
		}
	}
	return out
}

// distroRow es lo que trae la distribución en una suite, para la tabla de
// disponibilidad: Known es falso si no se ha podido consultar.
type distroRow struct {
	Known, Included bool
	Version         string
}

func distroOf(m *model.Model, p *model.Package, suite string) distroRow {
	for _, s := range m.Repo.Suites {
		if s.Name == suite && m.DistroChecked[s.Distro] != "" {
			v, ok := p.Distro[suite]
			return distroRow{Known: true, Included: ok, Version: v.Version}
		}
	}
	return distroRow{}
}

// distroDate es la fecha más antigua de las consultas a las distribuciones, o
// "" si no hay datos y la tabla no lleva esa columna.
func distroDate(m *model.Model) string {
	if len(m.DistroChecked) == 0 {
		return ""
	}
	return slices.Min(slices.Collect(maps.Values(m.DistroChecked)))
}

// distroAlias es el nombre del paquete en las distribuciones, si es otro.
func distroAlias(p *model.Package) string {
	for _, v := range p.Distro {
		if v.Package != p.Name {
			return v.Package
		}
	}
	return ""
}

var releaseRE = regexp.MustCompile(`^https://github\.com/([^/]+/[^/]+)/(?:releases/download|archive/refs/tags)/([^/]+?)(?:/|\.tar\.gz$|\.zip$)`)

// releaseURL son las novedades de la versión: el release del que salieron los
// archivos o, si no se puede saber, la lista de releases.
func releaseURL(p *model.Package, pv *provView) string {
	if p.Upstream == "" {
		return ""
	}
	base := "https://github.com/" + p.Upstream + "/releases"
	if pv != nil {
		for _, u := range slices.Sorted(maps.Keys(pv.Upstream.Files)) {
			if m := releaseRE.FindStringSubmatch(u); m != nil && strings.EqualFold(m[1], p.Upstream) {
				return base + "/tag/" + m[2]
			}
		}
	}
	return base
}

// size es un tamaño legible, con prefijos decimales como los de apt.
func size(bytes int64) string {
	switch {
	case bytes >= 10e6:
		return fmt.Sprintf("%.0f MB", float64(bytes)/1e6)
	case bytes >= 1e6:
		return fmt.Sprintf("%.1f MB", float64(bytes)/1e6)
	}
	return fmt.Sprintf("%d kB", (bytes+999)/1000)
}

// StaleCatalog lista los paquetes cuyos textos se comprobaron con otra versión
// que la publicada, y los que no tienen textos.
func StaleCatalog(m *model.Model, entries map[string]*catalog.Entry) (stale []Stale, missing []string) {
	for _, p := range m.Packages {
		e := entries[p.Name]
		switch {
		case e == nil:
			missing = append(missing, p.Name)
		case e.Checked != p.Versions[0].Upstream:
			stale = append(stale, Stale{ID: p.Name, Package: p.Name, Tested: e.Checked, Current: p.Versions[0].Upstream})
		}
	}
	return stale, missing
}
