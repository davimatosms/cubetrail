package scheduler

import (
	"context"
	"errors"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
)

// watch checks a trigger in the background, because an app may take long to answer.
func (s *Scheduler) watch(ctx context.Context, task domain.ScheduledTask, now time.Time) error {
	next, err := task.Next(now)
	if err != nil {
		return errors.Join(err, s.store.PauseScheduledTask(ctx, task.ID))
	}
	moved, err := s.store.MoveScheduledTask(ctx, task, next)
	if err != nil || !moved {
		return err
	}
	task.NextRunAt = next
	s.working.Go(func() {
		if err := s.startIfChanged(ctx, task, now); err != nil && ctx.Err() == nil {
			s.logger.Error("failed to check the trigger", "task_id", task.ID, "error", err)
		}
	})
	return nil
}

// startIfChanged keeps the old state when the task could not start, so that the next check
// sees the same change.
func (s *Scheduler) startIfChanged(ctx context.Context, task domain.ScheduledTask, now time.Time) error {
	current, err := s.watcher.Fingerprint(ctx, task)
	if ctx.Err() != nil {
		return nil
	}
	if err != nil {
		return s.store.SaveTriggerState(ctx, task, task.TriggerState, err.Error())
	}
	if task.TriggerState == "" || task.TriggerState == current {
		return s.store.SaveTriggerState(ctx, task, current, "")
	}
	recent, err := s.store.CountScheduledRuns(ctx, task.ID, now.Add(-time.Hour))
	if err != nil {
		return err
	}
	if recent >= domain.MaxTriggeredRuns {
		return s.store.SaveTriggerState(ctx, task, task.TriggerState, "")
	}
	// Saved first, because the end of the run saves a newer one.
	if err := s.store.SaveTriggerState(ctx, task, current, ""); err != nil {
		return err
	}
	err = s.startNow(ctx, task, task.Prompt+"\n\n"+describeChange(task.Trigger), now.UTC())
	if err == nil {
		return nil
	}
	failure := err.Error()
	if errors.Is(err, domain.ErrConflict) || errors.Is(err, orchestrator.ErrStopped) || ctx.Err() != nil {
		failure = "" // The agent is busy, or CubeTrail is closing.
	}
	return s.store.SaveTriggerState(context.WithoutCancel(ctx), task, task.TriggerState, failure)
}

// watchFromNow keeps an agent from starting itself with what it changed.
// shortcut: what others change during a run is not seen, compare with the start of the run if that matters.
func (s *Scheduler) watchFromNow(ctx context.Context, task domain.ScheduledTask) {
	if task.Trigger.Kind == "" || ctx.Err() != nil {
		return
	}
	current, err := s.watcher.Fingerprint(ctx, task)
	if err == nil {
		err = s.store.SaveTriggerState(ctx, task, current, "")
	}
	if err != nil && ctx.Err() == nil {
		s.logger.Warn("failed to update the trigger after a run", "task_id", task.ID, "error", err)
	}
}

// describeChange never includes what the app answered, because that text is not from the user.
func describeChange(trigger domain.Trigger) string {
	if trigger.Kind == domain.TriggerProject {
		return "[Started because the project changed.]"
	}
	return "[Started because the answer of " + trigger.Tool + " changed.]"
}
