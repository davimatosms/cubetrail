package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// CreateScheduledTask saves a task together with the new thread that receives its answers.
func (s *Store) CreateScheduledTask(ctx context.Context, task domain.ScheduledTask, thread domain.Thread) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		if err := insertThread(ctx, tx, thread); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, `INSERT INTO scheduled_tasks (id, thread_id, title, prompt, cron, timezone, enabled, next_run_at, created_at, trigger_on, suggest_tokens)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			task.ID, thread.ID, task.Title, task.Prompt, task.Cron, task.Timezone, task.Enabled, optionalTime(task.NextRunAt), task.CreatedAt.UnixMilli(), encodeTrigger(task.Trigger), task.SuggestTokens)
		if isUniqueViolation(err) {
			return fmt.Errorf("there is already a main agent: %w", domain.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("save scheduled task: %w", err)
		}
		return nil
	})
}

// UpdateScheduledTask replaces everything the user can change. A new trigger, or one that was
// paused, starts to watch from now.
func (s *Store) UpdateScheduledTask(ctx context.Context, task domain.ScheduledTask) error {
	result, err := s.db.ExecContext(ctx, `UPDATE scheduled_tasks SET title = ?1, prompt = ?2, cron = ?3, timezone = ?4, enabled = ?5, next_run_at = ?6, trigger_on = ?7,
		trigger_state = CASE WHEN trigger_on = ?7 AND enabled = 1 THEN trigger_state ELSE '' END, trigger_error = '', suggest_tokens = ?8 WHERE id = ?9`,
		task.Title, task.Prompt, task.Cron, task.Timezone, task.Enabled, optionalTime(task.NextRunAt), encodeTrigger(task.Trigger), task.SuggestTokens, task.ID)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("save scheduled task: %w", err)
	}
	return nil
}

// DeleteScheduledTask keeps the thread, because it has the answers.
func (s *Store) DeleteScheduledTask(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM scheduled_tasks WHERE id = ?", id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("remove scheduled task: %w", err)
	}
	return nil
}

// ScheduledTask returns one task by ID.
func (s *Store) ScheduledTask(ctx context.Context, id string) (domain.ScheduledTask, error) {
	tasks, err := s.queryScheduledTasks(ctx, "WHERE task.id = ?", id)
	if err != nil {
		return domain.ScheduledTask{}, err
	}
	if len(tasks) == 0 {
		return domain.ScheduledTask{}, fmt.Errorf("scheduled task: %w", domain.ErrNotFound)
	}
	return tasks[0], nil
}

// ScheduledTasks returns every task, the next to run first and the paused ones at the end.
func (s *Store) ScheduledTasks(ctx context.Context) ([]domain.ScheduledTask, error) {
	return s.queryScheduledTasks(ctx, "")
}

func (s *Store) queryScheduledTasks(ctx context.Context, where string, args ...any) ([]domain.ScheduledTask, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT task.id, task.thread_id, thread.agent_id, task.title, task.prompt, task.cron, task.timezone, task.enabled, task.next_run_at, task.created_at, task.trigger_on, task.trigger_state, task.trigger_error, task.suggest_tokens
		FROM scheduled_tasks AS task JOIN threads AS thread ON thread.id = task.thread_id `+where+`
		ORDER BY task.next_run_at IS NULL, task.next_run_at, task.created_at, task.rowid`, args...)
	if err != nil {
		return nil, fmt.Errorf("read scheduled tasks: %w", err)
	}
	defer rows.Close()
	tasks := []domain.ScheduledTask{}
	for rows.Next() {
		var task domain.ScheduledTask
		var nextRunAt sql.NullInt64
		var createdAt int64
		var trigger string
		if err := rows.Scan(&task.ID, &task.ThreadID, &task.AgentID, &task.Title, &task.Prompt, &task.Cron, &task.Timezone, &task.Enabled, &nextRunAt, &createdAt, &trigger, &task.TriggerState, &task.TriggerError, &task.SuggestTokens); err != nil {
			return nil, fmt.Errorf("read scheduled tasks: %w", err)
		}
		if trigger != "" {
			if err := json.Unmarshal([]byte(trigger), &task.Trigger); err != nil {
				return nil, fmt.Errorf("read trigger: %w", err)
			}
		}
		if nextRunAt.Valid {
			task.NextRunAt = time.UnixMilli(nextRunAt.Int64).UTC()
		}
		task.CreatedAt = time.UnixMilli(createdAt).UTC()
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

// SaveTriggerState records what a check saw, unless the user changed the trigger meanwhile.
func (s *Store) SaveTriggerState(ctx context.Context, task domain.ScheduledTask, state, failure string) error {
	_, err := s.db.ExecContext(ctx, "UPDATE scheduled_tasks SET trigger_state = ?, trigger_error = ? WHERE id = ? AND trigger_on = ? AND enabled = 1",
		state, failure, task.ID, encodeTrigger(task.Trigger))
	if err != nil {
		return fmt.Errorf("save trigger: %w", err)
	}
	return nil
}

// encodeTrigger is empty for a task that starts at its times.
func encodeTrigger(trigger domain.Trigger) string {
	if trigger.Kind == "" {
		return ""
	}
	encoded, _ := json.Marshal(trigger) // Validated, so the arguments are JSON.
	return string(encoded)
}

func optionalTime(moment time.Time) sql.NullInt64 {
	return sql.NullInt64{Int64: moment.UnixMilli(), Valid: !moment.IsZero()}
}
