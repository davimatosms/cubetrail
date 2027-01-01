// Package apps connects agents to the apps of the user, through MCP servers.
package apps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/oauth"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	maxTools            = 200
	maxSchemaBytes      = 64 << 10
	maxDescriptionRunes = 4_000
)

// ErrUnavailable means that the app did not answer as expected.
var ErrUnavailable = errors.New("the app did not respond")

// Vault keeps the credentials.
type Vault interface {
	Get(name string) (string, error)
	Set(name, secret string) error
	Delete(name string) error
}

// Manager owns the connected apps.
type Manager struct {
	store       *memory.Store
	vault       Vault
	openBrowser func(ctx context.Context, address string) error

	codeServers map[string]codeServer
	pollUnit    time.Duration // A second, except in tests.

	credentials sync.Mutex // One use of a refresh token at a time, because it changes each time.
	accesses    map[string]access

	signIn    oauth.Login
	mu        sync.Mutex
	lastLogin string // Connection of the last successful sign-in.
	codeName  string // App that is waiting for the code.
	code      *LoginCode
	locals    map[string]*localApp
	closed    bool
}

// NewManager does not connect to anything.
func NewManager(store *memory.Store, vault Vault, openBrowser func(ctx context.Context, address string) error) *Manager {
	return &Manager{store: store, vault: vault, openBrowser: openBrowser, codeServers: codeServers(), pollUnit: time.Second, accesses: map[string]access{}, locals: map[string]*localApp{}}
}

// Connect checks that the app answers before saving it. The token is optional.
func (m *Manager) Connect(ctx context.Context, name, address, token string, trustsReadOnly bool) (domain.Connection, error) {
	connection, err := domain.NewConnection(name, address, trustsReadOnly, time.Now().UTC())
	if err != nil {
		return domain.Connection{}, err
	}
	token = strings.TrimSpace(token)
	if strings.ContainsFunc(token, func(r rune) bool { return r <= ' ' || r > '~' }) {
		return domain.Connection{}, &domain.ValidationError{Field: "token", Message: "the token has spaces or invalid characters"}
	}
	if connection.Tools, err = withSession(ctx, connection, token, readTools); err != nil {
		return domain.Connection{}, err
	}
	if err := m.keep(ctx, connection, credential{Token: token}, m.store.CreateConnection); err != nil {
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
	offered, err := useApp(ctx, m, connection, readTools)
	if err != nil {
		return domain.Connection{}, err
	}
	if err := m.store.SaveConnectionTools(ctx, id, offered); err != nil {
		return domain.Connection{}, err
	}
	return m.store.Connection(ctx, id)
}

// Disconnect ends the access and forgets the app. revoked is false when the server could not
// be told, and then the user should remove CubeTrail in the settings of the app.
func (m *Manager) Disconnect(ctx context.Context, id string) (revoked bool, err error) {
	connection, err := m.store.Connection(ctx, id)
	if err != nil {
		return false, err
	}
	m.stopLocal(id)
	m.credentials.Lock()
	defer m.credentials.Unlock()
	if saved, err := m.load(id); err == nil {
		revoked = saved.revoke(ctx, connection)
	}
	delete(m.accesses, id)
	// The credential goes first: without it, nothing else can happen if the rest fails.
	if err := m.vault.Delete(vaultName(id)); err != nil {
		return revoked, err
	}
	return revoked, m.store.DeleteConnection(ctx, id)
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

func readTools(ctx context.Context, session *session) ([]domain.AppTool, error) {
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
			return nil, fmt.Errorf("the app offers more than %d tools", maxTools)
		}
	}
	// A stable order keeps the prompt cache valid.
	slices.SortFunc(offered, func(a, b domain.AppTool) int { return strings.Compare(a.Name, b.Name) })
	return offered, nil
}

func shorten(text string, limit int) string {
	if runes := []rune(text); len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return text
}
