package memory

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// The data of version 0.1.15, with one folder in use and a copy of a folder used before.
func TestProjectsMigrationKeepsEverything(t *testing.T) {
	all, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		t.Fatal(err)
	}
	names, err := fs.Glob(all, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	before := fstest.MapFS{}
	for _, name := range names {
		if name >= "0034" {
			continue
		}
		content, err := fs.ReadFile(all, name)
		if err != nil {
			t.Fatal(err)
		}
		before[name] = &fstest.MapFile{Data: content}
	}
	path := filepath.Join(t.TempDir(), "ade.db")
	old, err := openDatabase(t.Context(), path, before)
	if err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{
		`INSERT INTO settings (id, content) VALUES (1, '{"project_dir":"/now","max_steps":7}') ON CONFLICT (id) DO UPDATE SET content = excluded.content`,
		`INSERT INTO threads (id, agent_id, title, created_at, updated_at) VALUES ('now', 'coder', 'n', 1, 1), ('copy', 'coder', 'c', 1, 1)`,
		`INSERT INTO threads (id, agent_id, title, created_at, updated_at, parent_id) VALUES ('sub', 'coder', 's', 1, 1, 'copy')`,
		`INSERT INTO worktrees (thread_id, project_dir, subdir, branch, created_at) VALUES ('copy', '/before', '', 'b', 1)`,
		`INSERT INTO permission_rules (id, kind, pattern, effect, created_at) VALUES ('yes', '', 'npm test', 'allow', 1), ('no', '', 'rm *', 'deny', 1)`,
	} {
		if _, err := old.Exec(statement); err != nil {
			t.Fatalf("%s: %v", statement, err)
		}
	}
	old.Close()

	store, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	current, err := store.CurrentProject(t.Context())
	if err != nil || current.Dir != "/now" || current.Memory != SharedSlug {
		t.Fatalf("got %+v, %v", current, err)
	}
	for id, want := range map[string]string{"now": "/now", "copy": "/before", "sub": "/before"} {
		thread, err := store.Thread(t.Context(), id)
		if err != nil {
			t.Fatal(err)
		}
		if project, err := store.ProjectOf(t.Context(), thread); err != nil || project.Dir != want {
			t.Errorf("%s: got %+v, %v, want %s", id, project, err, want)
		}
	}
	rules, err := store.PermissionRules(t.Context())
	if err != nil || len(rules) != 2 {
		t.Fatalf("got %+v, %v", rules, err)
	}
	for _, rule := range rules {
		if (rule.Effect == domain.RuleAllow) != (rule.ProjectID == current.ID) || (rule.Effect == domain.RuleDeny && rule.ProjectID != "") {
			t.Errorf("got %+v", rule)
		}
	}
	if settings, err := store.Settings(t.Context()); err != nil || settings.MaxSteps != 7 {
		t.Errorf("got %+v, %v", settings, err)
	}
}

func openProject(t *testing.T, store *Store, dir string) domain.Project {
	t.Helper()
	if _, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = dir
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	project, err := store.CurrentProject(t.Context())
	if err != nil || project.Dir != dir {
		t.Fatalf("got %+v, %v", project, err)
	}
	return project
}

func TestProjectsAreSwitchedMovedAndRemoved(t *testing.T) {
	store := openTestStore(t)
	thread, err := domain.NewThread("coder", "before any project", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	one := openProject(t, store, "/one")
	if thread, err = store.Thread(t.Context(), thread.ID); err != nil || thread.ProjectID != one.ID {
		t.Fatalf("the first project did not take the conversation: %+v, %v", thread, err)
	}
	var invalid *domain.ValidationError
	if err := store.RemoveProject(t.Context(), one.ID); !errors.As(err, &invalid) {
		t.Fatalf("removed the last project: %v", err)
	}
	two := openProject(t, store, "/two")
	if one.Memory != SharedSlug || !strings.HasPrefix(two.Memory, SharedSlug+"-") {
		t.Fatalf("got memories %q and %q", one.Memory, two.Memory)
	}
	if again := openProject(t, store, "/one"); again.ID != one.ID {
		t.Fatal("the same folder became another project")
	}
	if err := store.MoveProject(t.Context(), one.ID, "/two"); !errors.As(err, &invalid) {
		t.Fatalf("two projects in one folder: %v", err)
	}
	if err := store.MoveProject(t.Context(), one.ID, "/moved"); err != nil {
		t.Fatal(err)
	}
	if current, err := store.CurrentProject(t.Context()); err != nil || current.ID != one.ID || current.Dir != "/moved" {
		t.Fatalf("got %+v, %v", current, err)
	}

	if err := store.RemoveProject(t.Context(), one.ID); err != nil {
		t.Fatal(err)
	}
	if current, err := store.CurrentProject(t.Context()); err != nil || current.ID != two.ID {
		t.Fatalf("got %+v, %v", current, err)
	}
	if threads, err := store.Threads(t.Context()); err != nil || len(threads) != 0 {
		t.Fatalf("got %+v, %v", threads, err)
	}
	if back := openProject(t, store, "/moved"); back.ID != one.ID {
		t.Fatal("the project did not come back")
	}
	if threads, err := store.Threads(t.Context()); err != nil || len(threads) != 1 {
		t.Fatalf("got %+v, %v", threads, err)
	}
	if err := store.SelectProject(t.Context(), "missing"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

func TestSharedMemoryNamesStayInsideTheFolder(t *testing.T) {
	store, err := OpenIdentityStore(filepath.Join(t.TempDir(), "agents"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Write(SharedSlug+"-"+strings.ToLower(domain.NewID()), MemoryFile, "x"); err != nil {
		t.Error(err)
	}
	for _, slug := range []string{SharedSlug + "-", SharedSlug + "-../x", SharedSlug + "-A/b"} {
		if err := store.Write(slug, MemoryFile, "x"); err == nil {
			t.Errorf("accepted %q", slug)
		}
	}
}
