// Command opentepache-site genera y publica el sitio web de OpenTepache desde
// <data>/site/site.json (specs/011-site-app de debfactory, contracts/cli.md).
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	textcat "opentepache-site/catalog"
	"opentepache-site/internal/catalog"
	"opentepache-site/internal/config"
	"opentepache-site/internal/lock"
	"opentepache-site/internal/model"
	"opentepache-site/internal/render"
	"opentepache-site/internal/tutorial"
	"opentepache-site/internal/upload"
	"opentepache-site/internal/version"
	"opentepache-site/tutorials"
)

// Códigos de salida (contracts/cli.md).
const (
	exitOK     = 0
	exitFail   = 1 // fallo al generar o subir
	exitUsage  = 2 // uso incorrecto o configuración inválida
	exitBusy   = 3 // <data>/lock tomado
	exitStale  = 4 // site.json atrasado o ausente
	exitSchema = 5 // schema no soportado
)

// usageError es un error de uso o de configuración (código 2).
type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

const usage = `uso:
  opentepache-site publish  [--data DIR] [--dest NAME] [--dry-run] [--config FILE]
  opentepache-site preview  --in site.json --out DIR
  opentepache-site tutorials --in site.json
  opentepache-site catalog  --in site.json
  opentepache-site serve    --dir DIR [--addr 127.0.0.1:8080]
  opentepache-site version`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

// run ejecuta una orden y devuelve su código de salida. Los errores van a
// stderr en una línea, la última.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	err := dispatch(ctx, args, stdout, stderr)
	if err == nil {
		return exitOK
	}
	fmt.Fprintf(stderr, "opentepache-site: %v\n", err)
	var se *model.SchemaError
	var st *model.StaleError
	var ue usageError
	switch {
	case errors.As(err, &ue):
		return exitUsage
	case errors.Is(err, lock.ErrBusy):
		return exitBusy
	case errors.As(err, &st):
		return exitStale
	case errors.As(err, &se):
		return exitSchema
	}
	return exitFail
}

func dispatch(ctx context.Context, args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return usageError{"falta la orden\n" + usage}
	}
	cmd, args := args[0], args[1:]
	fs := flag.NewFlagSet(cmd, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	parse := func() error {
		if err := fs.Parse(args); err != nil {
			return usageError{fmt.Sprintf("%s: %v", cmd, err)}
		}
		if fs.NArg() != 0 {
			return usageError{cmd + " no admite argumentos: " + strings.Join(fs.Args(), " ")}
		}
		return nil
	}
	switch cmd {
	case "version":
		if err := parse(); err != nil {
			return err
		}
		fmt.Fprintln(stdout, version.Version)
		return nil
	case "publish":
		cfgPath := fs.String("config", config.DefaultPath, "configuración")
		data := fs.String("data", "", "<data> (por defecto, data de la configuración)")
		dest := fs.String("dest", "", "destino (por defecto, default de la configuración)")
		dry := fs.Bool("dry-run", false, "genera y dice qué subiría y borraría, sin escribir en el destino")
		if err := parse(); err != nil {
			return err
		}
		cfg, err := config.Load(*cfgPath)
		if err != nil {
			return usageError{err.Error()}
		}
		if *data != "" {
			cfg.Data = *data
		}
		if *dest == "" {
			*dest = cfg.Default
		}
		if _, ok := cfg.Destinations[*dest]; !ok {
			return usageError{fmt.Sprintf("destino desconocido %q (destinations de %s)", *dest, *cfgPath)}
		}
		return publish(ctx, cfg, *dest, *dry, stdout, stderr)
	case "preview":
		in := fs.String("in", "", "site.json")
		out := fs.String("out", "", "directorio del sitio (nuevo o vacío)")
		if err := parse(); err != nil {
			return err
		}
		if *in == "" || *out == "" {
			return usageError{"preview necesita --in FILE y --out DIR"}
		}
		m, err := model.Read(*in)
		if err != nil {
			return err
		}
		tuts, err := tutorial.Load(tutorials.FS, render.Langs)
		if err != nil {
			return err
		}
		texts, err := catalog.Load(textcat.FS)
		if err != nil {
			return err
		}
		if err := render.Build(m, *out, render.Options{Version: version.Version, Reserved: render.DefaultReserved(), Warn: warn(stderr), Tutorials: tuts, Catalog: texts}); err != nil {
			return err
		}
		fmt.Fprintln(stdout, *out)
		return nil
	case "tutorials":
		// Los que se probaron con una versión distinta de la publicada
		// (specs/020-tutorials de debfactory, FR-019).
		in := fs.String("in", "", "site.json")
		if err := parse(); err != nil {
			return err
		}
		if *in == "" {
			return usageError{"tutorials necesita --in FILE"}
		}
		m, err := model.Read(*in)
		if err != nil {
			return err
		}
		tuts, err := tutorial.Load(tutorials.FS, render.Langs)
		if err != nil {
			return err
		}
		stale := render.StaleTutorials(m, tuts)
		for _, s := range stale {
			fmt.Fprintf(stdout, "%s: %s probado con %s, publicada %s (revisado el %s)\n", s.ID, s.Package, s.Tested, s.Current, s.Updated)
		}
		fmt.Fprintf(stdout, "%d tutoriales, %d paquetes por revisar\n", len(tuts), len(stale))
		return nil
	case "catalog":
		// Los paquetes sin textos y los que se comprobaron con una versión
		// distinta de la publicada (specs/021-package-pages de debfactory).
		in := fs.String("in", "", "site.json")
		if err := parse(); err != nil {
			return err
		}
		if *in == "" {
			return usageError{"catalog necesita --in FILE"}
		}
		m, err := model.Read(*in)
		if err != nil {
			return err
		}
		texts, err := catalog.Load(textcat.FS)
		if err != nil {
			return err
		}
		stale, missing := render.StaleCatalog(m, texts)
		for _, p := range missing {
			fmt.Fprintf(stdout, "%s: sin textos\n", p)
		}
		for _, s := range stale {
			fmt.Fprintf(stdout, "%s: comprobado con %s, publicada %s\n", s.Package, s.Tested, s.Current)
		}
		fmt.Fprintf(stdout, "%d paquetes, %d sin textos, %d por revisar\n", len(m.Packages), len(missing), len(stale))
		return nil
	case "serve":
		dir := fs.String("dir", "", "árbol generado")
		addr := fs.String("addr", "127.0.0.1:8080", "dirección, solo loopback")
		if err := parse(); err != nil {
			return err
		}
		return serve(ctx, *dir, *addr, stdout)
	}
	return usageError{"orden desconocida: " + cmd + "\n" + usage}
}

// publish es la orden del flujo, del temporizador y del mantenedor
// (contracts/cli.md): bloqueo → generación vigente → site.json → render →
// subida → registro.
func publish(ctx context.Context, cfg *config.Config, destName string, dry bool, stdout, stderr io.Writer) error {
	release, err := lock.Acquire(cfg.Data)
	if err != nil {
		return err
	}
	defer release()
	gen, err := model.Current(cfg.Data)
	if err != nil {
		return err
	}
	if gen == nil {
		fmt.Fprintln(stdout, "site: no hay ninguna generación publicada; nada que generar")
		return nil
	}
	m, err := model.Read(model.DataPath(cfg.Data))
	if errors.Is(err, os.ErrNotExist) {
		return &model.StaleError{Data: -1, Current: gen.Serial}
	}
	if err != nil {
		return err
	}
	if m.Serial != gen.Serial {
		return &model.StaleError{Data: m.Serial, Current: gen.Serial}
	}
	tuts, err := tutorial.Load(tutorials.FS, render.Langs)
	if err != nil {
		return err
	}
	texts, err := catalog.Load(textcat.FS)
	if err != nil {
		return err
	}
	opt := render.Options{Version: version.Version, Reserved: gen.Reserved(), Keep: cfg.Keep, Warn: warn(stderr), Tutorials: tuts, Catalog: texts}
	dir, err := render.BuildDigest(m, filepath.Join(cfg.Data, "site"), opt)
	if err != nil {
		return err
	}
	dest := cfg.Destinations[destName]
	res, err := upload.Upload(ctx, upload.Params{DataDir: cfg.Data, DestName: destName, Dest: dest, Cache: cfg.CacheControl,
		SiteDir: dir, Serial: m.Serial, DryRun: dry, Opt: opt, AppVersion: version.Version, DataSchema: m.Schema, Log: stderr})
	if err != nil {
		return err
	}
	by := "opentepache-site " + version.Version
	switch {
	case res.Unchanged:
		fmt.Fprintf(stdout, "site: serial %d sin cambios en %s; nada que subir (%s)\n", m.Serial, destName, by)
		return nil
	case dry:
		fmt.Fprintf(stdout, "site: serial %d; %s: subiría %d, borraría %d (--dry-run) (%s)\n", m.Serial, destName, res.Uploaded, res.Deleted, by)
		return nil
	}
	checkKeep(ctx, dest.PublicURL, cfg.Keep, stderr)
	pages, largest := pageStats(dir)
	fmt.Fprintf(stdout, "site: serial %d, %d páginas, %d KB la mayor; %s: subidas %d, borradas %d (%s)\n",
		m.Serial, pages, (largest+1023)/1024, destName, res.Uploaded, res.Deleted, by)
	return nil
}

// httpClient es el cliente de checkKeep; las pruebas usan el de httptest.
var httpClient = &http.Client{Timeout: 10 * time.Second}

// checkKeep pide con HEAD cada archivo de keep y avisa si no responde 200
// (contracts/cli.md). Nunca cambia el código de salida.
func checkKeep(ctx context.Context, publicURL string, keep []string, stderr io.Writer) {
	for _, k := range keep {
		url := strings.TrimSuffix(publicURL, "/") + "/" + k
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
		if err != nil {
			continue
		}
		resp, err := httpClient.Do(req)
		if err != nil {
			fmt.Fprintf(stderr, "aviso: %s: %v\n", url, err)
			continue
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			fmt.Fprintf(stderr, "aviso: %s responde %d; es un archivo de keep y se sube a mano\n", url, resp.StatusCode)
		}
	}
}

// pageStats cuenta las páginas del árbol y el tamaño de la mayor.
func pageStats(dir string) (pages, largest int) {
	names, _ := render.Files(dir)
	for _, n := range names {
		if !strings.HasSuffix(n, ".html") {
			continue
		}
		pages++
		if info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(n))); err == nil && int(info.Size()) > largest {
			largest = int(info.Size())
		}
	}
	return pages, largest
}

// serve sirve un árbol generado, solo en loopback.
func serve(ctx context.Context, dir, addr string, stdout io.Writer) error {
	if dir == "" {
		return usageError{"serve necesita --dir DIR"}
	}
	host, _, err := net.SplitHostPort(addr)
	if ip := net.ParseIP(host); err != nil || (host != "localhost" && (ip == nil || !ip.IsLoopback())) {
		return usageError{fmt.Sprintf("serve solo escucha en loopback (--addr %q)", addr)}
	}
	srv := &http.Server{Addr: addr, Handler: http.FileServer(http.Dir(dir)), ReadHeaderTimeout: 10 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	fmt.Fprintf(stdout, "sirviendo %s en http://%s/\n", dir, addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

// warn escribe un aviso de la generación en stderr, con el prefijo de la
// orden.
func warn(w io.Writer) func(string) {
	return func(s string) { fmt.Fprintf(w, "opentepache-site: aviso: %s\n", s) }
}
