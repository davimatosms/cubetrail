package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/apps"
	"github.com/davimatosms/cubetrail/internal/browser"
	"github.com/davimatosms/cubetrail/internal/chatgpt"
	"github.com/davimatosms/cubetrail/internal/claudecode"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/ollama"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
	"github.com/davimatosms/cubetrail/internal/scheduler"
	"github.com/davimatosms/cubetrail/internal/secrets"
	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/triggers"
	"github.com/davimatosms/cubetrail/internal/worktree"
	"github.com/zalando/go-keyring"
)

func newServerWithStore(t *testing.T) (*Server, *memory.Store) {
	t.Helper()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	hub, logger := events.NewHub(), slog.New(slog.DiscardHandler)
	identities, err := memory.OpenIdentityStore(filepath.Join(t.TempDir(), "agents"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { identities.Close() })
	keyring.MockInit()
	resolver := models.NewResolver(store, secrets.NewVault("CubeTrail"), nil, nil, "http://127.0.0.1:0")
	localModels := ollama.NewClient("http://127.0.0.1:0")
	downloads := ollama.NewDownloads(localModels, hub)
	t.Cleanup(downloads.Close)
	library, err := skills.Open(store, filepath.Join(t.TempDir(), "skills"))
	if err != nil {
		t.Fatal(err)
	}
	runner := orchestrator.NewRunner(orchestrator.Options{
		Store: store, Identities: identities, Hub: hub, Logger: logger,
		Models: resolver, Skills: library, Hooks: &hooks.Runner{Store: store},
	})
	schedules, err := scheduler.Start(t.Context(), store, runner, triggers.Watcher{Store: store}, hub, logger)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { runner.Close(); schedules.Close() })
	return newTestServer(Options{Phones: true, Store: store, Apps: apps.NewManager(store, secrets.NewVault("CubeTrail"), nil), Worktrees: worktree.NewManager(store, filepath.Join(t.TempDir(), "worktrees")), DataDir: t.TempDir(), Identities: identities, Skills: library, Hooks: &hooks.Runner{Store: store}, Hub: hub, Runner: runner, Schedules: schedules, Models: resolver, Ollama: localModels, ClaudeCode: claudecode.NewClient(), ChatGPT: chatgpt.NewClient(secrets.NewVault("CubeTrail"), nil), Downloads: downloads, Browser: browser.New(t.TempDir(), func(string) {})}), store
}

// call sends a request, checks the status and decodes the answer.
func call(t *testing.T, server *Server, method, path, body string, wantStatus int) map[string]any {
	t.Helper()
	response := respond(server, newRequest(method, path, body))
	if response.Code != wantStatus {
		t.Fatalf("%s %s: got %d, want %d: %s", method, path, response.Code, wantStatus, response.Body)
	}
	var decoded map[string]any
	if response.Body.Len() > 0 {
		if err := json.Unmarshal(response.Body.Bytes(), &decoded); err != nil {
			t.Fatal(err)
		}
	}
	return decoded
}

func TestAgentLifecycle(t *testing.T) {
	server, _ := newServerWithStore(t)
	const draft = `{"name":"Pesquisador","color":"lime","accessory":"gradcap","permissions":{"read_files":"ask"}}`
	created := call(t, server, "POST", "/api/agents", draft, 201)
	path := "/api/agents/" + created["id"].(string)

	call(t, server, "POST", "/api/agents", draft, 409)
	updated := call(t, server, "PATCH", path, `{"role":"Lê documentação","permissions":{"write_files":"allow"}}`, 200)
	permissions := fmt.Sprint(updated["permissions"])
	if updated["name"] != "Pesquisador" || updated["slug"] != "pesquisador" || permissions != "map[read_files:ask run_commands:ask write_files:allow]" {
		t.Fatalf("partial update changed other fields: %v", updated)
	}
	refused := call(t, server, "PATCH", path, `{"max_steps":0}`, 400)
	if field := refused["error"].(map[string]any)["field"]; field != "max_steps" {
		t.Fatalf("got field %v", field)
	}
	call(t, server, "PATCH", path, `{"slug":"outro"}`, 400)
	call(t, server, "PUT", path+"/soul", `{"content":"Cite as fontes."}`, 200)
	if soul := call(t, server, "GET", path+"/soul", "", 200); soul["content"] != "Cite as fontes." {
		t.Fatalf("got %v", soul)
	}
	call(t, server, "PUT", "/api/agents/ninguem/memory", `{"content":"x"}`, 404)
	if agents := call(t, server, "GET", "/api/agents", "", 200)["agents"].([]any); len(agents) != 5 {
		t.Fatalf("got %d agents", len(agents))
	}
	call(t, server, "DELETE", path, "", 204)
	call(t, server, "GET", path, "", 404)
	call(t, server, "PATCH", path, `{"role":"x"}`, 404)
}

func TestThreadLifecycleAndMessagePages(t *testing.T) {
	server, store := newServerWithStore(t)
	call(t, server, "POST", "/api/threads", `{"agent_id":"ninguem","title":"x"}`, 404)
	call(t, server, "POST", "/api/threads", `{"agent_id":"coder","title":" "}`, 400)
	id := call(t, server, "POST", "/api/threads", `{"agent_id":"coder","title":"Loop"}`, 201)["id"].(string)
	for index := range 3 {
		_, err := store.AppendMessage(t.Context(), domain.Message{
			ID: domain.NewID(), ThreadID: id, Role: domain.RoleUser, Content: fmt.Sprint(index), Status: domain.StatusComplete, CreatedAt: time.Now(),
		})
		if err != nil {
			t.Fatal(err)
		}
	}

	path := "/api/threads/" + id
	latest := call(t, server, "GET", path+"/messages?limit=2", "", 200)
	first := latest["messages"].([]any)[0].(map[string]any)
	if first["content"] != "1" || latest["has_more"] != true {
		t.Fatalf("unexpected page: %v", latest)
	}
	older := call(t, server, "GET", fmt.Sprintf("%s/messages?before=%.0f", path, first["position"]), "", 200)
	if len(older["messages"].([]any)) != 1 || older["has_more"] != false {
		t.Fatalf("unexpected page: %v", older)
	}
	for _, query := range []string{"limit=0", "limit=201", "before=-1", "before=x"} {
		call(t, server, "GET", path+"/messages?"+query, "", 400)
	}
	if renamed := call(t, server, "PATCH", path, `{"title":"Outro"}`, 200); renamed["title"] != "Outro" {
		t.Fatalf("got %v", renamed)
	}
	call(t, server, "DELETE", path, "", 204)
	call(t, server, "GET", path+"/messages", "", 404)
}

func TestErrorsFollowOneFormat(t *testing.T) {
	server, _ := newServerWithStore(t)
	body := respond(server, newRequest("GET", "/api/threads/x", "")).Body.String()
	if strings.TrimSpace(body) != `{"error":{"code":"not_found","message":"conversation: not found"}}` {
		t.Fatalf("got %s", body)
	}
}

func TestSettingsApplyWithoutRestart(t *testing.T) {
	server, _ := newServerWithStore(t)
	project := t.TempDir()
	body := fmt.Sprintf(`{"project_dir":%q,"max_steps":12,"complex_model":{"provider":"ollama","model":"qwen3:8b"}}`, project)
	call(t, server, "PATCH", "/api/settings", body, 200)
	if agent := call(t, server, "POST", "/api/agents", `{"name":"Novo","color":"red","accessory":"none"}`, 201); agent["max_steps"] != 12.0 {
		t.Fatalf("new agent ignored the default: %v", agent["max_steps"])
	}
	for _, bad := range []string{`{"project_dir":"/"}`, `{"max_steps":0}`, `{"tool_output_limit":1}`, `{"simple_model":{"provider":"ollama"}}`} {
		call(t, server, "PATCH", "/api/settings", bad, 400)
	}
	if settings := call(t, server, "GET", "/api/settings", "", 200); settings["max_steps"] != 12.0 || settings["tool_output_limit"] != 4000.0 {
		t.Fatalf("got %v", settings)
	}
}

func TestProviderKeysAreNeverReturned(t *testing.T) {
	server, _ := newServerWithStore(t)
	const key = "chave-secreta-de-teste-1234"
	if err := keyring.Set("CubeTrail", "provider/openai", key); err != nil {
		t.Fatal(err)
	}
	body := respond(server, newRequest("GET", "/api/providers", "")).Body.String()
	if strings.Contains(body, key) || !strings.Contains(body, `"id":"openai","name":"OpenAI","connected":true,"key_hint":"1234"`) {
		t.Fatalf("got %s", body)
	}
	call(t, server, "DELETE", "/api/providers/openai/key", "", 204)
	call(t, server, "GET", "/api/providers/openai/models", "", 400)
	call(t, server, "PUT", "/api/providers/nada/key", `{"key":"x"}`, 404)
	call(t, server, "PUT", "/api/providers/openai/key", `{"key":"com espaço"}`, 400)
}

func TestTeamChangesReachEveryPage(t *testing.T) {
	server, _ := newServerWithStore(t)
	subscription := server.hub.Subscribe()
	defer subscription.Cancel()
	expectEvent := func(step string) {
		t.Helper()
		select {
		case event := <-subscription.Events:
			if !bytes.Contains(event, []byte(`"agents.updated"`)) {
				t.Fatalf("%s: got %s", step, event)
			}
		case <-time.After(time.Second):
			t.Fatalf("%s: no event", step)
		}
	}
	id := call(t, server, "POST", "/api/agents", `{"name":"Newcomer","color":"blue","accessory":"none"}`, 201)["id"].(string)
	expectEvent("create")
	call(t, server, "PATCH", "/api/agents/"+id, `{"name":"Builder"}`, 200)
	expectEvent("update")
	call(t, server, "DELETE", "/api/agents/"+id, "", 204)
	expectEvent("delete")
}
