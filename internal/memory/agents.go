package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const agentColumns = "id, slug, name, role, provider, model, workspace_mode, max_steps, color, accessory, created_at"

// CreateAgent saves a new agent. It returns domain.ErrConflict when the slug is taken.
func (s *Store) CreateAgent(ctx context.Context, agent domain.Agent) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO agents ("+agentColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			agent.ID, agent.Slug, agent.Name, agent.Role, agent.Provider, agent.Model, agent.WorkspaceMode,
			agent.MaxSteps, agent.Color, agent.Accessory, agent.CreatedAt.UnixMilli())
		if isUniqueViolation(err) {
			return fmt.Errorf("agente %q: %w", agent.Slug, domain.ErrConflict)
		}
		if err != nil {
			return fmt.Errorf("criar agente: %w", err)
		}
		return replacePermissions(ctx, tx, agent)
	})
}

// UpdateAgent saves the editable fields. The slug and creation date never change.
func (s *Store) UpdateAgent(ctx context.Context, agent domain.Agent) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `UPDATE agents
			SET name = ?, role = ?, provider = ?, model = ?, workspace_mode = ?, max_steps = ?, color = ?, accessory = ?
			WHERE id = ?`,
			agent.Name, agent.Role, agent.Provider, agent.Model, agent.WorkspaceMode, agent.MaxSteps, agent.Color, agent.Accessory, agent.ID)
		if err := requireAffectedRow(result, err); err != nil {
			return fmt.Errorf("alterar agente: %w", err)
		}
		return replacePermissions(ctx, tx, agent)
	})
}

// DeleteAgent removes the agent and everything that belongs only to it.
func (s *Store) DeleteAgent(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM agents WHERE id = ?", id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("remover agente: %w", err)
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
		return domain.Agent{}, fmt.Errorf("agente: %w", domain.ErrNotFound)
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
		return nil, fmt.Errorf("ler agentes: %w", err)
	}
	defer rows.Close()

	agents := []domain.Agent{}
	for rows.Next() {
		var agent domain.Agent
		var createdAt int64
		err := rows.Scan(&agent.ID, &agent.Slug, &agent.Name, &agent.Role, &agent.Provider, &agent.Model,
			&agent.WorkspaceMode, &agent.MaxSteps, &agent.Color, &agent.Accessory, &createdAt)
		if err != nil {
			return nil, fmt.Errorf("ler agentes: %w", err)
		}
		agent.CreatedAt = time.UnixMilli(createdAt).UTC()
		agent.Permissions = permissions[agent.ID]
		agents = append(agents, agent)
	}
	return agents, rows.Err()
}

func (s *Store) permissionsByAgent(ctx context.Context) (map[string]domain.Permissions, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT agent_id, action, policy FROM agent_permissions")
	if err != nil {
		return nil, fmt.Errorf("ler permissões: %w", err)
	}
	defer rows.Close()

	byAgent := map[string]domain.Permissions{}
	for rows.Next() {
		var agentID string
		var action domain.Action
		var policy domain.Policy
		if err := rows.Scan(&agentID, &action, &policy); err != nil {
			return nil, fmt.Errorf("ler permissões: %w", err)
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
		return fmt.Errorf("salvar permissões: %w", err)
	}
	for action, policy := range agent.Permissions {
		if _, err := tx.ExecContext(ctx, "INSERT INTO agent_permissions (agent_id, action, policy) VALUES (?, ?, ?)", agent.ID, action, policy); err != nil {
			return fmt.Errorf("salvar permissões: %w", err)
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
