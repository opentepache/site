// Package lock toma <data>/lock, el mismo bloqueo de publicación que usa
// debfactory (repo.Acquire): flock exclusivo y sin esperar (specs/011-site-app
// de debfactory, research D4).
package lock

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// ErrBusy indica que otra operación tiene el bloqueo (código de salida 3).
var ErrBusy = errors.New("hay una operación en curso")

// Acquire toma <dataDir>/lock sin esperar. Devuelve ErrBusy (envuelto) si
// otro proceso lo tiene.
func Acquire(dataDir string) (release func(), err error) {
	f, err := os.OpenFile(filepath.Join(dataDir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, fmt.Errorf("%w sobre %s", ErrBusy, dataDir)
		}
		return nil, err
	}
	return func() {
		syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		f.Close()
	}, nil
}
