package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// Hooks returns the hooks of the user, oldest first.
func (s *Store) Hooks(ctx context.Context) ([]domain.Hook, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, moment, tool, command, created_at FROM hooks ORDER BY created_at, id")
	if err != nil {
		return nil, fmt.Errorf("read hooks: %w", err)
	}
	defer rows.Close()
	hooks := []domain.Hook{}
	for rows.Next() {
		var hook domain.Hook
		var at int64
		if err := rows.Scan(&hook.ID, &hook.Moment, &hook.Tool, &hook.Command, &at); err != nil {
			return nil, fmt.Errorf("read hooks: %w", err)
		}
		hook.CreatedAt = time.UnixMilli(at).UTC()
		hooks = append(hooks, hook)
	}
	return hooks, rows.Err()
}

// CreateHook saves a hook.
func (s *Store) CreateHook(ctx context.Context, hook domain.Hook) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO hooks (id, moment, tool, command, created_at) VALUES (?, ?, ?, ?, ?)",
		hook.ID, hook.Moment, hook.Tool, hook.Command, hook.CreatedAt.UnixMilli())
	if err != nil {
		return fmt.Errorf("save hook: %w", err)
	}
	return nil
}

// DeleteHook removes a hook.
func (s *Store) DeleteHook(ctx context.Context, id string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "DELETE FROM hooks WHERE id = ?", id))
}

// TrustedHooks returns the digest that the user trusts in a project, or nothing.
func (s *Store) TrustedHooks(ctx context.Context, projectDir string) (string, error) {
	var digest string
	err := s.db.QueryRowContext(ctx, "SELECT digest FROM trusted_project_hooks WHERE project_dir = ?", projectDir).Scan(&digest)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("read trusted hooks: %w", err)
	}
	return digest, nil
}

// TrustHooks saves the digest that the user trusts. An empty one removes the trust.
func (s *Store) TrustHooks(ctx context.Context, projectDir, digest string) error {
	query, args := "INSERT INTO trusted_project_hooks (project_dir, digest) VALUES (?, ?) ON CONFLICT (project_dir) DO UPDATE SET digest = excluded.digest", []any{projectDir, digest}
	if digest == "" {
		query, args = "DELETE FROM trusted_project_hooks WHERE project_dir = ?", args[:1]
	}
	if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
		return fmt.Errorf("save trusted hooks: %w", err)
	}
	return nil
}
