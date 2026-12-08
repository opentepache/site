package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const valid = `data: /srv/debfactory/data
destinations:
  r2:
    remote: "r2:debfactory-apt"
    public_url: "https://apt.opentepache.org"
default: r2
keep:
  - googlef57dfebf1575ae7f.html
  - BingSiteAuth.xml
cache_control:
  immutable: "public, max-age=31536000, immutable"
  mutable: "public, max-age=60"
`

func write(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

// TestLoad (T017): el ejemplo de data-model §4 se lee completo.
func TestLoad(t *testing.T) {
	c, err := Load(write(t, valid))
	if err != nil {
		t.Fatal(err)
	}
	if c.Destinations["r2"].Remote != "r2:debfactory-apt" || len(c.Keep) != 2 || c.CacheControl.Mutable != "public, max-age=60" {
		t.Errorf("config = %+v", c)
	}
}

func TestLoadRejects(t *testing.T) {
	for name, tc := range map[string]struct{ old, new, want string }{
		"clave desconocida": {"default: r2", "default: r2\nmax_page_kb: 200", "max_page_kb"},
		"default ajeno":     {"default: r2", "default: otro", "default"},
		"cache por destino": {`    public_url: "https://apt.opentepache.org"`, "    public_url: \"https://apt.opentepache.org\"\n    cache_control: true", "cache_control"},
		"keep generado":     {"  - BingSiteAuth.xml", "  - robots.txt", "keep"},
		"keep con ruta":     {"  - BingSiteAuth.xml", "  - dists/x", "keep"},
		"remote sin :":      {`"r2:debfactory-apt"`, `"debfactory-apt"`, "remote"},
		"data relativa":     {"data: /srv/debfactory/data", "data: data", "data"},
	} {
		_, err := Load(write(t, strings.Replace(valid, tc.old, tc.new, 1)))
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
