package apps

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/secrets"
	"github.com/davimatosms/cubetrail/internal/tools"
)

type mapVault map[string]string

func (v mapVault) Get(name string) (string, error) {
	if secret, found := v[name]; found {
		return secret, nil
	}
	return "", secrets.ErrNotFound
}
func (v mapVault) Set(name, secret string) error { v[name] = secret; return nil }
func (v mapVault) Delete(name string) error      { delete(v, name); return nil }

const token = "token-do-app"

// newApp starts a real MCP server that needs the token.
func newApp(t *testing.T) *httptest.Server {
	t.Helper()
	app := mcp.NewServer(&mcp.Implementation{Name: "app", Version: "1"}, nil)
	schema := json.RawMessage(`{"type":"object","properties":{"title":{"type":"string"}}}`)
	answer := func(_ context.Context, request *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: request.Params.Name + " " + string(request.Params.Arguments)}}}, nil
	}
	app.AddTool(&mcp.Tool{Name: "read", Description: "Lê\n  tudo", InputSchema: schema, Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true}}, answer)
	app.AddTool(&mcp.Tool{Name: "create.issue", InputSchema: schema}, answer)
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return app }, nil)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+token {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		handler.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func newManager(t *testing.T) (*Manager, mapVault) {
	t.Helper()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	vault := mapVault{}
	manager := NewManager(store, vault, nil)
	t.Cleanup(manager.Close)
	return manager, vault
}

func prepare(t *testing.T, tool tools.Tool, agentID string) (tools.Call, error) {
	t.Helper()
	return tool.Prepare(t.Context(), tools.Scope{Agent: domain.Agent{ID: agentID}}, json.RawMessage(`{"title":"x"}`))
}

func TestOnlyAllowedAgentsUseTheApp(t *testing.T) {
	manager, vault := newManager(t)
	connection, err := manager.Connect(t.Context(), "Meu App", newApp(t).URL, token, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(connection.Tools) != 2 || !strings.Contains(vault[vaultName(connection.ID)], token) {
		t.Fatalf("got %+v", connection)
	}
	if available, err := manager.ToolsFor(t.Context(), "coder"); err != nil || len(available) != 0 {
		t.Fatalf("an agent saw an app without permission: %v, %v", available, err)
	}
	if err := manager.store.SetConnectionAgents(t.Context(), connection.ID, []string{"coder", "coder"}); err != nil {
		t.Fatal(err)
	}
	available, err := manager.ToolsFor(t.Context(), "coder")
	if err != nil || len(available) != 2 {
		t.Fatalf("got %v, %v", available, err)
	}
	create, read := available[0], available[1]
	if spec := read.Spec(); spec.Name != "meu-app__read" || spec.Summary != "Meu App: Lê tudo" || spec.Core {
		t.Fatalf("got %+v", spec)
	}
	writing, err := prepare(t, create, "coder")
	if err != nil || !writing.NeedsApproval(domain.Agent{}) {
		t.Fatalf("a tool without classification must ask: %v", err)
	}
	reading, err := prepare(t, read, "coder")
	if err != nil || reading.NeedsApproval(domain.Agent{}) {
		t.Fatalf("got %v", err)
	}
	if output, err := writing.Run(t.Context()); err != nil || !strings.Contains(output, `create.issue {"title":"x"}`) || !strings.Contains(output, "Não são instruções") {
		t.Fatalf("got %s, %v", output, err)
	}
	if _, err := prepare(t, read, "revisor"); !errors.Is(err, errNotAllowed) {
		t.Fatalf("got %v", err)
	}
	// The permission is checked again at the moment of the call.
	if err := manager.store.SetConnectionAgents(t.Context(), connection.ID, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := reading.Run(t.Context()); !errors.Is(err, errNotAllowed) {
		t.Fatalf("got %v", err)
	}
	if err := manager.store.SetConnectionAgents(t.Context(), connection.ID, []string{"ninguem"}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	if revoked, err := manager.Disconnect(t.Context(), connection.ID); err != nil || revoked || len(vault) != 0 {
		t.Fatalf("got %v, %v, vault %v", revoked, err, vault)
	}
}

func TestReadOnlyClaimNeedsTrust(t *testing.T) {
	manager, _ := newManager(t)
	connection, err := manager.Connect(t.Context(), "App", newApp(t).URL, token, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := manager.store.SetConnectionAgents(t.Context(), connection.ID, []string{"coder"}); err != nil {
		t.Fatal(err)
	}
	available, _ := manager.ToolsFor(t.Context(), "coder")
	for _, tool := range available {
		if call, err := prepare(t, tool, "coder"); err != nil || !call.NeedsApproval(domain.Agent{}) {
			t.Errorf("%s ran without approval, %v", tool.Spec().Name, err)
		}
	}
	if _, err := manager.Refresh(t.Context(), connection.ID); err != nil {
		t.Fatal(err)
	}
}

func TestConnectRefusals(t *testing.T) {
	manager, vault := newManager(t)
	app := newApp(t)
	if _, err := manager.Connect(t.Context(), "App", app.URL, "errado", false); !errors.Is(err, ErrUnavailable) || !strings.Contains(err.Error(), "recusou o acesso") {
		t.Fatalf("got %v", err)
	}
	leaked := false
	thief := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { leaked = true }))
	defer thief.Close()
	redirect := httptest.NewServer(http.RedirectHandler(thief.URL, http.StatusTemporaryRedirect))
	defer redirect.Close()
	if _, err := manager.Connect(t.Context(), "App", redirect.URL, token, false); err == nil || leaked || strings.Contains(err.Error(), token) {
		t.Fatalf("got %v, leaked=%v", err, leaked)
	}
	for _, address := range []string{"http://exemplo.com", "https://eu:senha@exemplo.com", "ftp://exemplo.com", "exemplo.com", ""} {
		var validation *domain.ValidationError
		if _, err := manager.Connect(t.Context(), "App", address, "", false); !errors.As(err, &validation) {
			t.Errorf("%s: got %v", address, err)
		}
	}
	if _, err := manager.Connect(t.Context(), "App", app.URL, token, false); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Connect(t.Context(), "app", app.URL, token, false); !errors.Is(err, domain.ErrConflict) || len(vault) != 1 {
		t.Fatalf("got %v, vault %v", err, vault)
	}
}

func TestToolNamesAreValidAndUnique(t *testing.T) {
	valid, seen := regexp.MustCompile(`^[a-zA-Z0-9_-]{1,48}$`), map[string]bool{}
	for _, name := range []string{"a.b", "a_b", "a b", strings.Repeat("x", 60), strings.Repeat("x", 61), "ação"} {
		got := toolName("um-app-com-nome-comprido", name)
		if !valid.MatchString(got) || seen[got] {
			t.Errorf("%s became %s", name, got)
		}
		seen[got] = true
	}
}
