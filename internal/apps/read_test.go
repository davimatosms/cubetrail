package apps

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func TestTriggerOnlyUsesWhatTheUserLetsTheAgentRead(t *testing.T) {
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	manager := NewManager(store, nil, nil)
	add := func(name string, trusts bool) string {
		connection, err := domain.NewConnection(name, "https://"+name+".example.com/mcp", trusts, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		connection.Tools = []domain.AppTool{{Name: "list", Schema: []byte("{}"), ReadOnly: true}, {Name: "send", Schema: []byte("{}")}}
		if err := store.CreateConnection(t.Context(), connection); err != nil {
			t.Fatal(err)
		}
		if err := store.SetConnectionAgents(t.Context(), connection.ID, []string{"coder"}); err != nil {
			t.Fatal(err)
		}
		return connection.ID
	}
	trusted, untrusted := add("trusted", true), add("untrusted", false)

	for name, test := range map[string]struct {
		agent, connection, tool string
		allowed                 bool
	}{
		"reads":            {"coder", trusted, "list", true},
		"changes the app":  {"coder", trusted, "send", false},
		"unknown tool":     {"coder", trusted, "other", false},
		"without trust":    {"coder", untrusted, "list", false},
		"agent without it": {"devops", trusted, "list", false},
		"unknown app":      {"coder", "none", "list", false},
	} {
		err := manager.CheckReadable(t.Context(), test.agent, domain.Trigger{Kind: domain.TriggerApp, ConnectionID: test.connection, Tool: test.tool})
		if (err == nil) != test.allowed {
			t.Errorf("%s: got %v", name, err)
		}
	}
}
