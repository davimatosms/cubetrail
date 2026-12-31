package worktree

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/memory"
)

type fixture struct {
	*Manager
	t       *testing.T
	project string
	thread  domain.Thread
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	project, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	thread, err := domain.NewThread("coder", "Corrigir o Login!", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	return fixture{NewManager(store, filepath.Join(t.TempDir(), "worktrees")), t, project, thread}
}

func (f fixture) git(dir string, args ...string) string {
	f.t.Helper()
	output, err := git.Run(f.t.Context(), dir, append([]string{"-c", "user.name=T", "-c", "user.email=t@exemplo.com", "-c", "commit.gpgsign=false"}, args...)...)
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.TrimSpace(output)
}

func (f fixture) write(path, content string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func (f fixture) commitProject() {
	f.git(f.project, "init", "-q", "-b", "main")
	f.write(filepath.Join(f.project, "app", "a.txt"), "original")
	f.git(f.project, "add", "-A")
	f.git(f.project, "commit", "-q", "-m", "inicial")
}

func (f fixture) copyDir(projectDir string) string {
	f.t.Helper()
	dir, err := f.Dir(f.t.Context(), f.thread, projectDir)
	if err != nil {
		f.t.Fatal(err)
	}
	return dir
}

func TestCopyIsIsolatedAndNeverLosesWork(t *testing.T) {
	f := newFixture(t)
	f.commitProject()
	dir := f.copyDir(f.project)
	branch, err := git.CurrentBranch(t.Context(), dir)
	if err != nil || !strings.HasPrefix(branch, "cubetrail/corrigir-o-login-") {
		t.Fatalf("got %q, %v", branch, err)
	}
	f.write(filepath.Join(dir, "app", "a.txt"), "alterado")
	if content, _ := os.ReadFile(filepath.Join(f.project, "app", "a.txt")); string(content) != "original" {
		t.Fatal("the user's folder changed")
	}
	if f.copyDir(f.project) != dir {
		t.Fatal("a second use created another copy")
	}
	if list, err := f.List(t.Context()); err != nil || len(list) != 1 || !list[0].UnsavedWork {
		t.Fatalf("got %+v, %v", list, err)
	}
	if err := f.Remove(t.Context(), f.thread.ID, false); !errors.Is(err, ErrUnsavedWork) || !exists(dir) {
		t.Fatalf("got %v", err)
	}
	if err := f.store.DeleteThread(t.Context(), f.thread.ID); err == nil {
		t.Fatal("the thread was deleted before its copy")
	}

	f.git(dir, "commit", "-q", "-am", "feito")
	if err := f.Remove(t.Context(), f.thread.ID, false); err != nil || exists(dir) {
		t.Fatalf("got %v", err)
	}
	if got := f.git(f.project, "show", branch+":app/a.txt"); got != "alterado" {
		t.Fatalf("the commit was lost: %s", got)
	}
}

func TestDetachedCommitsCountAsUnsaved(t *testing.T) {
	f := newFixture(t)
	f.commitProject()
	dir := f.copyDir(f.project)
	f.git(dir, "checkout", "-q", "--detach")
	f.git(dir, "commit", "-q", "--allow-empty", "-m", "solto")
	if err := f.Remove(t.Context(), f.thread.ID, false); !errors.Is(err, ErrUnsavedWork) {
		t.Fatalf("got %v", err)
	}
}

func TestDiscardAndRedundantBranch(t *testing.T) {
	f := newFixture(t)
	f.commitProject()
	dir := f.copyDir(f.project)
	f.write(filepath.Join(dir, "novo.txt"), "x")
	if err := f.Remove(t.Context(), f.thread.ID, true); err != nil || exists(dir) {
		t.Fatalf("got %v", err)
	}
	if branches := f.git(f.project, "branch", "--format=%(refname:short)"); branches != "main" {
		t.Fatalf("got %s", branches)
	}
	if err := f.Remove(t.Context(), f.thread.ID, true); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	// Even when the project is gone, the copy can be discarded.
	dir = f.copyDir(f.project)
	if err := os.Rename(f.project, f.project+"-movido"); err != nil {
		t.Fatal(err)
	}
	if err := f.Remove(t.Context(), f.thread.ID, false); err == nil {
		t.Fatal("removed without being able to check")
	}
	if err := f.Remove(t.Context(), f.thread.ID, true); err != nil || exists(dir) {
		t.Fatalf("got %v", err)
	}
}

func TestMissingFolderComesBackWithItsCommits(t *testing.T) {
	f := newFixture(t)
	f.commitProject()
	dir := f.copyDir(filepath.Join(f.project, "app"))
	if filepath.Base(dir) != "app" {
		t.Fatalf("got %s", dir)
	}
	f.write(filepath.Join(dir, "a.txt"), "alterado")
	f.git(dir, "commit", "-q", "-am", "feito")
	if err := os.RemoveAll(f.path(f.thread.ID)); err != nil {
		t.Fatal(err)
	}
	f.copyDir(filepath.Join(f.project, "app"))
	if content, _ := os.ReadFile(filepath.Join(dir, "a.txt")); string(content) != "alterado" {
		t.Fatalf("got %s", content)
	}
	if _, err := f.Dir(t.Context(), f.thread, f.project); !errors.Is(err, errOtherProject) {
		t.Fatalf("got %v", err)
	}
}

func TestProjectNeedsAFirstCommit(t *testing.T) {
	f := newFixture(t)
	if _, err := f.Dir(t.Context(), f.thread, f.project); !errors.Is(err, errNotRepository) {
		t.Fatalf("got %v", err)
	}
	f.git(f.project, "init", "-q")
	if _, err := f.Dir(t.Context(), f.thread, f.project); !errors.Is(err, errNotRepository) {
		t.Fatalf("got %v", err)
	}
	f.commitProject()
	f.copyDir(f.project)
}

func TestMovedProjectKeepsItsCopies(t *testing.T) {
	f := newFixture(t)
	f.commitProject()
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = f.project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	dir := f.copyDir(f.project)
	f.write(filepath.Join(dir, "app", "a.txt"), "changed")
	project, err := f.store.CurrentProject(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	moved := f.project + "-moved"
	if err := os.Rename(f.project, moved); err != nil {
		t.Fatal(err)
	}
	if err := f.store.MoveProject(t.Context(), project.ID, moved); err != nil {
		t.Fatal(err)
	}
	if err := f.Repair(t.Context(), moved); err != nil {
		t.Fatal(err)
	}
	if again := f.copyDir(moved); again != dir {
		t.Fatalf("got %s, want %s", again, dir)
	}
	if status := f.git(dir, "status", "--porcelain"); !strings.Contains(status, "a.txt") {
		t.Fatalf("got %q", status)
	}
}
