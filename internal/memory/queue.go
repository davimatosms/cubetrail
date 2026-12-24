package memory

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// QueuedMessages returns what the user wrote while an agent was working, in delivery order.
func (s *Store) QueuedMessages(ctx context.Context, threadID string) ([]domain.QueuedMessage, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, content, steer, created_at FROM queued_messages WHERE thread_id = ? ORDER BY steer DESC, position", threadID)
	if err != nil {
		return nil, fmt.Errorf("read queued messages: %w", err)
	}
	defer rows.Close()

	queued := []domain.QueuedMessage{}
	for rows.Next() {
		message := domain.QueuedMessage{ThreadID: threadID}
		var createdAt int64
		if err := rows.Scan(&message.ID, &message.Content, &message.Steer, &createdAt); err != nil {
			return nil, fmt.Errorf("read queued messages: %w", err)
		}
		message.CreatedAt = time.UnixMilli(createdAt).UTC()
		queued = append(queued, message)
	}
	return queued, rows.Err()
}

// QueueMessage puts a message at the end of the queue of its thread.
func (s *Store) QueueMessage(ctx context.Context, message domain.QueuedMessage) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO queued_messages (id, thread_id, content, steer, created_at) VALUES (?, ?, ?, ?, ?)",
		message.ID, message.ThreadID, message.Content, message.Steer, message.CreatedAt.UnixMilli())
	if err != nil {
		return fmt.Errorf("queue message: %w", err)
	}
	return nil
}

// EditQueuedMessage changes the text of a message that was not delivered yet.
func (s *Store) EditQueuedMessage(ctx context.Context, threadID, id, content string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "UPDATE queued_messages SET content = ? WHERE thread_id = ? AND id = ?", content, threadID, id))
}

// SteerQueuedMessage makes a message join the work in progress instead of waiting for its end.
func (s *Store) SteerQueuedMessage(ctx context.Context, threadID, id string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "UPDATE queued_messages SET steer = 1 WHERE thread_id = ? AND id = ?", threadID, id))
}

// DeleteQueuedMessage drops a message that was not delivered yet.
func (s *Store) DeleteQueuedMessage(ctx context.Context, threadID, id string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "DELETE FROM queued_messages WHERE thread_id = ? AND id = ?", threadID, id))
}

// DeliverQueuedMessage moves a message from the queue to the conversation, in one step, so it
// is neither lost nor delivered twice.
func (s *Store) DeliverQueuedMessage(ctx context.Context, threadID, id string, now time.Time) (domain.Message, error) {
	message := domain.Message{ID: id, ThreadID: threadID, Role: domain.RoleUser, Status: domain.StatusComplete, CreatedAt: now}
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, "DELETE FROM queued_messages WHERE thread_id = ? AND id = ? RETURNING content", threadID, id).Scan(&message.Content)
		if err == sql.ErrNoRows {
			return domain.ErrNotFound
		}
		if err != nil {
			return err
		}
		return insertMessage(ctx, tx, &message)
	})
	if err != nil {
		return domain.Message{}, fmt.Errorf("deliver queued message: %w", err)
	}
	return message, nil
}
