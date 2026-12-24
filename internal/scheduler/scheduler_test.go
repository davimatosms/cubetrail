package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
)

type fakeRunner struct {
	refusal error
	starts  int
	budget  int // Of the last suggestion.
	outcome chan error
}

func (r *fakeRunner) Start(context.Context, string, string) (<-chan error, error) {
	if r.refusal != nil {
		return nil, r.refusal
	}
	r.starts++
	return r.outcome, nil
}

func (r *fakeRunner) Suggest(ctx context.Context, threadID, text string, tokenBudget int) (<-chan error, error) {
	r.budget = tokenBudget
	return r.Start(ctx, threadID, text)
}

// clock is when every test task is due for the first time.
var clock = time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)

func newScheduler(t *testing.T) (*Scheduler, *fakeRunner, domain.ScheduledTask) {
	t.Helper()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	task := domain.ScheduledTask{ID: domain.NewID(), Title: "Diária", Prompt: "Resuma", Cron: "0 9 * * *", Timezone: "UTC", Enabled: true}
	if err := task.Plan(clock.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	thread, _ := domain.NewThread("coder", task.Title, clock)
	if err := store.CreateScheduledTask(t.Context(), task, thread); err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{outcome: make(chan error)}
	return &Scheduler{store: store, runner: runner, hub: events.NewHub(), logger: slog.New(slog.DiscardHandler)}, runner, task
}

func (s *Scheduler) check(t *testing.T, taskID string, wantRuns int, wantStatus domain.RunStatus, wantNext time.Time) {
	t.Helper()
	runs, err := s.store.ScheduledRuns(t.Context(), taskID, 10)
	if err != nil {
		t.Fatal(err)
	}
	task, err := s.store.ScheduledTask(t.Context(), taskID)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != wantRuns || wantRuns > 0 && runs[0].Status != wantStatus || !task.NextRunAt.Equal(wantNext) {
		t.Fatalf("got %+v, next %s, want %d runs, %s, next %s", runs, task.NextRunAt, wantRuns, wantStatus, wantNext)
	}
}

func TestMissedTimesRunOnce(t *testing.T) {
	s, runner, task := newScheduler(t)
	s.runDueTasks(t.Context(), clock.Add(-time.Minute))
	s.check(t, task.ID, 0, "", clock)
	// CubeTrail was closed for three days.
	late := clock.Add(3*24*time.Hour + time.Hour)
	s.runDueTasks(t.Context(), late)
	s.runDueTasks(t.Context(), late)
	runner.outcome <- nil
	s.working.Wait()
	if runner.starts != 1 {
		t.Fatalf("ran %d times", runner.starts)
	}
	s.check(t, task.ID, 1, domain.RunDone, clock.Add(4*24*time.Hour))
}

func TestActiveRunSkipsTheNextTime(t *testing.T) {
	s, runner, task := newScheduler(t)
	s.runDueTasks(t.Context(), clock)
	s.runDueTasks(t.Context(), clock.Add(24*time.Hour))
	if runner.starts != 1 {
		t.Fatalf("ran %d times", runner.starts)
	}
	s.check(t, task.ID, 1, domain.RunRunning, clock.Add(48*time.Hour))
	runner.outcome <- errors.New("sem conexão")
	s.working.Wait()
	s.check(t, task.ID, 1, domain.RunFailed, clock.Add(48*time.Hour))
	s.runDueTasks(t.Context(), clock.Add(48*time.Hour))
	runner.outcome <- orchestrator.ErrStopped
	s.working.Wait()
	s.check(t, task.ID, 2, domain.RunInterrupted, clock.Add(72*time.Hour))
}

func TestBusyThreadPostponesTheRun(t *testing.T) {
	s, runner, task := newScheduler(t)
	runner.refusal = orchestrator.ErrThreadBusy
	s.runDueTasks(t.Context(), clock)
	s.check(t, task.ID, 0, "", clock)
	runner.refusal = nil
	s.runDueTasks(t.Context(), clock.Add(time.Minute))
	runner.outcome <- nil
	s.working.Wait()
	s.check(t, task.ID, 1, domain.RunDone, clock.Add(24*time.Hour))
}

func TestRestartInterruptsOpenRunsWithoutRepeating(t *testing.T) {
	s, runner, task := newScheduler(t)
	next := time.Now().Add(time.Hour).UTC().Truncate(time.Minute)
	run := domain.ScheduledRun{ID: domain.NewID(), ScheduledFor: clock, StartedAt: clock}
	if started, err := s.store.StartScheduledRun(t.Context(), task, next, run); err != nil || !started {
		t.Fatalf("got %v, %v", started, err)
	}
	restarted, err := Start(t.Context(), s.store, runner, &fakeWatcher{}, s.hub, s.logger)
	if err != nil {
		t.Fatal(err)
	}
	restarted.Close()
	if runner.starts != 0 {
		t.Fatal("an interrupted run was repeated")
	}
	s.check(t, task.ID, 1, domain.RunInterrupted, next)
}

func TestPendingApprovalShowsAsWaiting(t *testing.T) {
	s, runner, task := newScheduler(t)
	s.runDueTasks(t.Context(), clock)
	saved, err := s.store.ScheduledTask(t.Context(), task.ID)
	if err != nil {
		t.Fatal(err)
	}
	approval := domain.Approval{ID: domain.NewID(), ThreadID: saved.ThreadID, AgentID: "coder", ToolCallID: "1", ToolName: "fs_write", Title: "x", Details: []byte("{}"), Status: domain.ApprovalPending, CreatedAt: clock}
	if err := s.store.CreateApproval(t.Context(), approval); err != nil {
		t.Fatal(err)
	}
	s.check(t, task.ID, 1, domain.RunWaiting, clock.Add(24*time.Hour))
	runner.outcome <- nil
	s.working.Wait()
}

func TestRunNowKeepsTheNextTime(t *testing.T) {
	s, runner, task := newScheduler(t)
	runner.refusal = orchestrator.ErrThreadBusy
	if err := s.RunNow(t.Context(), task.ID); !errors.Is(err, orchestrator.ErrThreadBusy) {
		t.Fatalf("got %v", err)
	}
	s.check(t, task.ID, 0, "", clock)

	runner.refusal = nil
	if err := s.RunNow(t.Context(), task.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.RunNow(t.Context(), task.ID); !errors.Is(err, domain.ErrConflict) || runner.starts != 1 {
		t.Fatalf("ran twice at the same time: %v", err)
	}
	runner.outcome <- nil
	s.working.Wait()
	s.check(t, task.ID, 1, domain.RunDone, clock)
}

func TestMainAgentOnlySuggests(t *testing.T) {
	s, runner, task := newScheduler(t)
	task.SuggestTokens = 5_000
	if err := s.store.UpdateScheduledTask(t.Context(), task); err != nil {
		t.Fatal(err)
	}
	s.runDueTasks(t.Context(), clock)
	runner.outcome <- nil
	s.working.Wait()
	if runner.starts != 1 || runner.budget != 5_000 {
		t.Fatalf("got %+v", runner)
	}
	second := task
	second.ID = domain.NewID()
	thread, _ := domain.NewThread("coder", "Outra", clock)
	if err := s.store.CreateScheduledTask(t.Context(), second, thread); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("got %v, want one main agent only", err)
	}
}
