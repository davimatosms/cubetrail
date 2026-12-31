package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/orchestrator"
	"github.com/davimatosms/cubetrail/internal/updates"
)

type fakeModel func(ctx context.Context) (string, error)

func (m fakeModel) Stream(ctx context.Context, _ llm.Request, _ func(string)) (llm.Response, error) {
	text, err := m(ctx)
	return llm.Response{Text: text}, err
}

func (m fakeModel) Resolve(context.Context, domain.Agent, models.Complexity) (models.Selection, error) {
	return models.Selection{Provider: m, ProviderName: "fake", Model: "fake", ContextWindow: func(context.Context) int { return 32_000 }}, nil
}

// newHandoffServer returns a server with a project and a conversation without messages.
func newHandoffServer(t *testing.T, model fakeModel) (server *Server, store *memory.Store, thread domain.Thread, project string) {
	t.Helper()
	server, store = newServerWithStore(t)
	server.updates = &updates.Checker{Current: "9.8.7"}
	server.runner.Models = orchestrator.ModelResolver(model)
	project = t.TempDir()
	if _, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	agents, err := store.Agents(t.Context())
	if err != nil || len(agents) == 0 {
		t.Fatalf("no agents: %v", err)
	}
	answer := call(t, server, "POST", "/api/threads", `{"agent_id":"`+agents[0].ID+`","title":"Test"}`, 201)
	if thread, err = store.Thread(t.Context(), answer["id"].(string)); err != nil {
		t.Fatal(err)
	}
	return server, store, thread, project
}

func say(t *testing.T, store *memory.Store, thread domain.Thread) {
	t.Helper()
	if _, err := store.AppendMessage(t.Context(), domain.Message{ID: domain.NewID(), ThreadID: thread.ID, Role: domain.RoleUser, Content: "stop the loop", Status: domain.StatusComplete, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
}

func TestWriteHandoffAnswersWithoutSaving(t *testing.T) {
	server, store, thread, project := newHandoffServer(t, func(context.Context) (string, error) {
		return "## Goal\nStop the loop.\n## How to check\nRun `API_KEY=abc123def npm test`", nil
	})
	path := "/api/threads/" + thread.ID + "/handoff"
	if answer := call(t, server, "POST", path, "", 409); answer["error"].(map[string]any)["code"] != "nothing_to_export" {
		t.Errorf("empty conversation: %v", answer)
	}
	say(t, store, thread)
	answer := call(t, server, "POST", path, "", 200)
	content := answer["content"].(string)
	if !strings.Contains(content, "- From: CubeTrail 9.8.7\n") || strings.Contains(content, "abc123def") || answer["hidden_keys"] != 1.0 {
		t.Errorf("got %v", answer)
	}
	if files, err := os.ReadDir(project); err != nil || len(files) != 0 {
		t.Errorf("the project changed: %v, %v", files, err)
	}
	call(t, server, "POST", "/api/threads/missing/handoff", "", 404)
}

func TestGivingUpTheHandoffStopsTheModel(t *testing.T) {
	started, stopped := make(chan struct{}), make(chan struct{})
	server, store, thread, _ := newHandoffServer(t, func(ctx context.Context) (string, error) {
		close(started)
		<-ctx.Done()
		close(stopped)
		return "", ctx.Err()
	})
	say(t, store, thread)
	// A real connection, because only its end tells the server that the user gave up.
	web := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		local := newRequest(r.Method, r.URL.Path, "").WithContext(r.Context())
		server.Handler().ServeHTTP(w, local)
	}))
	t.Cleanup(web.Close)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, "POST", web.URL+"/api/threads/"+thread.ID+"/handoff", nil)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		if response, err := http.DefaultClient.Do(request); err == nil {
			_, _ = io.Copy(io.Discard, response.Body)
			response.Body.Close()
		}
	}()
	waitForSignal(t, "start", started)
	cancel()
	waitForSignal(t, "stop", stopped)
}

func waitForSignal(t *testing.T, name string, signal <-chan struct{}) {
	t.Helper()
	select {
	case <-signal:
	case <-time.After(5 * time.Second):
		t.Fatalf("the model did not %s", name)
	}
}

func TestSaveHandoff(t *testing.T) {
	server, _, thread, project := newHandoffServer(t, nil)
	file := filepath.Join(project, "HANDOFF.md")
	save := func(content string, replace bool, wantStatus int, wantCode string) {
		t.Helper()
		body, err := json.Marshal(map[string]any{"thread_id": thread.ID, "content": content, "replace": replace})
		if err != nil {
			t.Fatal(err)
		}
		answer := call(t, server, "PUT", "/api/project/handoff", string(body), wantStatus)
		if wantCode != "" && answer["error"].(map[string]any)["code"] != wantCode {
			t.Errorf("got %v, want %s", answer, wantCode)
		}
	}
	expect := func(content string) {
		t.Helper()
		if saved, err := os.ReadFile(file); err != nil || string(saved) != content {
			t.Errorf("got %d bytes, %v, want %d", len(saved), err, len(content))
		}
	}

	save("  first\r\n\n", false, 204, "")
	expect("  first\r\n\n")
	save("second", false, 409, "file_exists")
	expect("  first\r\n\n")
	save("second", true, 204, "")
	expect("second")
	largest := strings.Repeat("\"\n", 1<<19)
	save(largest, true, 204, "")
	expect(largest)
	save(largest+"a", true, 400, "invalid_field")
	save(" \n", true, 400, "invalid_field")
	expect(largest)

	var store *memory.Store
	server, store = newServerWithStore(t)
	if err := store.CreateThread(t.Context(), domain.Thread{ID: thread.ID, AgentID: thread.AgentID, Title: "x"}); err != nil {
		t.Fatal(err)
	}
	save("text", true, 409, "no_project")
}

func TestPhonesDoNotExport(t *testing.T) {
	server, cookie := newPhoneServer(t)
	for _, route := range [][2]string{{"POST", "/api/threads/t1/handoff"}, {"PUT", "/api/project/handoff"}, {"POST", "/api/handoff/read"}} {
		if response := fromPhone(server, route[0], route[1], "{}", cookie); response.Code != 403 || !strings.Contains(response.Body.String(), "computer_only") {
			t.Errorf("%v: %d %s", route, response.Code, response.Body)
		}
	}
}

func TestReadHandoffHidesKeysAndRefusesWhatIsNotText(t *testing.T) {
	server, _ := newServerWithStore(t)
	got := call(t, server, "POST", "/api/handoff/read", "\ufeff# Handoff\r\napi_key=abc123def\n", 200)
	if content := got["content"].(string); !strings.HasPrefix(content, "# Handoff") || strings.Contains(content, "abc123def") || got["hidden_keys"] != 1.0 {
		t.Fatalf("got %v", got)
	}
	call(t, server, "POST", "/api/handoff/read", strings.Repeat("é", orchestrator.MaxAttachedText), 200)
	for name, content := range map[string]string{
		"empty": " \n", "binary": "a\x00b", "not UTF-8": "\xff\xfe#", "PDF": "%PDF-1.7", "long": strings.Repeat("a", orchestrator.MaxAttachedText+1), "huge": strings.Repeat("a", 1<<20),
	} {
		t.Run(name, func(t *testing.T) { call(t, server, "POST", "/api/handoff/read", content, 400) })
	}
}
