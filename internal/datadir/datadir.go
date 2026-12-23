// Package datadir owns the folder where CubeTrail keeps its local data.
package datadir

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// ErrInUse means another CubeTrail process is using the same folder.
var ErrInUse = errors.New("o CubeTrail já está aberto com esta pasta de dados")

// Dir is a data folder locked for this process.
type Dir struct {
	path string
	lock *os.File
}

// Open creates the folder if needed and locks it. The lock matters because startup
// recovery would otherwise mark work of a running process as interrupted.
func Open(path string) (*Dir, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, fmt.Errorf("criar pasta de dados: %w", err)
	}
	lock, err := os.OpenFile(filepath.Join(path, "ade.lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("abrir trava da pasta de dados: %w", err)
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrInUse
		}
		return nil, fmt.Errorf("travar pasta de dados: %w", err)
	}
	return &Dir{path: path, lock: lock}, nil
}

// Join returns a path inside the data folder.
func (d *Dir) Join(elements ...string) string {
	return filepath.Join(append([]string{d.path}, elements...)...)
}

// Close releases the lock.
func (d *Dir) Close() error { return d.lock.Close() }
