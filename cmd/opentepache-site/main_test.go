package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"opentepache-site/internal/version"
)

// pc es un <data> de prueba con una generación vigente, site.json, un
// destino local y su config.yaml.
type pc struct {
	data, remote, cfg string
}

func newPC(t *testing.T, serial int, keepURL string) *pc {
	t.Helper()
	if _, err := os.Stat("/usr/bin/rclone"); err != nil {
		t.Skip("rclone no está instalado")
	}
	p := &pc{data: t.TempDir(), remote: t.TempDir()}
	pub := filepath.Join(p.data, "public")
	os.MkdirAll(pub, 0o755)
	gen, _ := json.Marshal(map[string]any{"name": "gen-1", "serial": serial,
		"files": map[string]string{"debfactory.gpg": "a", "dists/trixie/InRelease": "b"}})
	os.WriteFile(filepath.Join(pub, "gen-1.json"), gen, 0o644)
	os.Symlink("gen-1", filepath.Join(pub, "current"))
	fixture, err := os.ReadFile("../../testdata/site/site.json")
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(p.data, "site"), 0o755)
	os.WriteFile(filepath.Join(p.data, "site", "site.json"), fixture, 0o644)
	if keepURL == "" {
		keepURL = "https://apt.example.org"
	}
	cfg := fmt.Sprintf("data: %s\ndestinations:\n  r2:\n    remote: \"%s\"\n    public_url: \"%s\"\ndefault: r2\nkeep:\n  - BingSiteAuth.xml\n",
		p.data, ":local:"+p.remote, keepURL)
	p.cfg = filepath.Join(t.TempDir(), "config.yaml")
	os.WriteFile(p.cfg, []byte(cfg), 0o600)
	return p
}

func (p *pc) publish(t *testing.T, extra ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = run(context.Background(), append([]string{"publish", "--config", p.cfg}, extra...), &out, &errb)
	return code, out.String(), errb.String()
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}

// TestPublish (T018): sube, repite sin cambios, y las líneas de resumen.
func TestPublish(t *testing.T) {
	version.Version = "1.2.3"
	p := newPC(t, 1, "")
	code, out, errs := p.publish(t, "--dry-run")
	if code != 0 || !strings.Contains(lastLine(out), "; r2: subiría ") || !strings.Contains(out, "(opentepache-site 1.2.3)") {
		t.Fatalf("dry-run: %d %q %q", code, out, errs)
	}
	if _, err := os.Stat(filepath.Join(p.remote, "index.html")); err == nil {
		t.Fatal("--dry-run subió la portada")
	}
	code, out, errs = p.publish(t)
	if code != 0 || !strings.HasPrefix(lastLine(out), "site: serial 1, ") || !strings.Contains(out, "KB la mayor; r2: subidas ") ||
		!strings.HasSuffix(lastLine(out), "(opentepache-site 1.2.3)") {
		t.Fatalf("publish: %d %q %q", code, out, errs)
	}
	page, err := os.ReadFile(filepath.Join(p.remote, "index.html"))
	if err != nil || !strings.Contains(string(page), `content="opentepache-site 1.2.3"`) {
		t.Fatalf("portada: %v", err)
	}
	code, out, _ = p.publish(t)
	if code != 0 || lastLine(out) != "site: serial 1 sin cambios en r2; nada que subir (opentepache-site 1.2.3)" {
		t.Errorf("sin cambios: %d %q", code, out)
	}
}

func TestPublishNothing(t *testing.T) {
	p := newPC(t, 1, "")
	os.Remove(filepath.Join(p.data, "public", "current"))
	code, out, _ := p.publish(t)
	if code != 0 || lastLine(out) != "site: no hay ninguna generación publicada; nada que generar" {
		t.Errorf("%d %q", code, out)
	}
}

// TestExitCodes: 2, 3, 4 y 5 (contracts/cli.md).
func TestExitCodes(t *testing.T) {
	t.Run("uso", func(t *testing.T) {
		var out, errb bytes.Buffer
		if code := run(context.Background(), []string{"publish", "--config", "/no/existe.yaml"}, &out, &errb); code != 2 {
			t.Errorf("código %d", code)
		}
		if code := run(context.Background(), []string{"nada"}, &out, &errb); code != 2 {
			t.Errorf("orden desconocida: código %d", code)
		}
	})
	t.Run("bloqueo", func(t *testing.T) {
		p := newPC(t, 1, "")
		f, _ := os.OpenFile(filepath.Join(p.data, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
		defer f.Close()
		syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		code, _, errs := p.publish(t)
		if code != 3 || !strings.Contains(errs, "hay una operación en curso") {
			t.Errorf("%d %q", code, errs)
		}
	})
	t.Run("atrasado", func(t *testing.T) {
		p := newPC(t, 2, "")
		code, _, errs := p.publish(t)
		if code != 4 || !strings.Contains(errs, "serial 1 y la generación vigente es la 2") {
			t.Errorf("%d %q", code, errs)
		}
		os.Remove(filepath.Join(p.data, "site", "site.json"))
		if code, _, errs = p.publish(t); code != 4 || !strings.Contains(errs, "site.json no existe") {
			t.Errorf("sin site.json: %d %q", code, errs)
		}
	})
	t.Run("schema", func(t *testing.T) {
		p := newPC(t, 1, "")
		path := filepath.Join(p.data, "site", "site.json")
		data, _ := os.ReadFile(path)
		os.WriteFile(path, bytes.Replace(data, []byte(`"schema": 1`), []byte(`"schema": 99`), 1), 0o644)
		code, _, errs := p.publish(t)
		if code != 5 || !strings.Contains(lastLine(errs), "schema 99 no soportado") {
			t.Errorf("%d %q", code, errs)
		}
	})
}

// TestKeepCheck: tras subir, un archivo de keep que no responde 200 es un
// aviso, no un fallo.
func TestKeepCheck(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodHead {
			t.Errorf("método %s", r.Method)
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	// config.yaml exige https; rewrite manda las peticiones al servidor http
	// de prueba.
	p := newPC(t, 1, "https://apt.example.org")
	saved := httpClient
	httpClient = &http.Client{Transport: rewrite{srv.URL}}
	defer func() { httpClient = saved }()
	code, _, errs := p.publish(t)
	if code != 0 || !strings.Contains(errs, "BingSiteAuth.xml responde 404") {
		t.Errorf("%d %q", code, errs)
	}
}

// rewrite manda toda petición al servidor de prueba.
type rewrite struct{ base string }

func (r rewrite) RoundTrip(req *http.Request) (*http.Response, error) {
	u := r.base + req.URL.Path
	nr, _ := http.NewRequestWithContext(req.Context(), req.Method, u, nil)
	return http.DefaultTransport.RoundTrip(nr)
}

// TestPreview: genera desde cualquier site.json, sin <data>.
func TestPreview(t *testing.T) {
	out := filepath.Join(t.TempDir(), "site")
	var stdout, stderr bytes.Buffer
	if code := run(context.Background(), []string{"preview", "--in", "../../testdata/site/site.json", "--out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("%d %s", code, stderr.String())
	}
	if _, err := os.Stat(filepath.Join(out, "packages", "bob", "index.html")); err != nil {
		t.Error(err)
	}
}

func TestServeLoopback(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{"serve", "--dir", ".", "--addr", "0.0.0.0:8080"}, &out, &errb); code != 2 {
		t.Errorf("código %d", code)
	}
}

func TestVersion(t *testing.T) {
	version.Version = "9.9.9"
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{"version"}, &out, &errb); code != 0 || out.String() != "9.9.9\n" {
		t.Errorf("%d %q", code, out.String())
	}
}
