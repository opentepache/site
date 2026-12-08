package upload

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"opentepache-site/internal/config"
	"opentepache-site/internal/render"
)

// params devuelve una subida al destino "local", un directorio vacío
// (rclone acepta una ruta local como remoto).
func params(t *testing.T, siteDir string, serial int) (Params, string) {
	t.Helper()
	if _, err := os.Stat("/usr/bin/rclone"); err != nil {
		t.Skip("rclone no está instalado")
	}
	remote := t.TempDir()
	return Params{DataDir: t.TempDir(), DestName: "local", Dest: config.Destination{Remote: remote},
		SiteDir: siteDir, Serial: serial, Opt: render.Options{Reserved: render.DefaultReserved()},
		AppVersion: "1.2.3", DataSchema: 1}, remote
}

// tree escribe un sitio mínimo con los archivos dados.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, filepath.FromSlash(name)))
	return err == nil
}

func TestUpload(t *testing.T) {
	ctx := context.Background()
	v1 := tree(t, map[string]string{
		"assets/site.aaa.css": "a", "index.html": "home 1", "packages/bob/index.html": "bob",
		"packages/old/index.html": "old", "site.json": "{}",
	})
	p, remote := params(t, v1, 1)

	// Orden: tras la fase assets, los estilos están y las páginas todavía no.
	var seen []string
	Hook = func(phase string) error {
		seen = append(seen, phase)
		if phase == PhaseAssets && (!exists(remote, "assets/site.aaa.css") || exists(remote, "index.html")) {
			t.Error("assets no se subió antes que las páginas")
		}
		return nil
	}
	res, err := Upload(ctx, p)
	Hook = nil
	if err != nil {
		t.Fatal(err)
	}
	if res.Unchanged || res.Uploaded != 5 || res.Deleted != 0 || strings.Join(seen, ",") != "assets,pages" {
		t.Errorf("primera subida = %+v, fases %v", res, seen)
	}
	rec, _ := ReadRecord(p.DataDir, "local")
	if rec == nil || rec.Serial != 1 || len(rec.Files) != 5 || rec.Digest == "" || rec.AppVersion != "1.2.3" || rec.DataSchema != 1 {
		t.Fatalf("registro = %+v", rec)
	}

	// El mismo árbol no sube nada.
	if res, err := Upload(ctx, p); err != nil || !res.Unchanged {
		t.Errorf("sin cambios = %+v, %v", res, err)
	}

	// v2: cambia la portada y el CSS, desaparece old. Borrado diferido: old y
	// el CSS viejo siguen en el destino tras esta subida.
	p.SiteDir, p.Serial = tree(t, map[string]string{
		"assets/site.bbb.css": "b", "index.html": "home 2", "packages/bob/index.html": "bob", "site.json": "{}",
	}), 2
	if res, err = Upload(ctx, p); err != nil {
		t.Fatal(err)
	}
	if res.Uploaded != 2 || res.Deleted != 0 || !exists(remote, "packages/old/index.html") || !exists(remote, "assets/site.aaa.css") {
		t.Errorf("v2 = %+v", res)
	}
	// v3: ahora sí se borra lo que salió en v2.
	p.SiteDir, p.Serial = tree(t, map[string]string{
		"assets/site.bbb.css": "b", "index.html": "home 3", "packages/bob/index.html": "bob", "site.json": "{}",
	}), 3
	if res, err = Upload(ctx, p); err != nil {
		t.Fatal(err)
	}
	if res.Deleted != 2 || exists(remote, "packages/old/index.html") || exists(remote, "assets/site.aaa.css") ||
		!exists(remote, "assets/site.bbb.css") {
		t.Errorf("v3 = %+v", res)
	}
	if body, _ := os.ReadFile(filepath.Join(remote, "index.html")); string(body) != "home 3" {
		t.Errorf("portada = %q", body)
	}
}

// TestUploadFailure: si falla antes de terminar las páginas, el registro no
// cambia y la siguiente subida repite (FR-013).
func TestUploadFailure(t *testing.T) {
	p, _ := params(t, tree(t, map[string]string{"assets/site.a.css": "a", "index.html": "1"}), 1)
	Hook = func(phase string) error {
		if phase == PhaseAssets {
			return errors.New("corte simulado")
		}
		return nil
	}
	_, err := Upload(context.Background(), p)
	Hook = nil
	if err == nil {
		t.Fatal("se esperaba error")
	}
	if rec, _ := ReadRecord(p.DataDir, "local"); rec != nil {
		t.Fatalf("no debería haber registro: %+v", rec)
	}
	res, err := Upload(context.Background(), p)
	if err != nil || res.Unchanged || res.Uploaded != 2 {
		t.Errorf("reintento = %+v, %v", res, err)
	}
}

func TestUploadRcloneError(t *testing.T) {
	p, _ := params(t, tree(t, map[string]string{"index.html": "x"}), 1)
	p.Dest.Remote = "noexiste:bucket"
	_, err := Upload(context.Background(), p)
	if err == nil || !strings.Contains(err.Error(), "local: rclone:") {
		t.Errorf("error = %v", err)
	}
}

// seed deja en el registro de p un sitio anterior con previous.
func seed(t *testing.T, p Params, previous map[string]string) {
	t.Helper()
	if err := writeRecord(p.DataDir, p.DestName, &Record{Schema: 1, Digest: "viejo",
		Files: map[string]string{"index.html": "0"}, PreviousFiles: previous}); err != nil {
		t.Fatal(err)
	}
}

// TestRepoPathInRecord (FR-016a): una ruta del repositorio en el registro,
// por prefijo o porque está en files de gen-N.json, hace fallar la subida sin
// tocar el destino.
func TestRepoPathInRecord(t *testing.T) {
	for _, bad := range []string{"dists/trixie/InRelease", "pool/main/b/bob.deb", "debfactory.gpg", "otro.gpg"} {
		site := tree(t, map[string]string{"index.html": "x"})
		p, remote := params(t, site, 1)
		p.Opt.Reserved["otro.gpg"] = true
		seed(t, p, map[string]string{bad: "0"})
		os.MkdirAll(filepath.Dir(filepath.Join(remote, bad)), 0o755)
		os.WriteFile(filepath.Join(remote, bad), []byte("repo"), 0o644)
		_, err := Upload(context.Background(), p)
		if err == nil || !strings.Contains(err.Error(), "ruta del repositorio APT") {
			t.Errorf("%s: err = %v", bad, err)
		}
		if !exists(remote, bad) || exists(remote, "index.html") {
			t.Errorf("%s: se tocó el destino", bad)
		}
	}
}

// TestRepoPathInTree (FR-016a, FR-016c): un árbol con una ruta del
// repositorio o de keep no se sube.
func TestRepoPathInTree(t *testing.T) {
	for _, bad := range []string{"otro.gpg", "BingSiteAuth.xml"} {
		p, remote := params(t, tree(t, map[string]string{"index.html": "x", bad: "y"}), 1)
		p.Opt.Reserved["otro.gpg"] = true
		p.Opt.Keep = []string{"BingSiteAuth.xml"}
		if _, err := Upload(context.Background(), p); err == nil {
			t.Errorf("%s: se esperaba error", bad)
		}
		if exists(remote, "index.html") {
			t.Errorf("%s: se subió algo", bad)
		}
	}
}

// TestProtected (FR-016c): los archivos protegidos y los de keep nunca se
// borran, aunque salgan del árbol, y se avisa.
func TestProtected(t *testing.T) {
	p, remote := params(t, tree(t, map[string]string{"index.html": "x"}), 1)
	p.Opt.Keep = []string{"BingSiteAuth.xml"}
	var log bytes.Buffer
	p.Log = &log
	seed(t, p, map[string]string{"robots.txt": "0", "favicon.ico": "0", "BingSiteAuth.xml": "0", "viejo.html": "0"})
	for _, f := range []string{"robots.txt", "favicon.ico", "BingSiteAuth.xml", "viejo.html"} {
		os.WriteFile(filepath.Join(remote, f), []byte("x"), 0o644)
	}
	res, err := Upload(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if res.Deleted != 1 || len(res.Kept) != 3 || exists(remote, "viejo.html") {
		t.Errorf("resultado = %+v", res)
	}
	for _, f := range []string{"robots.txt", "favicon.ico", "BingSiteAuth.xml"} {
		if !exists(remote, f) {
			t.Errorf("se borró %s", f)
		}
		if !strings.Contains(log.String(), f+" está protegido") {
			t.Errorf("no se avisó de %s", f)
		}
	}
}

// TestOldRecord: el registro del generador interno de debfactory, sin
// app_version ni data_schema, se lee y se continúa.
func TestOldRecord(t *testing.T) {
	p, _ := params(t, tree(t, map[string]string{"index.html": "x"}), 2)
	os.MkdirAll(filepath.Join(p.DataDir, "sync"), 0o700)
	old := `{"schema": 1, "serial": 1, "digest": "d", "files": {"index.html": "0", "viejo.html": "0"}, "previous_files": null, "time": "2026-12-01T00:00:00Z"}`
	os.WriteFile(RecordPath(p.DataDir, "local"), []byte(old), 0o600)
	res, err := Upload(context.Background(), p)
	if err != nil || res.Uploaded != 1 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	rec, _ := ReadRecord(p.DataDir, "local")
	if rec.PreviousFiles["viejo.html"] != "0" || rec.AppVersion != "1.2.3" {
		t.Errorf("registro = %+v", rec)
	}
}

// TestDryRun (FR-006): no escribe en el destino ni en el registro.
func TestDryRun(t *testing.T) {
	p, remote := params(t, tree(t, map[string]string{"index.html": "x", "assets/a.css": "a"}), 1)
	p.DryRun = true
	var log bytes.Buffer
	p.Log = &log
	res, err := Upload(context.Background(), p)
	if err != nil || res.Uploaded != 2 {
		t.Fatalf("res = %+v, err = %v", res, err)
	}
	if exists(remote, "index.html") {
		t.Error("--dry-run subió algo")
	}
	if rec, _ := ReadRecord(p.DataDir, "local"); rec != nil {
		t.Error("--dry-run escribió el registro")
	}
	if !strings.Contains(log.String(), "  index.html") {
		t.Errorf("--dry-run no lista los archivos:\n%s", log.String())
	}
}

func TestDeletions(t *testing.T) {
	last := &Record{Files: map[string]string{"a": "1", "b": "1"}, PreviousFiles: map[string]string{"a": "0", "c": "0", "d": "0"},
		Pending: []string{"e"}}
	got := Deletions(map[string]string{"a": "2", "d": "1"}, last)
	if strings.Join(got, ",") != "c,e" {
		t.Errorf("borrados = %v", got)
	}
	if Deletions(map[string]string{}, nil) != nil {
		t.Error("sin registro no se borra nada")
	}
}
