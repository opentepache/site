package lock

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// TestAcquire (T014): con el bloqueo tomado por otro descriptor (como otro
// proceso), Acquire devuelve ErrBusy sin esperar; libre, lo toma y lo suelta.
func TestAcquire(t *testing.T) {
	dir := t.TempDir()
	f, err := os.OpenFile(filepath.Join(dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(dir); !errors.Is(err, ErrBusy) {
		t.Fatalf("err = %v, quería ErrBusy", err)
	}
	f.Close() // suelta el flock
	release, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	release()
	release, err = Acquire(dir)
	if err != nil {
		t.Fatalf("no se soltó: %v", err)
	}
	release()
}
