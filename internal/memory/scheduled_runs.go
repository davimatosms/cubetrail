package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// DueScheduledTasks returns the enabled tasks whose time has come.
func (s *Store) DueScheduledTasks(ctx context.Context, now time.Time) ([]domain.ScheduledTask, error) {
	return s.queryScheduledTasks(ctx, "WHERE task.next_run_at <= ?", now.UnixMilli())
}

// StartScheduledRun moves the task to its next time and records the execution of the current
// one. It reports false, without an execution, when the previous one is still active or when
// the user changed the task in the meantime.
func (s *Store) StartScheduledRun(ctx context.Context, task domain.ScheduledTask, next time.Time, run domain.ScheduledRun) (started bool, err error) {
	err = s.inTransaction(ctx, func(tx *sql.Tx) error {
		moved, err := tx.ExecContext(ctx, "UPDATE scheduled_tasks SET next_run_at = ? WHERE id = ? AND next_run_at = ?", next.UnixMilli(), task.ID, task.NextRunAt.UnixMilli())
		if err := requireAffectedRow(moved, err); err != nil {
			if errors.Is(err, domain.ErrNotFound) {
				return nil
			}
			return err
		}
		// The user may have moved the task back to a time that already ran, so any conflict
		// means that there is nothing to run.
		created, err := tx.ExecContext(ctx, "INSERT INTO scheduled_runs (id, task_id, scheduled_for, status, error, started_at) VALUES (?, ?, ?, 'running', '', ?) ON CONFLICT DO NOTHING",
			run.ID, task.ID, run.ScheduledFor.UnixMilli(), run.StartedAt.UnixMilli())
		if err != nil {
			return err
		}
		count, err := created.RowsAffected()
		started = count == 1
		return err
	})
	if err != nil {
		return false, fmt.Errorf("start scheduled task: %w", err)
	}
	return started, nil
}

// MoveScheduledTask moves a task to its next time without an execution. It reports false when
// the user changed the task in the meantime.
func (s *Store) MoveScheduledTask(ctx context.Context, task domain.ScheduledTask, next time.Time) (bool, error) {
	result, err := s.db.ExecContext(ctx, "UPDATE scheduled_tasks SET next_run_at = ? WHERE id = ? AND next_run_at = ?", next.UnixMilli(), task.ID, task.NextRunAt.UnixMilli())
	err = requireAffectedRow(result, err)
	if errors.Is(err, domain.ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// CountScheduledRuns returns how many executions of a task started since a moment.
func (s *Store) CountScheduledRuns(ctx context.Context, taskID string, since time.Time) (count int, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT count(*) FROM scheduled_runs WHERE task_id = ? AND started_at > ?", taskID, since.UnixMilli()).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count scheduled runs: %w", err)
	}
	return count, nil
}

// StartManualRun records an execution outside the times of the task, without changing the
// next one. It returns domain.ErrConflict while another one is active.
func (s *Store) StartManualRun(ctx context.Context, run domain.ScheduledRun) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO scheduled_runs (id, task_id, scheduled_for, status, error, started_at) VALUES (?, ?, ?, 'running', '', ?)",
		run.ID, run.TaskID, run.ScheduledFor.UnixMilli(), run.StartedAt.UnixMilli())
	if isUniqueViolation(err) {
		return fmt.Errorf("this task is already running: %w", domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("start scheduled task: %w", err)
	}
	return nil
}

// DeleteScheduledRun forgets an execution that could not start.
func (s *Store) DeleteScheduledRun(ctx context.Context, id string) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM scheduled_runs WHERE id = ?", id); err != nil {
		return fmt.Errorf("delete run: %w", err)
	}
	return nil
}

// PostponeScheduledRun undoes StartScheduledRun, so that the same time is tried again.
func (s *Store) PostponeScheduledRun(ctx context.Context, task domain.ScheduledTask, next time.Time, runID string) error {
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM scheduled_runs WHERE id = ?", runID); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "UPDATE scheduled_tasks SET next_run_at = ? WHERE id = ? AND next_run_at = ?", task.NextRunAt.UnixMilli(), task.ID, next.UnixMilli())
		return err
	})
	if err != nil {
		return fmt.Errorf("postpone scheduled task: %w", err)
	}
	return nil
}

// FinishScheduledRun records how an execution ended. The task may have been removed meanwhile.
func (s *Store) FinishScheduledRun(ctx context.Context, id string, status domain.RunStatus, failure string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE scheduled_runs SET status = ?, error = ?, finished_at = ? WHERE id = ?", status, failure, time.Now().UnixMilli(), id)
	if err != nil {
		return fmt.Errorf("finish scheduled task: %w", err)
	}
	return nil
}

// InterruptScheduledRuns closes the executions left open by the last time CubeTrail ran.
func (s *Store) InterruptScheduledRuns(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "UPDATE scheduled_runs SET status = 'interrupted', error = 'CubeTrail was closed', finished_at = ? WHERE status = 'running'", time.Now().UnixMilli())
	if err != nil {
		return fmt.Errorf("finish old scheduled tasks: %w", err)
	}
	return nil
}

// PauseScheduledTask stops a task that can no longer be planned.
func (s *Store) PauseScheduledTask(ctx context.Context, id string) error {
	if _, err := s.db.ExecContext(ctx, "UPDATE scheduled_tasks SET enabled = 0, next_run_at = NULL WHERE id = ?", id); err != nil {
		return fmt.Errorf("pause scheduled task: %w", err)
	}
	return nil
}

// ScheduledRuns returns the last executions of a task, newest first.
func (s *Store) ScheduledRuns(ctx context.Context, taskID string, limit int) ([]domain.ScheduledRun, error) {
	return s.queryScheduledRuns(ctx, "WHERE run.task_id = ? ORDER BY run.scheduled_for DESC LIMIT ?", taskID, limit)
}

// LastScheduledRuns returns the last execution of each task that already ran, by task ID.
func (s *Store) LastScheduledRuns(ctx context.Context) (map[string]domain.ScheduledRun, error) {
	runs, err := s.queryScheduledRuns(ctx, "WHERE run.scheduled_for = (SELECT max(scheduled_for) FROM scheduled_runs WHERE task_id = run.task_id)")
	last := make(map[string]domain.ScheduledRun, len(runs))
	for _, run := range runs {
		last[run.TaskID] = run
	}
	return last, err
}

func (s *Store) queryScheduledRuns(ctx context.Context, clauses string, args ...any) ([]domain.ScheduledRun, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT run.id, run.task_id, run.scheduled_for, run.error, run.started_at, run.finished_at,
		CASE WHEN run.status = 'running' AND EXISTS (SELECT 1 FROM approvals WHERE thread_id = task.thread_id AND status = 'pending') THEN 'waiting_approval' ELSE run.status END
		FROM scheduled_runs AS run JOIN scheduled_tasks AS task ON task.id = run.task_id `+clauses, args...)
	if err != nil {
		return nil, fmt.Errorf("read runs: %w", err)
	}
	defer rows.Close()
	runs := []domain.ScheduledRun{}
	for rows.Next() {
		var run domain.ScheduledRun
		var scheduledFor, startedAt int64
		var finishedAt sql.NullInt64
		if err := rows.Scan(&run.ID, &run.TaskID, &scheduledFor, &run.Error, &startedAt, &finishedAt, &run.Status); err != nil {
			return nil, fmt.Errorf("read runs: %w", err)
		}
		run.ScheduledFor, run.StartedAt = time.UnixMilli(scheduledFor).UTC(), time.UnixMilli(startedAt).UTC()
		if finishedAt.Valid {
			run.FinishedAt = time.UnixMilli(finishedAt.Int64).UTC()
		}
		runs = append(runs, run)
	}
	return runs, rows.Err()
}
