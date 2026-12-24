package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// userMessage finds the point where a conversation may be cut. Cutting before a message of
// the user never separates a tool call from its result.
func userMessage(ctx context.Context, tx *sql.Tx, threadID, messageID string) (position, createdAt int64, err error) {
	err = tx.QueryRowContext(ctx, "SELECT position, created_at FROM messages WHERE id = ? AND thread_id = ? AND role = 'user'", messageID, threadID).Scan(&position, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = fmt.Errorf("message of the user: %w", domain.ErrNotFound)
	}
	return position, createdAt, err
}

// RewindThread removes a message of the user and everything after it. The thread must be idle.
func (s *Store) RewindThread(ctx context.Context, threadID, messageID string) error {
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		position, createdAt, err := userMessage(ctx, tx, threadID, messageID)
		if err != nil {
			return err
		}
		for _, change := range []struct {
			query string
			args  []any
		}{
			{"DELETE FROM attachments WHERE thread_id = ?1 AND message_id IN (SELECT id FROM messages WHERE thread_id = ?1 AND position >= ?2)", []any{threadID, position}},
			{"DELETE FROM messages WHERE thread_id = ? AND position >= ?", []any{threadID, position}},
			{"DELETE FROM approvals WHERE thread_id = ? AND created_at >= ?", []any{threadID, createdAt}},
			{"UPDATE threads SET todos = '[]' WHERE id = ?", []any{threadID}},
			// A summary that covers removed messages is redone from the ones that stayed.
			{"UPDATE threads SET summary = '', summarized_until = 0 WHERE id = ? AND summarized_until >= ?", []any{threadID, position}},
		} {
			if _, err := tx.ExecContext(ctx, change.query, change.args...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("go back in the conversation: %w", err)
	}
	return nil
}

// BranchThread copies what came before a message of the user to a new conversation. The
// original must be idle.
func (s *Store) BranchThread(ctx context.Context, threadID, messageID string) (domain.Thread, error) {
	from, err := s.Thread(ctx, threadID)
	if err != nil {
		return domain.Thread{}, err
	}
	messages, err := s.MessagesAfter(ctx, threadID, 0)
	if err != nil {
		return domain.Thread{}, err
	}
	now := time.Now().UTC()
	branch, err := domain.NewBranch(from, now)
	if err != nil {
		return domain.Thread{}, err
	}
	err = s.inTransaction(ctx, func(tx *sql.Tx) error {
		cut, _, err := userMessage(ctx, tx, threadID, messageID)
		if err != nil {
			return err
		}
		if err := insertThread(ctx, tx, branch); err != nil {
			return err
		}
		for _, message := range messages {
			if message.Position >= cut {
				break
			}
			original := message.Position
			if err := copyMessage(ctx, tx, &message, branch.ID); err != nil {
				return err
			}
			if from.SummarizedUntil < cut && original <= from.SummarizedUntil {
				branch.Summary, branch.SummarizedUntil = from.Summary, message.Position
			}
		}
		_, err = tx.ExecContext(ctx, "UPDATE threads SET updated_at = ?, summary = ?, summarized_until = ? WHERE id = ?",
			now.UnixMilli(), branch.Summary, branch.SummarizedUntil, branch.ID)
		return err
	})
	if err != nil {
		return domain.Thread{}, fmt.Errorf("branch the conversation: %w", err)
	}
	return branch, nil
}

func copyMessage(ctx context.Context, tx *sql.Tx, message *domain.Message, threadID string) error {
	message.ID, message.ThreadID = domain.NewID(), threadID
	message.Usage = domain.Usage{} // Already counted in the original.
	if err := insertMessage(ctx, tx, message); err != nil {
		return err
	}
	for _, attachment := range message.Attachments {
		if _, err := tx.ExecContext(ctx, `INSERT INTO attachments (id, thread_id, message_id, name, media_type, size, created_at, content)
			SELECT ?, ?, ?, name, media_type, size, created_at, content FROM attachments WHERE id = ?`,
			domain.NewID(), threadID, message.ID, attachment.ID); err != nil {
			return err
		}
	}
	return nil
}
