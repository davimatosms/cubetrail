package memory

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// An answer starts at what the user wrote or did, or at a task from another agent.
// The interface groups the conversation in the same way.
const answerOfThread = `SELECT id FROM messages WHERE thread_id = ?
	AND (role = 'user' OR (role = 'agent' AND linked_thread_id <> '') OR (role = 'event' AND agent_id = ''))
	ORDER BY position DESC LIMIT 1`

// A file that ended as it began has nothing to undo.
const isNetChange = "(has_copy = 0 OR interrupted = 1 OR before_hash <> after_hash)"

// SaveFileBackup records a change in the current answer of a conversation.
func (s *Store) SaveFileBackup(ctx context.Context, threadID string, backup domain.FileBackup) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO file_changes (thread_id, answer_id, dir, path, before_hash, after_hash, content, mode, has_copy)
		VALUES (?, (`+answerOfThread+`), ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (answer_id, dir, path) DO UPDATE SET
			interrupted = interrupted OR after_hash <> excluded.before_hash,
			after_hash = excluded.after_hash, has_copy = has_copy AND excluded.has_copy`,
		threadID, threadID, backup.Dir, backup.Path, backup.BeforeHash, backup.AfterHash, backup.Content, int64(backup.Mode), backup.HasCopy)
	if err != nil {
		return fmt.Errorf("save how %s was: %w", backup.Path, err)
	}
	return nil
}

// FileChanges returns the answers of a conversation that changed files, oldest first.
func (s *Store) FileChanges(ctx context.Context, threadID string) ([]domain.AnswerChanges, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT answer_id, COUNT(*), SUM(outcome = 'restored'), SUM(outcome = 'kept')
		FROM file_changes WHERE thread_id = ? AND `+isNetChange+` GROUP BY answer_id ORDER BY MIN(id)`, threadID)
	if err != nil {
		return nil, fmt.Errorf("list changed files: %w", err)
	}
	defer rows.Close()
	var answers []domain.AnswerChanges
	for rows.Next() {
		var answer domain.AnswerChanges
		if err := rows.Scan(&answer.AnswerID, &answer.Files, &answer.Restored, &answer.Kept); err != nil {
			return nil, err
		}
		answers = append(answers, answer)
	}
	return answers, rows.Err()
}

// FileBackups returns what an answer changed and was not undone yet.
func (s *Store) FileBackups(ctx context.Context, threadID, answerID string) ([]domain.FileBackup, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT id, dir, path, before_hash, after_hash, content, mode, has_copy, interrupted
		FROM file_changes WHERE thread_id = ? AND answer_id = ? AND outcome = '' AND `+isNetChange+` ORDER BY path`, threadID, answerID)
	if err != nil {
		return nil, fmt.Errorf("read changed files: %w", err)
	}
	defer rows.Close()
	var backups []domain.FileBackup
	for rows.Next() {
		var backup domain.FileBackup
		if err := rows.Scan(&backup.ID, &backup.Dir, &backup.Path, &backup.BeforeHash, &backup.AfterHash, &backup.Content, &backup.Mode, &backup.HasCopy, &backup.Interrupted); err != nil {
			return nil, err
		}
		backups = append(backups, backup)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(backups) == 0 {
		return nil, fmt.Errorf("changes to undo: %w", domain.ErrNotFound)
	}
	return backups, nil
}

// FinishUndo records what happened to each file. The copies are not needed anymore.
func (s *Store) FinishUndo(ctx context.Context, outcomes map[int64]domain.UndoOutcome) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		for id, outcome := range outcomes {
			if _, err := tx.ExecContext(ctx, "UPDATE file_changes SET outcome = ?, content = NULL WHERE id = ?", outcome, id); err != nil {
				return fmt.Errorf("record undo: %w", err)
			}
		}
		return nil
	})
}
