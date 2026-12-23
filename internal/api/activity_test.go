package api

import (
	"fmt"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestActivityAndUsage(t *testing.T) {
	server, store := newServerWithStore(t)
	start := time.Date(2026, 1, 5, 9, 0, 0, 0, time.UTC)
	threads := map[string]domain.Thread{}
	for _, agent := range []string{"coder", "revisor"} {
		thread, _ := domain.NewThread(agent, agent, start)
		if err := store.CreateThread(t.Context(), thread); err != nil {
			t.Fatal(err)
		}
		threads[agent] = thread
	}
	for i, message := range []domain.Message{
		{AgentID: "coder", Role: domain.RoleUser, Content: "pedido"},
		{AgentID: "coder", Role: domain.RoleAgent, Content: "vou ler", ToolCalls: []domain.ToolCall{{ID: "1", Name: "fs_read", Arguments: []byte("{}")}}, Provider: "ollama", Model: "qwen", Usage: domain.Usage{TokensIn: 100, TokensOut: 10, CachedTokens: 50}},
		{AgentID: "coder", Role: domain.RoleAgent, Content: "pronto", Provider: "ollama", Model: "qwen", Usage: domain.Usage{TokensIn: 200, TokensOut: 20}},
		{AgentID: "revisor", Role: domain.RoleAgent, Content: "revisado", Provider: "claude-code", Model: "haiku", Usage: domain.Usage{TokensIn: 1000, TokensOut: 5}},
		{AgentID: "revisor", Role: domain.RoleEvent, Content: "não conseguiu", Status: domain.StatusFailed},
	} {
		message.ID, message.ThreadID, message.CreatedAt = fmt.Sprint("m", i), threads[message.AgentID].ID, start.Add(time.Duration(i)*time.Hour)
		if message.Status == "" {
			message.Status = domain.StatusComplete
		}
		if _, err := store.AppendMessage(t.Context(), message); err != nil {
			t.Fatal(err)
		}
	}
	ids := func(query string) (found []string, cursor string) {
		page := call(t, server, "GET", "/api/activity?"+query, "", 200)
		for _, entry := range page["activity"].([]any) {
			found = append(found, entry.(map[string]any)["id"].(string))
		}
		return found, page["next_cursor"].(string)
	}
	first, cursor := ids("limit=2")
	second, end := ids("limit=2&cursor=" + cursor)
	if fmt.Sprint(first, second, end) != "[m4 m3] [m2]" {
		t.Fatalf("got %v, %v, %q", first, second, end)
	}
	if got, _ := ids("agent_id=revisor&until=2026-01-05T10:00:00-03:00"); fmt.Sprint(got) != "[m3]" {
		t.Fatalf("got %v", got)
	}
	call(t, server, "GET", "/api/activity?cursor=x", "", 400)
	call(t, server, "GET", "/api/usage?since=ontem", "", 400)

	// The usage survives the thread.
	if err := store.DeleteThread(t.Context(), threads["coder"].ID); err != nil {
		t.Fatal(err)
	}
	number := func(value any, keys ...string) any {
		for _, key := range keys {
			value = value.(map[string]any)[key]
		}
		return value
	}
	usage := call(t, server, "GET", "/api/usage", "", 200)
	if number(usage, "total", "total") != 1335.0 || number(usage, "total", "cached_tokens") != 50.0 || number(usage, "origins", "local", "total") != 330.0 || number(usage, "origins", "plan", "total") != 1005.0 {
		t.Fatalf("got %v", usage)
	}
	if agents := usage["agents"].([]any); len(agents) != 2 || number(agents[0], "agent_id") != "revisor" {
		t.Fatalf("got %v", agents)
	}
	today := call(t, server, "GET", "/api/usage?agent_id=coder&since=2026-01-05T11:00:00Z", "", 200)
	if number(today, "total", "total") != 220.0 || len(today["models"].([]any)) != 1 {
		t.Fatalf("got %v", today)
	}
}
