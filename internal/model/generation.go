package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Generation es lo que la aplicación lee de la generación vigente
// (<data>/public/gen-N.json, data-model §2): su serial y las rutas del
// repositorio APT, que nunca genera, sube ni borra (FR-016a).
type Generation struct {
	Name   string            `json:"name"`
	Serial int               `json:"serial"`
	Files  map[string]string `json:"files"` // ruta relativa -> sha256
}

// Current lee la generación vigente de dataDir: <data>/public/current es un
// enlace a gen-N y gen-N.json la describe. Sin current devuelve nil (no hay
// nada publicado).
func Current(dataDir string) (*Generation, error) {
	pub := filepath.Join(dataDir, "public")
	name, err := os.Readlink(filepath.Join(pub, "current"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	name = filepath.Base(name)
	data, err := os.ReadFile(filepath.Join(pub, name+".json"))
	if err != nil {
		return nil, err
	}
	var g Generation
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("%s.json: %w", name, err)
	}
	if g.Name == "" {
		g.Name = name
	}
	return &g, nil
}

// Reserved son las rutas del repositorio de la generación: las de Files.
func (g *Generation) Reserved() map[string]bool {
	out := map[string]bool{KeyringFile: true}
	for p := range g.Files {
		out[p] = true
	}
	return out
}

// DataPath es el archivo de datos del sitio en <data> (contracts/site-data.md).
func DataPath(dataDir string) string { return filepath.Join(dataDir, "site", "site.json") }

// StaleError es un site.json que no describe la generación vigente, o que
// no existe (código de salida 4, contracts/cli.md).
type StaleError struct {
	Data, Current int // Data es -1 si site.json no existe
}

func (e *StaleError) Error() string {
	if e.Data < 0 {
		return fmt.Sprintf("site.json no existe; la generación vigente es la %d (ejecuta debfactory site export)", e.Current)
	}
	return fmt.Sprintf("site.json describe el serial %d y la generación vigente es la %d (ejecuta debfactory site export)", e.Data, e.Current)
}
