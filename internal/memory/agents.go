package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const agentColumns = "id, slug, name, role, provider, model, workspace_mode, max_steps, color, accessory, created_at, pinned, hidden, seen_at, full_access, look"

// CreateAgent saves a new agent. It returns domain.ErrConflict when the slug is taken.
func (s *Store) CreateAgent(ctx context.Context, agent domain.Agent) error {
	look, err := encodeLook(agent.Look)
	if err != nil {
		return err
	}
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO agents ("+agentColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			agent.ID, agent.Slug, agent.Name, agent.Role, agent.Provider, agent.Model, agent.WorkspaceMode,
			agent.MaxSteps, agent.Color, agent.Accessory, agent.CreatedAt.UnixMilli(), agent.Pinned, agent.Hidden, agent.SeenAt.UnixMilli(), agent.FullAccess, look)
		if isUniqueViolation(err) {
			return fmt.Errorf("agent %q: %w", agent.Slug, domain.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("create agent: %w", err)
		}
		return replacePermissions(ctx, tx, agent)
	})
}

// UpdateAgent saves the editable fields. The slug and creation date never change.
func (s *Store) UpdateAgent(ctx context.Context, agent domain.Agent) error {
	look, err := encodeLook(agent.Look)
	if err != nil {
		return err
	}
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE agents
			SET name = ?, role = ?, provider = ?, model = ?, workspace_mode = ?, max_steps = ?, color = ?, accessory = ?, full_access = ?, look = ?
			WHERE id = ?`,
			agent.Name, agent.Role, agent.Provider, agent.Model, agent.WorkspaceMode, agent.MaxSteps, agent.Color, agent.Accessory, agent.FullAccess, look, agent.ID)
		if err := requireAffectedRow(result, err); err != nil {
			return fmt.Errorf("change agent: %w", err)
		}
		return replacePermissions(ctx, tx, agent)
	})
}

// ArrangeAgent changes how the agent appears in the list. What is nil stays as it is.
func (s *Store) ArrangeAgent(ctx context.Context, id string, pinned, hidden *bool, seenAt *time.Time) error {
	var seen *int64
	if seenAt != nil {
		at := seenAt.UnixMilli()
		seen = &at
	}
	result, err := s.db.ExecContext(ctx, "UPDATE agents SET pinned = coalesce(?, pinned), hidden = coalesce(?, hidden), seen_at = coalesce(?, seen_at) WHERE id = ?", pinned, hidden, seen, id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("arrange agent: %w", err)
	}
	return nil
}

// CopyAccess gives an agent the apps, skills and rules of another one, including what it can never do.
func (s *Store) CopyAccess(ctx context.Context, fromID, toID string) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		for _, query := range []string{
			"INSERT INTO agent_connections (agent_id, connection_id) SELECT ?, connection_id FROM agent_connections WHERE agent_id = ?",
			"INSERT INTO disabled_skills (agent_id, skill) SELECT ?, skill FROM disabled_skills WHERE agent_id = ?",
			"INSERT INTO permission_rules (id, agent_id, connection_id, kind, pattern, effect, created_at) SELECT lower(hex(randomblob(16))), ?, connection_id, kind, pattern, effect, created_at FROM permission_rules WHERE agent_id = ?",
		} {
			if _, err := tx.ExecContext(ctx, query, toID, fromID); err != nil {
				return fmt.Errorf("copy the access of an agent: %w", err)
			}
		}
		return nil
	})
}

// DeleteAgent removes the agent and everything that belongs only to it.
func (s *Store) DeleteAgent(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM agents WHERE id = ?", id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("remove agent: %w", err)
	}
	return nil
}

// Agent returns one agent by ID.
func (s *Store) Agent(ctx context.Context, id string) (domain.Agent, error) {
	agents, err := s.queryAgents(ctx, "WHERE id = ?", id)
	if err != nil {
		return domain.Agent{}, err
	}
	if len(agents) == 0 {
		return domain.Agent{}, fmt.Errorf("agent: %w", domain.ErrNotFound)
	}
	return agents[0], nil
}

// Agents returns every agent, oldest first.
func (s *Store) Agents(ctx context.Context) ([]domain.Agent, error) { return s.queryAgents(ctx, "") }

func (s *Store) queryAgents(ctx context.Context, where string, args ...any) ([]domain.Agent, error) {
	permissions, err := s.permissionsByAgent(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+agentColumns+" FROM agents "+where+" ORDER BY created_at, rowid", args...)
	if err != nil {
		return nil, fmt.Errorf("read agents: %w", err)
	}
	defer rows.Close()

	agents := []domain.Agent{}
	for rows.Next() {
		var agent domain.Agent
		var createdAt, seenAt int64
		var look sql.NullString
		err := rows.Scan(&agent.ID, &agent.Slug, &agent.Name, &agent.Role, &agent.Provider, &agent.Model,
			&agent.WorkspaceMode, &agent.MaxSteps, &agent.Color, &agent.Accessory, &createdAt, &agent.Pinned, &agent.Hidden, &seenAt, &agent.FullAccess, &look)
		if err != nil {
			return nil, fmt.Errorf("read agents: %w", err)
		}
		if look.Valid {
			if err := json.Unmarshal([]byte(look.String), &agent.Look); err != nil {
				return nil, fmt.Errorf("read the look of an agent: %w", err)
			}
		}
		agent.CreatedAt, agent.SeenAt = time.UnixMilli(createdAt).UTC(), time.UnixMilli(seenAt).UTC()
		agent.Permissions = permissions[agent.ID]
		agents = append(agents, agent)
	}
	return agents, rows.Err()
}

func encodeLook(look *domain.Look) (sql.NullString, error) {
	if look == nil {
		return sql.NullString{}, nil
	}
	content, err := json.Marshal(look)
	if err != nil {
		return sql.NullString{}, fmt.Errorf("save the look of an agent: %w", err)
	}
	return sql.NullString{String: string(content), Valid: true}, nil
}

func (s *Store) permissionsByAgent(ctx context.Context) (map[string]domain.Permissions, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT agent_id, action, policy FROM agent_permissions")
	if err != nil {
		return nil, fmt.Errorf("read permissions: %w", err)
	}
	defer rows.Close()

	byAgent := map[string]domain.Permissions{}
	for rows.Next() {
		var agentID string
		var action domain.Action
		var policy domain.Policy
		if err := rows.Scan(&agentID, &action, &policy); err != nil {
			return nil, fmt.Errorf("read permissions: %w", err)
		}
		if byAgent[agentID] == nil {
			byAgent[agentID] = domain.Permissions{}
		}
		byAgent[agentID][action] = policy
	}
	return byAgent, rows.Err()
}

func replacePermissions(ctx context.Context, tx *sql.Tx, agent domain.Agent) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM agent_permissions WHERE agent_id = ?", agent.ID); err != nil {
		return fmt.Errorf("save permissions: %w", err)
	}
	for action, policy := range agent.Permissions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO agent_permissions (agent_id, action, policy) VALUES (?, ?, ?)", agent.ID, action, policy); err != nil {
			return fmt.Errorf("save permissions: %w", err)
		}
	}
	return nil
}

func requireAffectedRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func isUniqueViolation(err error) bool {
	var sqliteErr *sqlite.Error
	return errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}
