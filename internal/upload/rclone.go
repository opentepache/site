package upload

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"regexp"
	"strings"

	"opentepache-site/internal/config"
)

// runBatch sube (o borra, en la fase delete) una lista explícita de archivos
// con rclone: nunca `rclone sync` sobre la raíz del bucket, que comparte con
// el repositorio APT (research D7). La salida se filtra: nunca se muestran
// credenciales.
func runBatch(ctx context.Context, destName string, dest config.Destination, srcDir, phase, cache string, files []string) error {
	list, err := os.CreateTemp("", "opentepache-site-*")
	if err != nil {
		return err
	}
	defer os.Remove(list.Name())
	list.WriteString(strings.Join(files, "\n") + "\n")
	list.Close()
	var args []string
	if phase == PhaseDelete {
		args = []string{"delete", "--files-from", list.Name(), dest.Remote}
	} else {
		args = []string{"copy", "--files-from", list.Name(), "--skip-links", "--checksum", "--no-traverse"}
		if cache != "" {
			args = append(args, "--header-upload", "Cache-Control: "+cache)
		}
		args = append(args, srcDir, dest.Remote)
	}
	cmd := exec.CommandContext(ctx, "rclone", args...)
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Run(); err != nil {
		lines := errorLines(out.Bytes())
		if len(lines) == 0 {
			lines = []string{err.Error()}
		}
		return errors.New(destName + ": rclone: " + strings.Join(lines, "; "))
	}
	return nil
}

// checkRclone falla si falta rclone.
func checkRclone() error {
	if _, err := exec.LookPath("rclone"); err != nil {
		return errors.New("falta rclone en el PATH (sudo apt install rclone)")
	}
	return nil
}

var (
	errorLine = regexp.MustCompile(`(?i)error|fail`)
	keyValue  = regexp.MustCompile(`(?i)(passphrase|secret_access_key|access_key_id|token)(["']?\s*[:=]\s*|\s+)("[^"]*"|'[^']*'|\S+)`)
)

// errorLines son las líneas de error de b sin secretos (como redact.Lines de
// debfactory).
func errorLines(b []byte) []string {
	var out []string
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimRight(l, "\r")
		if strings.TrimSpace(l) == "" || !errorLine.MatchString(l) || strings.Contains(strings.ToUpper(l), "PRIVATE KEY") {
			continue
		}
		out = append(out, keyValue.ReplaceAllString(l, "${1}${2}***"))
	}
	return out
}
