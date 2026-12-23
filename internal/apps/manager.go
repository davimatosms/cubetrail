// Package apps connects agents to the apps of the user, through MCP servers.
package apps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/secrets"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	maxTools            = 200
	maxSchemaBytes      = 64 << 10
	maxDescriptionRunes = 4_000
)

// ErrUnavailable means that the app did not answer as expected.
var ErrUnavailable = errors.New("o app não respondeu")

// Vault keeps the credentials.
type Vault interface {
	Get(name string) (string, error)
	Set(name, secret string) error
	Delete(name string) error
}

// Manager owns the connected apps.
type Manager struct {
	store *memory.Store
	vault Vault
}

// NewManager does not connect to anything.
func NewManager(store *memory.Store, vault Vault) *Manager {
	return &Manager{store: store, vault: vault}
}

func tokenName(connectionID string) string { return "connection/" + connectionID }

// token returns "" when the app needs none.
func (m *Manager) token(connectionID string) (string, error) {
	token, err := m.vault.Get(tokenName(connectionID))
	if errors.Is(err, secrets.ErrNotFound) {
		return "", nil
	}
	return token, err
}

// Connect checks that the app answers before saving it. The token is optional.
func (m *Manager) Connect(ctx context.Context, name, address, token string, trustsReadOnly bool) (domain.Connection, error) {
	connection, err := domain.NewConnection(name, address, trustsReadOnly, time.Now().UTC())
	if err != nil {
		return domain.Connection{}, err
	}
	token = strings.TrimSpace(token)
	if strings.ContainsFunc(token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return domain.Connection{}, &domain.ValidationError{Field: "token", Message: "o token tem espaços ou caracteres inválidos"}
	}
	if connection.Tools, err = listTools(ctx, connection, token); err != nil {
		return domain.Connection{}, err
	}
	if token != "" {
		if err := m.vault.Set(tokenName(connection.ID), token); err != nil {
			return domain.Connection{}, err
		}
	}
	if err := m.store.CreateConnection(ctx, connection); err != nil {
		if token != "" {
			err = errors.Join(err, m.vault.Delete(tokenName(connection.ID)))
		}
		return domain.Connection{}, err
	}
	return m.store.Connection(ctx, connection.ID)
}

// Refresh asks the app again what it can do.
func (m *Manager) Refresh(ctx context.Context, id string) (domain.Connection, error) {
	connection, err := m.store.Connection(ctx, id)
	if err != nil {
		return domain.Connection{}, err
	}
	token, err := m.token(id)
	if err != nil {
		return domain.Connection{}, err
	}
	offered, err := listTools(ctx, connection, token)
	if err != nil {
		return domain.Connection{}, err
	}
	if err := m.store.SaveConnectionTools(ctx, id, offered); err != nil {
		return domain.Connection{}, err
	}
	return m.store.Connection(ctx, id)
}

// Disconnect forgets the credential and the app.
func (m *Manager) Disconnect(ctx context.Context, id string) error {
	if _, err := m.store.Connection(ctx, id); err != nil {
		return err
	}
	// The credential goes first: without it, nothing else can happen if the rest fails.
	if err := m.vault.Delete(tokenName(id)); err != nil {
		return err
	}
	return m.store.DeleteConnection(ctx, id)
}

// ToolsFor returns the tools of the apps that the agent may use.
func (m *Manager) ToolsFor(ctx context.Context, agentID string) ([]tools.Tool, error) {
	connections, err := m.store.AgentConnections(ctx, agentID)
	if err != nil {
		return nil, err
	}
	var available []tools.Tool
	for _, connection := range connections {
		for _, offered := range connection.Tools {
			available = append(available, appTool{manager: m, connection: connection, tool: offered})
		}
	}
	return available, nil
}

func listTools(ctx context.Context, connection domain.Connection, token string) ([]domain.AppTool, error) {
	return withSession(ctx, connection, token, func(ctx context.Context, session *session) ([]domain.AppTool, error) {
		offered := []domain.AppTool{}
		for tool, err := range session.Tools(ctx, nil) {
			if err != nil {
				return nil, err
			}
			schema, err := json.Marshal(tool.InputSchema)
			if err != nil || len(schema) > maxSchemaBytes || !strings.HasPrefix(string(schema), "{") {
				continue // One strange tool does not spoil the others.
			}
			offered = append(offered, domain.AppTool{
				Name: tool.Name, Description: shorten(tool.Description, maxDescriptionRunes), Schema: schema,
				ReadOnly: tool.Annotations != nil && tool.Annotations.ReadOnlyHint,
			})
			if len(offered) > maxTools {
				return nil, fmt.Errorf("o app oferece mais de %d ferramentas", maxTools)
			}
		}
		// A stable order keeps the prompt cache valid.
		slices.SortFunc(offered, func(a, b domain.AppTool) int { return strings.Compare(a.Name, b.Name) })
		return offered, nil
	})
}

func shorten(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return text
}
