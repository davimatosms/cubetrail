package tools

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// keepsBackups collects what the tools save.
func keepsBackups(scope *Scope) *[]domain.FileBackup {
	var saved []domain.FileBackup
	scope.KeepBackup = func(_ context.Context, backup domain.FileBackup) error {
		saved = append(saved, backup)
		return nil
	}
	return &saved
}

func TestUndoPutsFilesBack(t *testing.T) {
	scope := newProject(t, map[string]string{"a.sh": "one\n", "later.txt": "one\n", ".env": "KEY=1\n"})
	if err := os.Chmod(filepath.Join(scope.Dir, "a.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	saved := keepsBackups(&scope)
	for _, change := range []args{{"path": "a.sh", "content": "two\n"}, {"path": "new/b.txt", "content": "x"}, {"path": "later.txt", "content": "two\n"}, {"path": ".env", "content": "KEY=2\n"}} {
		call, err := prepare(t, WriteFile{}, scope, change) // The secret needs an approval, so it runs directly.
		if err != nil {
			t.Fatal(err)
		}
		if _, err := call.Run(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(scope.Dir, "later.txt"), []byte("mine\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for i, want := range []UndoEffect{UndoRestores, UndoDeletes, UndoChanged, UndoNoCopy} {
		backup := (*saved)[i]
		if seen, err := InspectUndo(backup); err != nil || seen != want {
			t.Errorf("%s: inspected %s, %v", backup.Path, seen, err)
		}
		if got, err := Undo(backup); err != nil || got != want {
			t.Errorf("%s: got %s, %v, want %s", backup.Path, got, err, want)
		}
	}
	if secret := (*saved)[3]; secret.Content != nil || secret.BeforeHash != "" || secret.AfterHash != "" {
		t.Errorf("kept something of a secret: %+v", secret)
	}
	for name, want := range map[string]string{"a.sh": "one\n", "later.txt": "mine\n", ".env": "KEY=2\n"} {
		if got := readProjectFile(t, scope, name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	if _, err := os.Stat(filepath.Join(scope.Dir, "new/b.txt")); !os.IsNotExist(err) {
		t.Errorf("the new file stayed: %v", err)
	}
}

func TestUndoRecreatesADeletedBinaryFile(t *testing.T) {
	scope := newProject(t, nil)
	content := []byte{0, 255, 1}
	before := fileState{exists: true, content: content, mode: 0o600}
	backup := domain.FileBackup{Dir: scope.Dir, Path: "a.bin", BeforeHash: before.hash(), Content: content, Mode: before.mode, HasCopy: true}
	if got, err := Undo(backup); err != nil || got != UndoRecreates {
		t.Fatalf("got %s, %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(scope.Dir, "a.bin")); err != nil || !bytes.Equal(got, content) {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestUndoDoesNotFollowALink(t *testing.T) {
	scope := newProject(t, map[string]string{"a.txt": "one"})
	saved := keepsBackups(&scope)
	if _, err := use(t, WriteFile{}, scope, args{"path": "a.txt", "content": "two"}); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(target, []byte("two"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(scope.Dir, "a.txt")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("no symbolic links here")
	}
	if got, err := Undo((*saved)[0]); err != nil || got != UndoChanged {
		t.Fatalf("got %s, %v", got, err)
	}
}
