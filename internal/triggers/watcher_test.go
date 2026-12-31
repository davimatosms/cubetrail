package triggers

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func TestProjectFingerprintFollowsFilesAndCommits(t *testing.T) {
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	project := t.TempDir()
	thread, err := domain.NewThread("coder", "watch", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	watcher, task := Watcher{Store: store}, domain.ScheduledTask{ThreadID: thread.ID, Trigger: domain.Trigger{Kind: domain.TriggerProject}}
	if _, err := watcher.Fingerprint(t.Context(), task); err == nil {
		t.Fatal("watched without a project")
	}
	if _, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	write := func(name, text string) func() error {
		return func() error { return os.WriteFile(filepath.Join(project, name), []byte(text), 0o600) }
	}
	run := func(args ...string) func() error {
		return func() error {
			_, err := git.Run(t.Context(), project, append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com"}, args...)...)
			return err
		}
	}
	for _, prepare := range []func() error{run("init", "-q"), write("a.txt", "1"), run("add", "."), run("commit", "-qm", "start")} {
		if err := prepare(); err != nil {
			t.Fatal(err)
		}
	}

	last, err := watcher.Fingerprint(t.Context(), task)
	if err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		name    string
		change  func() error
		changes bool
	}{
		{"nothing", func() error { return nil }, false},
		{"edit", write("a.txt", "2"), true},
		{"edit the same file again", write("a.txt", "3"), true},
		{"new file", write("b.txt", "1"), true},
		{"commit", run("commit", "-qam", "next"), true},
	} {
		if err := step.change(); err != nil {
			t.Fatal(err)
		}
		current, err := watcher.Fingerprint(t.Context(), task)
		if err != nil || (current != last) != step.changes {
			t.Fatalf("%s: changed %t, %v", step.name, current != last, err)
		}
		last = current
	}
}
