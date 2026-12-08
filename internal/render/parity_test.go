//go:build parity

package render

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// TestParity (SC-004, specs/011-site-app de debfactory): para los fixtures
// del contrato, el árbol de esta aplicación es igual byte a byte al de
// `debfactory site build` en el commit de testdata/parity/debfactory.version,
// salvo la meta generator y la versión en el pie. Necesita git y Go; con
// DEBFACTORY_SRC (un clon de debfactory) no usa la red para el código.
func TestParity(t *testing.T) {
	commit, err := os.ReadFile("../../testdata/parity/debfactory.version")
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "debfactory")
	sh := func(dir string, name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s %v: %v\n%s", name, args, err, out)
		}
	}
	rev := strings.TrimSpace(string(commit))
	if local := os.Getenv("DEBFACTORY_SRC"); local != "" {
		os.MkdirAll(src, 0o755)
		sh(src, "sh", "-c", `git -C "$0" archive "$1" | tar -x`, local, rev)
	} else {
		sh(filepath.Dir(src), "git", "clone", "--quiet", "--filter=blob:none", "https://github.com/opentepache/debfactory", src)
		sh(src, "git", "checkout", "--quiet", rev)
	}
	bin := filepath.Join(t.TempDir(), "debfactory")
	sh(src, "go", "build", "-o", bin, "./cmd/debfactory")

	strip := regexp.MustCompile(`<meta name="generator" content="opentepache-site [^"]*">\n| · opentepache-site [^<]*`)
	for _, fixture := range []string{"site.json", "level2.json"} {
		in, _ := filepath.Abs(filepath.Join("..", "..", "testdata", "site", fixture))
		want := filepath.Join(t.TempDir(), "debfactory-site")
		sh(".", bin, "site", "build", "--in", in, "--out", want)
		got := build(t, loadFixture(t, fixture))

		wantFiles, _ := Files(want)
		gotFiles, _ := Files(got)
		if strings.Join(wantFiles, "\n") != strings.Join(gotFiles, "\n") {
			t.Errorf("%s: archivos distintos:\ndebfactory: %v\naplicación: %v", fixture, wantFiles, gotFiles)
			continue
		}
		for _, n := range wantFiles {
			a, _ := os.ReadFile(filepath.Join(want, n))
			b, _ := os.ReadFile(filepath.Join(got, n))
			if !bytes.Equal(a, strip.ReplaceAll(b, nil)) {
				t.Errorf("%s: %s es distinto", fixture, n)
			}
		}
	}
}
