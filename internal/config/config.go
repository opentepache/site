// Package config lee la configuración de opentepache-site en la PC,
// /srv/debfactory/site/config.yaml (specs/011-site-app de debfactory,
// data-model §4). Vive en la PC, no en el repositorio de paquetes: cambiarla
// no requiere PR.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// DefaultPath es la configuración que usan el flujo y el temporizador.
const DefaultPath = "/srv/debfactory/site/config.yaml"

// Config es config.yaml.
type Config struct {
	Data         string                 `yaml:"data"` // <data>; --data lo cambia
	Destinations map[string]Destination `yaml:"destinations"`
	Default      string                 `yaml:"default"` // destino de publish sin --dest
	// Keep son archivos de la raíz subidos a mano (verificaciones de
	// buscadores): nunca se generan ni se borran (FR-016c).
	Keep         []string     `yaml:"keep"`
	CacheControl CacheControl `yaml:"cache_control"`
}

// Destination es un remoto de rclone. El nombre MUST ser el de
// repo.destinations en debfactory: el registro de subida se llama por él.
type Destination struct {
	Remote    string `yaml:"remote"`     // "r2:debfactory-apt"
	PublicURL string `yaml:"public_url"` // "https://apt.opentepache.org"
}

// CacheControl son los encabezados de cada fase; vacíos, no se envían.
type CacheControl struct {
	Immutable string `yaml:"immutable"` // assets/ con hash
	Mutable   string `yaml:"mutable"`   // páginas
}

var (
	destNameRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	// Protegidos que genera el sitio: no pueden ir en keep (render.Protected).
	generated = []string{"favicon.ico", "apple-touch-icon.png", "robots.txt"}
)

// Load lee y valida path. Rechaza claves desconocidas.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &Config{}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	if err := c.validate(); err != nil {
		return nil, fmt.Errorf("%s: %v", path, err)
	}
	return c, nil
}

func (c *Config) validate() error {
	if c.Data == "" || !strings.HasPrefix(c.Data, "/") {
		return errors.New("data: MUST ser una ruta absoluta")
	}
	if len(c.Destinations) == 0 {
		return errors.New("destinations: hace falta al menos uno")
	}
	for name, d := range c.Destinations {
		if !destNameRe.MatchString(name) {
			return fmt.Errorf("destinations.%s: nombre no válido", name)
		}
		if d.Remote == "" || !strings.Contains(d.Remote, ":") {
			return fmt.Errorf("destinations.%s.remote: MUST ser un remoto de rclone (nombre:ruta)", name)
		}
		if !strings.HasPrefix(d.PublicURL, "https://") {
			return fmt.Errorf("destinations.%s.public_url: MUST empezar con https://", name)
		}
	}
	if _, ok := c.Destinations[c.Default]; !ok {
		return fmt.Errorf("default: %q no está en destinations", c.Default)
	}
	for _, k := range c.Keep {
		if k == "" || strings.Contains(k, "/") || path.Clean(k) != k || strings.HasPrefix(k, ".") {
			return fmt.Errorf("keep: %q MUST ser un archivo de la raíz", k)
		}
		if slices.Contains(generated, k) {
			return fmt.Errorf("keep: %q lo genera el sitio y ya está protegido", k)
		}
	}
	return nil
}
