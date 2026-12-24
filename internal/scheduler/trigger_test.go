package scheduler

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
)

type fakeWatcher struct {
	seen    string
	failure error
}

func (w *fakeWatcher) Fingerprint(context.Context, domain.ScheduledTask) (string, error) {
	return w.seen, w.failure
}

func TestTriggerStartsTheTaskOnlyWhenSomethingChanges(t *testing.T) {
	s, runner, task := newScheduler(t)
	watcher := &fakeWatcher{seen: "a"}
	s.watcher = watcher
	task.Cron, task.Trigger = "*/10 * * * *", domain.Trigger{Kind: domain.TriggerProject}
	if err := task.Plan(clock.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := s.store.UpdateScheduledTask(t.Context(), task); err != nil {
		t.Fatal(err)
	}
	now := clock
	check := func(name string, wantStarts int, wantError string) {
		t.Helper()
		runner.outcome = make(chan error, 1)
		runner.outcome <- nil
		s.runDueTasks(t.Context(), now)
		now = now.Add(10 * time.Minute)
		s.working.Wait()
		saved, err := s.store.ScheduledTask(t.Context(), task.ID)
		if err != nil || runner.starts != wantStarts || saved.TriggerError != wantError || !saved.NextRunAt.Equal(now) {
			t.Fatalf("%s: got %d starts, %+v, %v", name, runner.starts, saved, err)
		}
	}

	check("first look", 0, "")
	check("nothing new", 0, "")
	watcher.failure = errors.New("app is down")
	check("failure", 0, "app is down")
	watcher.failure, watcher.seen = nil, "b"
	runner.refusal = orchestrator.ErrThreadBusy
	check("busy", 0, "")
	runner.refusal = nil
	check("change", 1, "")
	check("same change", 1, "")
	watcher.seen = "c"
	check("second change", 2, "")
	watcher.seen = "d"
	check("third change", 3, "")
	watcher.seen = "e"
	check("over the limit", 3, "")
	now = now.Add(time.Hour)
	check("kept for the next hour", 4, "")
}
