// Package scheduler sends the scheduled tasks to the agents while CubeTrail is open.
package scheduler

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
)

// checkInterval is short instead of waiting for the exact time, because timers stop while
// the computer sleeps.
const checkInterval = 10 * time.Second

// Runner starts a turn. The channel gives its outcome once.
type Runner interface {
	Start(ctx context.Context, threadID, text string) (<-chan error, error)
	// Suggest is Start for a turn that only reads, with its own token limit.
	Suggest(ctx context.Context, threadID, text string, tokenBudget int) (<-chan error, error)
}

// Watcher tells what a trigger sees now, in a text that changes with it.
type Watcher interface {
	Fingerprint(ctx context.Context, task domain.ScheduledTask) (string, error)
}

// Scheduler follows the clock in the background.
type Scheduler struct {
	store   *memory.Store
	runner  Runner
	watcher Watcher
	hub     *events.Hub
	logger  *slog.Logger

	stop    context.CancelFunc
	working sync.WaitGroup
}

// Start closes what the last execution left open and begins to follow the clock.
func Start(ctx context.Context, store *memory.Store, runner Runner, watcher Watcher, hub *events.Hub, logger *slog.Logger) (*Scheduler, error) {
	if err := store.InterruptScheduledRuns(ctx); err != nil {
		return nil, err
	}
	ctx, stop := context.WithCancel(context.WithoutCancel(ctx))
	scheduler := &Scheduler{store: store, runner: runner, watcher: watcher, hub: hub, logger: logger, stop: stop}
	scheduler.working.Go(func() {
		ticker := time.NewTicker(checkInterval)
		defer ticker.Stop()
		for {
			scheduler.runDueTasks(ctx, time.Now())
			select {
			case <-ticker.C:
			case <-ctx.Done():
				return
			}
		}
	})
	return scheduler, nil
}

// Close waits for the outcome of the tasks in progress, so close the runner first.
func (s *Scheduler) Close() {
	s.stop()
	s.working.Wait()
}

func (s *Scheduler) runDueTasks(ctx context.Context, now time.Time) {
	tasks, err := s.store.DueScheduledTasks(ctx, now)
	if err != nil {
		if ctx.Err() == nil {
			s.logger.Error("failed to read the scheduled tasks", "error", err)
		}
		return
	}
	for _, task := range tasks {
		start := s.run
		if task.Trigger.Kind != "" {
			start = s.watch
		}
		if err := start(ctx, task, now); err != nil && ctx.Err() == nil {
			s.logger.Error("failed to start the scheduled task", "task_id", task.ID, "error", err)
		}
	}
}

// run executes a task once, no matter how many times were missed: the next time is
// calculated from now.
func (s *Scheduler) run(ctx context.Context, task domain.ScheduledTask, now time.Time) error {
	next, err := task.Next(now)
	if err != nil {
		return errors.Join(err, s.store.PauseScheduledTask(ctx, task.ID))
	}
	run := domain.ScheduledRun{ID: domain.NewID(), TaskID: task.ID, ScheduledFor: task.NextRunAt, StartedAt: now}
	started, err := s.store.StartScheduledRun(ctx, task, next, run)
	if err != nil || !started {
		return err
	}
	outcome, err := s.launch(ctx, task, task.Prompt)
	if errors.Is(err, orchestrator.ErrThreadBusy) || errors.Is(err, orchestrator.ErrStopped) || ctx.Err() != nil && err != nil {
		// The user is talking in the thread, or CubeTrail is closing. Try again later.
		return s.store.PostponeScheduledRun(context.WithoutCancel(ctx), task, next, run.ID)
	}
	s.publish(task, run.ID, domain.RunRunning, next)
	if err != nil {
		return s.finish(ctx, task, run.ID, next, err)
	}
	s.follow(ctx, task, run.ID, next, outcome)
	return nil
}

// RunNow executes a task once, even a paused one, and keeps its next time.
func (s *Scheduler) RunNow(ctx context.Context, taskID string) error {
	task, err := s.store.ScheduledTask(ctx, taskID)
	if err != nil {
		return err
	}
	return s.startNow(ctx, task, task.Prompt, time.Now().UTC())
}

func (s *Scheduler) startNow(ctx context.Context, task domain.ScheduledTask, prompt string, now time.Time) error {
	run := domain.ScheduledRun{ID: domain.NewID(), TaskID: task.ID, ScheduledFor: now, StartedAt: now}
	if err := s.store.StartManualRun(ctx, run); err != nil {
		return err
	}
	outcome, err := s.launch(ctx, task, prompt)
	if err != nil {
		return errors.Join(err, s.store.DeleteScheduledRun(context.WithoutCancel(ctx), run.ID))
	}
	s.publish(task, run.ID, domain.RunRunning, task.NextRunAt)
	s.follow(ctx, task, run.ID, task.NextRunAt, outcome)
	return nil
}

func (s *Scheduler) launch(ctx context.Context, task domain.ScheduledTask, prompt string) (<-chan error, error) {
	if task.SuggestTokens > 0 {
		return s.runner.Suggest(ctx, task.ThreadID, prompt, task.SuggestTokens)
	}
	return s.runner.Start(ctx, task.ThreadID, prompt)
}

// follow records in the background how an execution ends.
func (s *Scheduler) follow(ctx context.Context, task domain.ScheduledTask, runID string, next time.Time, outcome <-chan error) {
	s.working.Go(func() {
		result := <-outcome
		s.watchFromNow(ctx, task)
		if err := s.finish(ctx, task, runID, next, result); err != nil {
			s.logger.Error("failed to finish the scheduled task", "task_id", task.ID, "error", err)
		}
	})
}

func (s *Scheduler) finish(ctx context.Context, task domain.ScheduledTask, runID string, next time.Time, outcome error) error {
	status, failure := domain.RunDone, ""
	switch {
	case errors.Is(outcome, orchestrator.ErrStopped):
		status = domain.RunInterrupted
	case outcome != nil:
		status, failure = domain.RunFailed, outcome.Error()
	}
	if err := s.store.FinishScheduledRun(context.WithoutCancel(ctx), runID, status, failure); err != nil {
		return err
	}
	s.publish(task, runID, status, next)
	return nil
}

func (s *Scheduler) publish(task domain.ScheduledTask, runID string, status domain.RunStatus, next time.Time) {
	s.hub.Publish(events.Event{Type: events.ScheduleRun, ThreadID: task.ThreadID, Payload: events.ScheduleRunPayload{
		TaskID: task.ID, RunID: runID, Status: status, NextRunAt: next,
	}})
}
