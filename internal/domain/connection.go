package domain

import (
	"encoding/json"
	"net"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

const maxConnectionName = 40

// AppTool is something a connected app can do, as the app describes it.
type AppTool struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Schema      json.RawMessage `json:"schema"`
	// ReadOnly is what the app claims. It only counts when the user trusts the app.
	ReadOnly bool `json:"read_only"`
}

// Connection is an app reached through an MCP server. Its credential is in the vault.
type Connection struct {
	ID string
	// Slug starts the name of each tool of the app.
	Slug string
	Name string
	URL  string
	// TrustsReadOnly lets the tools that claim to only read run without approval.
	TrustsReadOnly bool
	Tools          []AppTool
	AgentIDs       []string // The only agents that see the app.
	CreatedAt      time.Time
}

// NewConnection validates what the user informed.
func NewConnection(name, address string, trustsReadOnly bool, now time.Time) (Connection, error) {
	connection := Connection{ID: NewID(), Slug: Slugify(name), Name: strings.TrimSpace(name), TrustsReadOnly: trustsReadOnly, CreatedAt: now}
	if connection.Slug == "" || utf8.RuneCountInString(connection.Name) > maxConnectionName {
		return Connection{}, invalid("name", "informe um nome com até 40 caracteres")
	}
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" || !isSafeScheme(parsed) {
		return Connection{}, invalid("url", "informe um endereço https, sem usuário nem senha")
	}
	connection.URL = parsed.String()
	return connection, nil
}

// isSafeScheme accepts plain HTTP only on this computer, where nobody else can listen.
func isSafeScheme(address *url.URL) bool {
	if address.Scheme == "https" {
		return true
	}
	ip := net.ParseIP(address.Hostname())
	return address.Scheme == "http" && (address.Hostname() == "localhost" || ip != nil && ip.IsLoopback())
}
