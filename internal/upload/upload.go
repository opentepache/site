// Package upload sube el árbol del sitio a un destino con rclone, por fases y
// con borrado diferido, y lleva el registro <data>/sync/<dest>.site.json
// (specs/006-repo-website de debfactory, research D5 y D6; specs/011-site-app,
// research D7 y data-model §5). Es SyncSite de debfactory, más la protección
// de las rutas del repositorio APT y de los archivos protegidos.
package upload

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"opentepache-site/internal/config"
	"opentepache-site/internal/render"
)

// Fases de la subida: los recursos con hash (inmutables) antes que las
// páginas que los usan, y el borrado diferido al final.
const (
	PhaseAssets = "assets"
	PhasePages  = "pages"
	PhaseDelete = "delete"
)

// Record es lo último subido del sitio a un destino. Los campos de la fase
// 006 no cambian; AppVersion y DataSchema son nuevos y opcionales, así que el
// registro del generador interno de debfactory se lee y se continúa.
type Record struct {
	Schema        int               `json:"schema"`
	Serial        int               `json:"serial"`
	Digest        string            `json:"digest"`
	Files         map[string]string `json:"files"`             // ruta -> sha256 del sitio subido
	PreviousFiles map[string]string `json:"previous_files"`    // el anterior
	Pending       []string          `json:"pending,omitempty"` // borrados calculados aún sin hacer
	Time          time.Time         `json:"time"`
	AppVersion    string            `json:"app_version,omitempty"` // FR-018
	DataSchema    int               `json:"data_schema,omitempty"`
}

// Params es una subida.
type Params struct {
	DataDir    string
	DestName   string
	Dest       config.Destination
	Cache      config.CacheControl
	SiteDir    string
	Serial     int
	DryRun     bool
	Opt        render.Options // Reserved y Keep: lo que nunca se toca
	AppVersion string
	DataSchema int
	Log        io.Writer // stderr
}

// Result resume una subida.
type Result struct {
	Unchanged bool
	Uploaded  int // archivos nuevos o cambiados
	Deleted   int
	Kept      []string // borrados descartados por protegidos (FR-016c)
}

// RecordPath es el registro del sitio de un destino.
func RecordPath(dataDir, dest string) string {
	return filepath.Join(dataDir, "sync", dest+".site.json")
}

// ReadRecord lee el registro; nil si nunca se subió.
func ReadRecord(dataDir, dest string) (*Record, error) {
	data, err := os.ReadFile(RecordPath(dataDir, dest))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var r Record
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("%s: %w", RecordPath(dataDir, dest), err)
	}
	return &r, nil
}

func writeRecord(dataDir, dest string, r *Record) error {
	p := RecordPath(dataDir, dest)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, _ := json.MarshalIndent(r, "", "  ")
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

// Deletions es lo que se borra al subir cur: lo del sitio anterior al último
// que ya no está ni en el último ni en el actual, más lo pendiente.
func Deletions(cur map[string]string, last *Record) []string {
	if last == nil {
		return nil
	}
	set := map[string]bool{}
	for p := range last.PreviousFiles {
		set[p] = true
	}
	for _, p := range last.Pending {
		set[p] = true
	}
	var out []string
	for p := range set {
		if _, ok := cur[p]; ok {
			continue
		}
		if _, ok := last.Files[p]; ok {
			continue
		}
		out = append(out, p)
	}
	slices.Sort(out)
	return out
}

// checkRecord falla si el registro tiene una ruta del repositorio APT: un
// registro así borraría el repositorio (FR-016a). Solo se comprueba lo que
// sale del registro; los archivos de keep o protegidos se filtran después.
func checkRecord(r *Record, opt render.Options) error {
	if r == nil {
		return nil
	}
	repoPath := func(p string) bool {
		return strings.HasPrefix(p, "dists/") || strings.HasPrefix(p, "pool/") || opt.Reserved[p]
	}
	var paths []string
	for p := range r.Files {
		paths = append(paths, p)
	}
	for p := range r.PreviousFiles {
		paths = append(paths, p)
	}
	paths = append(paths, r.Pending...)
	slices.Sort(paths)
	for _, p := range paths {
		if repoPath(p) {
			return fmt.Errorf("el registro de subida tiene %s, una ruta del repositorio APT; no se sube ni se borra nada", p)
		}
	}
	return nil
}

// Protected dice si una ruta nunca se borra (FR-016c).
func Protected(p string, keep []string) bool {
	return slices.Contains(render.Protected, p) || slices.Contains(keep, p)
}

// Upload sube p.SiteDir (generado por render.BuildDigest) a p.Dest: primero
// assets/, después las páginas y site.json, y al final el borrado diferido.
// El registro se escribe al terminar las páginas; si algo falla antes, la
// siguiente subida ve un digest distinto y vuelve a subir. Si el digest
// coincide con el registro y no hay borrados pendientes, no sube nada. Quien
// llama MUST tener <data>/lock tomado.
func Upload(ctx context.Context, p Params) (*Result, error) {
	fail := func(format string, args ...any) error {
		return fmt.Errorf("%s: "+format, append([]any{p.DestName}, args...)...)
	}
	log := p.Log
	if log == nil {
		log = io.Discard
	}
	digest, err := render.Digest(p.SiteDir)
	if err != nil {
		return nil, fail("%v", err)
	}
	names, err := render.Files(p.SiteDir)
	if err != nil {
		return nil, fail("%v", err)
	}
	cur := map[string]string{}
	for _, n := range names {
		if err := render.CheckPath(n, p.Opt); err != nil {
			return nil, fail("%v", err)
		}
		data, err := os.ReadFile(filepath.Join(p.SiteDir, filepath.FromSlash(n)))
		if err != nil {
			return nil, fail("%v", err)
		}
		sum := sha256.Sum256(data)
		cur[n] = hex.EncodeToString(sum[:])
	}
	last, err := ReadRecord(p.DataDir, p.DestName)
	if err != nil {
		return nil, fail("%v", err)
	}
	if err := checkRecord(last, p.Opt); err != nil {
		return nil, fail("%v", err)
	}
	if last != nil && last.Digest == digest && len(last.Pending) == 0 {
		return &Result{Unchanged: true}, nil
	}
	if !p.DryRun {
		if err := checkRclone(); err != nil {
			return nil, err
		}
	}

	var assets, pages []string
	res := &Result{}
	for _, n := range names {
		if last == nil || last.Files[n] != cur[n] {
			res.Uploaded++
		}
		if strings.HasPrefix(n, "assets/") {
			assets = append(assets, n)
		} else {
			pages = append(pages, n)
		}
	}
	var gone []string
	for _, g := range Deletions(cur, last) {
		if Protected(g, p.Opt.Keep) {
			res.Kept = append(res.Kept, g)
			fmt.Fprintf(log, "%s: %s está protegido; no se borra\n", p.DestName, g)
			continue
		}
		gone = append(gone, g)
	}
	res.Deleted = len(gone)
	phases := []struct {
		name  string
		files []string
		cache string
	}{
		{PhaseAssets, assets, p.Cache.Immutable},
		{PhasePages, pages, p.Cache.Mutable},
		{PhaseDelete, gone, ""},
	}
	for _, ph := range phases {
		dry := ""
		if p.DryRun {
			dry = " (--dry-run)"
		}
		fmt.Fprintf(log, "%s: sitio %-6s %4d archivos%s\n", p.DestName, ph.name, len(ph.files), dry)
		if p.DryRun {
			for _, f := range ph.files {
				fmt.Fprintf(log, "  %s\n", f)
			}
			continue
		}
		if len(ph.files) == 0 && ph.name != PhasePages {
			continue
		}
		if len(ph.files) > 0 {
			if err := runBatch(ctx, p.DestName, p.Dest, p.SiteDir, ph.name, ph.cache, ph.files); err != nil {
				return nil, err
			}
		}
		switch ph.name {
		case PhasePages:
			rec := &Record{Schema: 1, Serial: p.Serial, Digest: digest, Files: cur, Pending: gone,
				Time: time.Now().UTC().Truncate(time.Second), AppVersion: p.AppVersion, DataSchema: p.DataSchema}
			if last != nil {
				rec.PreviousFiles = last.Files
				if last.Digest == digest {
					rec.PreviousFiles = last.PreviousFiles
				}
			}
			if err := writeRecord(p.DataDir, p.DestName, rec); err != nil {
				return nil, fail("%v", err)
			}
			last = rec
		case PhaseDelete:
			last.Pending = nil
			if err := writeRecord(p.DataDir, p.DestName, last); err != nil {
				return nil, fail("%v", err)
			}
		}
		if Hook != nil {
			if err := Hook(ph.name); err != nil {
				return nil, err
			}
		}
	}
	return res, nil
}

// Hook, si no es nil, se llama tras cada fase; solo lo usan las pruebas para
// simular un fallo.
var Hook func(phase string) error
