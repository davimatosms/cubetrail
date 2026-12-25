package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// unsentLifetime is how long a file waits for its message.
const unsentLifetime = 24 * time.Hour

// SaveAttachment keeps a file until a message claims it, and drops the ones nobody claimed.
func (s *Store) SaveAttachment(ctx context.Context, attachment domain.Attachment, content []byte) error {
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM attachments WHERE message_id = '' AND created_at < ?", attachment.CreatedAt.Add(-unsentLifetime).UnixMilli()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO attachments (id, thread_id, name, media_type, size, created_at, content) VALUES (?, ?, ?, ?, ?, ?, ?)",
			attachment.ID, attachment.ThreadID, attachment.Name, attachment.MediaType, attachment.Size, attachment.CreatedAt.UnixMilli(), content)
		return err
	})
	if err != nil {
		return fmt.Errorf("save attachment: %w", err)
	}
	return nil
}

// Attachment returns a file and its content.
func (s *Store) Attachment(ctx context.Context, id string) (domain.Attachment, []byte, error) {
	attachment := domain.Attachment{ID: id}
	var content []byte
	err := s.db.QueryRowContext(ctx, "SELECT thread_id, name, media_type, size, content FROM attachments WHERE id = ?", id).
		Scan(&attachment.ThreadID, &attachment.Name, &attachment.MediaType, &attachment.Size, &content)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Attachment{}, nil, domain.ErrNotFound
	}
	if err != nil {
		return domain.Attachment{}, nil, fmt.Errorf("read attachment: %w", err)
	}
	return attachment, content, nil
}

// claimAttachments ties unsent files of the same thread to a message, and returns them.
func claimAttachments(ctx context.Context, tx *sql.Tx, threadID, messageID string, ids []string) error {
	for _, id := range ids {
		err := requireAffectedRow(tx.ExecContext(ctx, "UPDATE attachments SET message_id = ? WHERE id = ? AND thread_id = ? AND message_id = ''", messageID, id, threadID))
		if errors.Is(err, domain.ErrNotFound) {
			return &domain.ValidationError{Field: "attachment_ids", Message: "attach the file again"}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

type querier interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
}

// attachmentsOf returns the files sent in a thread, by message.
func attachmentsOf(ctx context.Context, db querier, threadID string) (map[string][]domain.Attachment, error) {
	rows, err := db.QueryContext(ctx, "SELECT message_id, id, name, media_type, size FROM attachments WHERE thread_id = ? AND message_id <> '' ORDER BY position", threadID)
	if err != nil {
		return nil, fmt.Errorf("read attachments: %w", err)
	}
	defer rows.Close()
	attachments := map[string][]domain.Attachment{}
	for rows.Next() {
		var messageID string
		attachment := domain.Attachment{ThreadID: threadID}
		if err := rows.Scan(&messageID, &attachment.ID, &attachment.Name, &attachment.MediaType, &attachment.Size); err != nil {
			return nil, fmt.Errorf("read attachments: %w", err)
		}
		attachments[messageID] = append(attachments[messageID], attachment)
	}
	return attachments, rows.Err()
}

// CreatedFiles returns the files made by the agents, newest first. before is the position of
// the last one of the previous page, or zero.
func (s *Store) CreatedFiles(ctx context.Context, agentID string, before int64, limit int) ([]domain.CreatedFile, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT file.position, file.id, file.name, file.media_type, file.size, file.created_at, message.agent_id, conversation.agent_id, conversation.id
		FROM attachments AS file
		JOIN messages AS message ON message.id = file.message_id AND message.role = 'tool'
		JOIN threads AS thread ON thread.id = file.thread_id
		JOIN threads AS conversation ON conversation.id = coalesce(thread.parent_id, thread.id)
		WHERE (?1 = '' OR message.agent_id = ?1) AND (?2 = 0 OR file.position < ?2)
		ORDER BY file.position DESC LIMIT ?3`, agentID, before, limit)
	if err != nil {
		return nil, fmt.Errorf("read created files: %w", err)
	}
	defer rows.Close()
	files := []domain.CreatedFile{}
	for rows.Next() {
		var file domain.CreatedFile
		var at int64
		if err := rows.Scan(&file.Position, &file.ID, &file.Name, &file.MediaType, &file.Size, &at, &file.AgentID, &file.OwnerID, &file.ConversationID); err != nil {
			return nil, fmt.Errorf("read created files: %w", err)
		}
		file.CreatedAt = time.UnixMilli(at).UTC()
		files = append(files, file)
	}
	return files, rows.Err()
}
