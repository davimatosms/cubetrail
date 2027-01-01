package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const connectionColumns = "id, slug, name, url, trusts_read_only, tools, created_at, command"

// CreateConnection saves a connected app. No agent can use it yet.
func (s *Store) CreateConnection(ctx context.Context, connection domain.Connection) error {
	tools, err := json.Marshal(connection.Tools)
	if err != nil {
		return fmt.Errorf("save app: %w", err)
	}
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		if err := checkConnectionName(ctx, tx, connection); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO connections ("+connectionColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
			connection.ID, connection.Slug, connection.Name, connection.URL, connection.TrustsReadOnly, string(tools), connection.CreatedAt.UnixMilli(), connection.Command)
		if err != nil {
			return fmt.Errorf("save app: %w", err)
		}
		return nil
	})
}

// CheckConnectionName fails when another app already has the name.
func (s *Store) CheckConnectionName(ctx context.Context, connection domain.Connection) error {
	return checkConnectionName(ctx, s.db, connection)
}

func checkConnectionName(ctx context.Context, db interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}, connection domain.Connection) error {
	var exists bool
	if err := db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM connections WHERE slug = ?)", connection.Slug).Scan(&exists); err != nil {
		return fmt.Errorf("check app name: %w", err)
	}
	if exists {
		return fmt.Errorf("there is already an app called %s: %w", connection.Name, domain.ErrConflict)
	}
	return nil
}

// SaveConnectionTools replaces the tools that the app offers.
func (s *Store) SaveConnectionTools(ctx context.Context, id string, tools []domain.AppTool) error {
	encoded, err := json.Marshal(tools)
	if err != nil {
		return fmt.Errorf("save app tools: %w", err)
	}
	result, err := s.db.ExecContext(ctx, "UPDATE connections SET tools = ? WHERE id = ?", string(encoded), id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("save app tools: %w", err)
	}
	return nil
}

// DeleteConnection forgets an app and who could use it.
func (s *Store) DeleteConnection(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM connections WHERE id = ?", id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("remove app: %w", err)
	}
	return nil
}

// Connection returns one app by ID.
func (s *Store) Connection(ctx context.Context, id string) (domain.Connection, error) {
	connections, err := s.queryConnections(ctx, "WHERE id = ?", id)
	if err != nil {
		return domain.Connection{}, err
	}
	if len(connections) == 0 {
		return domain.Connection{}, fmt.Errorf("app: %w", domain.ErrNotFound)
	}
	return connections[0], nil
}

// Connections returns every app, oldest first.
func (s *Store) Connections(ctx context.Context) ([]domain.Connection, error) {
	return s.queryConnections(ctx, "")
}

// AgentConnections returns the apps that an agent may use.
func (s *Store) AgentConnections(ctx context.Context, agentID string) ([]domain.Connection, error) {
	return s.queryConnections(ctx, "WHERE id IN (SELECT connection_id FROM agent_connections WHERE agent_id = ?)", agentID)
}

func (s *Store) queryConnections(ctx context.Context, where string, args ...any) ([]domain.Connection, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+connectionColumns+`,
		(SELECT json_group_array(agent_id) FROM (SELECT agent_id FROM agent_connections WHERE connection_id = connections.id ORDER BY agent_id))
		FROM connections `+where+` ORDER BY created_at, rowid`, args...)
	if err != nil {
		return nil, fmt.Errorf("read apps: %w", err)
	}
	defer rows.Close()
	connections := []domain.Connection{}
	for rows.Next() {
		var connection domain.Connection
		var tools, agents string
		var createdAt int64
		if err := rows.Scan(&connection.ID, &connection.Slug, &connection.Name, &connection.URL, &connection.TrustsReadOnly, &tools, &createdAt, &connection.Command, &agents); err != nil {
			return nil, fmt.Errorf("read apps: %w", err)
		}
		if err := json.Unmarshal([]byte(tools), &connection.Tools); err != nil {
			return nil, fmt.Errorf("read app tools: %w", err)
		}
		if err := json.Unmarshal([]byte(agents), &connection.AgentIDs); err != nil {
			return nil, fmt.Errorf("read app agents: %w", err)
		}
		connection.CreatedAt = time.UnixMilli(createdAt).UTC()
		connections = append(connections, connection)
	}
	return connections, rows.Err()
}

// SetConnectionTrust decides whether the tools that claim to only read run without approval.
func (s *Store) SetConnectionTrust(ctx context.Context, id string, trustsReadOnly bool) error {
	result, err := s.db.ExecContext(ctx, "UPDATE connections SET trusts_read_only = ? WHERE id = ?", trustsReadOnly, id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("save app approval: %w", err)
	}
	return nil
}

// SetConnectionAgents replaces the list of agents that may use an app.
func (s *Store) SetConnectionAgents(ctx context.Context, connectionID string, agentIDs []string) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM agent_connections WHERE connection_id = ?", connectionID); err != nil {
			return fmt.Errorf("allow app: %w", err)
		}
		for _, agentID := range agentIDs {
			// Selecting from both tables inserts nothing when one of them does not exist.
			result, err := tx.ExecContext(ctx, `INSERT INTO agent_connections (agent_id, connection_id)
				SELECT agents.id, connections.id FROM agents, connections WHERE agents.id = ? AND connections.id = ?
				ON CONFLICT DO UPDATE SET agent_id = excluded.agent_id`, agentID, connectionID)
			if err := requireAffectedRow(result, err); err != nil {
				return fmt.Errorf("allow app for the agent: %w", err)
			}
		}
		return nil
	})
}

// MayUseConnection reports whether the user still lets an agent use an app.
func (s *Store) MayUseConnection(ctx context.Context, agentID, connectionID string) (allowed bool, err error) {
	err = s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM agent_connections WHERE agent_id = ? AND connection_id = ?)", agentID, connectionID).Scan(&allowed)
	if err != nil {
		return false, fmt.Errorf("check app permission: %w", err)
	}
	return allowed, nil
}
