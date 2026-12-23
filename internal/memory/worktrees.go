package memory

import (
	"context"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const worktreeColumns = "thread_id, project_dir, subdir, branch, created_at"

// CreateWorktree records the isolated copy of a thread.
func (s *Store) CreateWorktree(ctx context.Context, worktree domain.Worktree) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO worktrees ("+worktreeColumns+") VALUES (?, ?, ?, ?, ?)",
		worktree.ThreadID, worktree.ProjectDir, worktree.Subdir, worktree.Branch, worktree.CreatedAt.UnixMilli())
	if err != nil {
		return fmt.Errorf("salvar cópia isolada: %w", err)
	}
	return nil
}

// Worktree returns the isolated copy of a thread.
func (s *Store) Worktree(ctx context.Context, threadID string) (domain.Worktree, error) {
	worktrees, err := s.queryWorktrees(ctx, "WHERE thread_id = ?", threadID)
	if err != nil {
		return domain.Worktree{}, err
	}
	if len(worktrees) == 0 {
		return domain.Worktree{}, fmt.Errorf("cópia isolada: %w", domain.ErrNotFound)
	}
	return worktrees[0], nil
}

// Worktrees returns every isolated copy, newest first.
func (s *Store) Worktrees(ctx context.Context) ([]domain.Worktree, error) {
	return s.queryWorktrees(ctx, "")
}

func (s *Store) queryWorktrees(ctx context.Context, where string, args ...any) ([]domain.Worktree, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+worktreeColumns+" FROM worktrees "+where+" ORDER BY created_at DESC, rowid DESC", args...)
	if err != nil {
		return nil, fmt.Errorf("ler cópias isoladas: %w", err)
	}
	defer rows.Close()
	worktrees := []domain.Worktree{}
	for rows.Next() {
		var worktree domain.Worktree
		var createdAt int64
		if err := rows.Scan(&worktree.ThreadID, &worktree.ProjectDir, &worktree.Subdir, &worktree.Branch, &createdAt); err != nil {
			return nil, fmt.Errorf("ler cópias isoladas: %w", err)
		}
		worktree.CreatedAt = time.UnixMilli(createdAt).UTC()
		worktrees = append(worktrees, worktree)
	}
	return worktrees, rows.Err()
}

// DeleteWorktree forgets the isolated copy of a thread.
func (s *Store) DeleteWorktree(ctx context.Context, threadID string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM worktrees WHERE thread_id = ?", threadID)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("remover cópia isolada: %w", err)
	}
	return nil
}
