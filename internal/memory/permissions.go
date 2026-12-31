package memory

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// PermissionRules returns the rules of the user, oldest first, without those of removed projects.
func (s *Store) PermissionRules(ctx context.Context) ([]domain.PermissionRule, error) {
	return s.queryPermissionRules(ctx, "coalesce(project_id, '') NOT IN (SELECT id FROM projects WHERE hidden = 1)")
}

// PermissionRulesIn returns the rules that are worth in a project: its own and those of every project.
func (s *Store) PermissionRulesIn(ctx context.Context, projectID string) ([]domain.PermissionRule, error) {
	return s.queryPermissionRules(ctx, "project_id IS NULL OR project_id = ?", projectID)
}

func (s *Store) queryPermissionRules(ctx context.Context, where string, args ...any) ([]domain.PermissionRule, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, coalesce(project_id, ''), coalesce(agent_id, ''), coalesce(connection_id, ''), kind, pattern, effect, created_at FROM permission_rules WHERE "+where+" ORDER BY created_at, id", args...)
	if err != nil {
		return nil, fmt.Errorf("read permission rules: %w", err)
	}
	defer rows.Close()

	rules := []domain.PermissionRule{}
	for rows.Next() {
		var rule domain.PermissionRule
		var createdAt int64
		if err := rows.Scan(&rule.ID, &rule.ProjectID, &rule.AgentID, &rule.ConnectionID, &rule.Kind, &rule.Pattern, &rule.Effect, &createdAt); err != nil {
			return nil, fmt.Errorf("read permission rules: %w", err)
		}
		rule.CreatedAt = time.UnixMilli(createdAt).UTC()
		rules = append(rules, rule)
	}
	return rules, rows.Err()
}

// CreatePermissionRule saves a rule. Saving the same rule again changes nothing.
func (s *Store) CreatePermissionRule(ctx context.Context, rule domain.PermissionRule) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error { return insertPermissionRule(ctx, tx, rule) })
}

func insertPermissionRule(ctx context.Context, tx *sql.Tx, rule domain.PermissionRule) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO permission_rules (id, project_id, agent_id, connection_id, kind, pattern, effect, created_at)
		VALUES (?, nullif(?, ''), nullif(?, ''), nullif(?, ''), ?, ?, ?, ?) ON CONFLICT DO NOTHING`,
		rule.ID, rule.ProjectID, rule.AgentID, rule.ConnectionID, rule.Kind, rule.Pattern, rule.Effect, rule.CreatedAt.UnixMilli())
	if err != nil {
		return fmt.Errorf("save permission rule: %w", err)
	}
	return nil
}

// DeletePermissionRule removes a rule.
func (s *Store) DeletePermissionRule(ctx context.Context, id string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "DELETE FROM permission_rules WHERE id = ?", id))
}
