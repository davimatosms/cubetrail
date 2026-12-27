package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// PendingTask is a task handed to a colleague whose result did not go back yet.
type PendingTask struct {
	ThreadID     string // Where the colleague works.
	FromThreadID string // Where the result goes.
	AuthorID     string // The agent that asked.
}

// SavePendingTask replaces the task that the conversation of the colleague had pending.
func (s *Store) SavePendingTask(ctx context.Context, task PendingTask) error {
	_, err := s.db.ExecContext(ctx, "INSERT OR REPLACE INTO pending_tasks (thread_id, from_thread_id, author_id) VALUES (?, ?, ?)", task.ThreadID, task.FromThreadID, task.AuthorID)
	if err != nil {
		return fmt.Errorf("save pending task: %w", err)
	}
	return nil
}

// PendingTask returns the task that a conversation still owes.
func (s *Store) PendingTask(ctx context.Context, threadID string) (PendingTask, error) {
	return scanPendingTask(s.db.QueryRowContext(ctx, "SELECT thread_id, from_thread_id, author_id FROM pending_tasks WHERE thread_id = ?", threadID))
}

// TakePendingTask is PendingTask for who delivers the result: only one caller gets the task.
func (s *Store) TakePendingTask(ctx context.Context, threadID string) (PendingTask, error) {
	return scanPendingTask(s.db.QueryRowContext(ctx, "DELETE FROM pending_tasks WHERE thread_id = ? RETURNING thread_id, from_thread_id, author_id", threadID))
}

func scanPendingTask(row *sql.Row) (PendingTask, error) {
	var task PendingTask
	err := row.Scan(&task.ThreadID, &task.FromThreadID, &task.AuthorID)
	if errors.Is(err, sql.ErrNoRows) {
		return PendingTask{}, fmt.Errorf("pending task: %w", domain.ErrNotFound)
	}
	if err != nil {
		return PendingTask{}, fmt.Errorf("read pending task: %w", err)
	}
	return task, nil
}
