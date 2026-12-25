package datadir

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestOpenAllowsOnlyOneOwner(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data")
	first, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(path); !errors.Is(err, ErrInUse) {
		t.Fatalf("got %v, want ErrInUse", err)
	}
	if err := first.Close(); err != nil {
		t.Fatal(err)
	}
	second, err := Open(path)
	if err != nil {
		t.Fatalf("reopen after close: %v", err)
	}
	defer second.Close()

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	// Windows has no such mode: there, the folder of the user already keeps the others out.
	if info.Mode().Perm() != 0o700 && runtime.GOOS != "windows" {
		t.Fatalf("data folder is readable by others: %v", info.Mode().Perm())
	}
}
