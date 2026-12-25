package tools

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func readProjectFile(t *testing.T, scope Scope, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(scope.Dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestWriteShowsTheDiffAndKeepsPermissions(t *testing.T) {
	scope := newProject(t, map[string]string{"run.sh": "echo 1\n"})
	if err := os.Chmod(filepath.Join(scope.Dir, "run.sh"), 0o775); err != nil {
		t.Fatal(err)
	}
	call, err := prepare(t, EditFile{}, scope, args{"path": "run.sh", "old_text": "1", "new_text": "2"})
	if err != nil {
		t.Fatal(err)
	}
	change := call.Details.(FileChange)
	if readProjectFile(t, scope, "run.sh") != "echo 1\n" || change.Diff.Added != 1 || change.Diff.Removed != 1 || change.Created {
		t.Fatalf("unexpected preparation: %+v", change)
	}
	if _, err := call.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(scope.Dir, "run.sh"))
	if err != nil || (info.Mode().Perm() != 0o775 && runtime.GOOS != "windows") || readProjectFile(t, scope, "run.sh") != "echo 2\n" {
		t.Fatalf("mode=%v err=%v", info.Mode(), err)
	}
	if _, err := use(t, WriteFile{}, scope, args{"path": "a/b/novo.txt", "content": "oi"}); err != nil || readProjectFile(t, scope, "a/b/novo.txt") != "oi" {
		t.Fatalf("new file in a new folder: %v", err)
	}
	if entries, _ := os.ReadDir(scope.Dir); len(entries) != 2 {
		t.Fatalf("temporary files left behind: %v", entries)
	}
}

func TestWriteIsRefusedWhenTheFileChangedAfterTheRequest(t *testing.T) {
	scope := newProject(t, map[string]string{"a.txt": "original"})
	overwrite, err := prepare(t, WriteFile{}, scope, args{"path": "a.txt", "content": "do agente"})
	if err != nil {
		t.Fatal(err)
	}
	create, err := prepare(t, WriteFile{}, scope, args{"path": "b.txt", "content": "do agente"})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := os.WriteFile(filepath.Join(scope.Dir, name), []byte("do usuário"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, call := range map[string]Call{"a.txt": overwrite, "b.txt": create} {
		if _, err := call.Run(t.Context()); !errors.Is(err, errChangedMeanwhile) || readProjectFile(t, scope, name) != "do usuário" {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestWriteRefusesInvalidTargets(t *testing.T) {
	scope := newProject(t, map[string]string{"a.txt": "x x", "bin": "a\x00", "sub/c": "x"})
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(scope.Dir, "link")); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		tool      Tool
		arguments args
	}{
		{WriteFile{}, args{"path": "../fora", "content": "x"}},
		{WriteFile{}, args{"path": filepath.Join(outside, "x"), "content": "x"}},
		{WriteFile{}, args{"path": "link", "content": "x"}},
		{WriteFile{}, args{"path": "link/x", "content": "x"}},
		{WriteFile{}, args{"path": "sub", "content": "x"}},
		{WriteFile{}, args{"path": "bin", "content": "x"}},
		{WriteFile{}, args{"path": "a.txt", "content": "x x"}},
		{WriteFile{}, args{"path": "a.txt"}},
		{EditFile{}, args{"path": "a.txt", "old_text": "x", "new_text": "y"}},
		{EditFile{}, args{"path": "a.txt", "old_text": "z", "new_text": "y"}},
		{EditFile{}, args{"path": "nada", "old_text": "z", "new_text": "y"}},
	}
	for _, tc := range cases {
		call, err := prepare(t, tc.tool, scope, tc.arguments)
		if err == nil {
			_, err = call.Run(t.Context())
		}
		if err == nil {
			t.Errorf("%s %v was accepted", tc.tool.Spec().Name, tc.arguments)
		}
	}
	if entries, _ := os.ReadDir(outside); len(entries) != 0 {
		t.Fatalf("wrote outside the project: %v", entries)
	}
}

func TestWriteFollowsThePolicyExceptForSecrets(t *testing.T) {
	scope := newProject(t, nil)
	for path, want := range map[string]bool{"a.txt": false, ".env": true, ".git/hooks/pre-commit": true} {
		call, err := prepare(t, WriteFile{}, scope, args{"path": path, "content": "x"})
		if err != nil {
			t.Fatal(err)
		}
		if got := call.NeedsApproval(scope.Agent); got != want {
			t.Errorf("%s: needs approval = %v", path, got)
		}
		if careful := (domain.Agent{Permissions: domain.DefaultPermissions()}); !call.NeedsApproval(careful) {
			t.Errorf("%s: default agent wrote without asking", path)
		}
	}
}
