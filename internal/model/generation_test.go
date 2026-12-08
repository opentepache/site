package model

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// writeGen deja en dir/public una generación gen-<serial> vigente con files.
func writeGen(t *testing.T, dir string, serial int, files map[string]string) {
	t.Helper()
	pub := filepath.Join(dir, "public")
	os.MkdirAll(pub, 0o755)
	name := fmt.Sprintf("gen-%d", serial)
	data, _ := json.Marshal(map[string]any{"name": name, "serial": serial, "files": files, "state_sha256": "x"})
	if err := os.WriteFile(filepath.Join(pub, name+".json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	os.Remove(filepath.Join(pub, "current"))
	if err := os.Symlink(name, filepath.Join(pub, "current")); err != nil {
		t.Fatal(err)
	}
}

// TestCurrent (T015): sin current no hay nada publicado; con current se lee
// el serial y todas las rutas de la generación, también las nuevas de la raíz.
func TestCurrent(t *testing.T) {
	dir := t.TempDir()
	if g, err := Current(dir); g != nil || err != nil {
		t.Fatalf("sin current: %v, %v", g, err)
	}
	writeGen(t, dir, 3, map[string]string{"dists/trixie/InRelease": "a", "debfactory.gpg": "b", "otro.gpg": "c"})
	g, err := Current(dir)
	if err != nil {
		t.Fatal(err)
	}
	if g.Serial != 3 || g.Name != "gen-3" {
		t.Errorf("generación = %+v", g)
	}
	r := g.Reserved()
	for _, p := range []string{"dists/trixie/InRelease", "debfactory.gpg", "otro.gpg"} {
		if !r[p] {
			t.Errorf("falta %s en las rutas reservadas", p)
		}
	}
}

func TestStaleError(t *testing.T) {
	if got := (&StaleError{Data: 2, Current: 3}).Error(); got != "site.json describe el serial 2 y la generación vigente es la 3 (ejecuta debfactory site export)" {
		t.Error(got)
	}
}
