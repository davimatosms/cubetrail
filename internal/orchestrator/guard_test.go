package orchestrator

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestGuardOnlyStopsConsecutiveRepetition(t *testing.T) {
	agent := domain.Agent{ID: "coder", MaxSteps: 8}
	test := domain.ToolCall{Name: "shell_exec", Arguments: json.RawMessage(`{"command":"go test"}`)}
	edit := domain.ToolCall{Name: "fs_write", Arguments: json.RawMessage(`{}`)}
	turn := newGuard(0)
	for _, call := range []domain.ToolCall{test, test, edit, test, test} {
		if err := turn.beforeToolCall(agent, call); err != nil {
			t.Fatalf("legitimate call refused: %v", err)
		}
	}
	if err := turn.beforeToolCall(agent, test); err == nil {
		t.Fatal("third identical call in a row was accepted")
	}
}

func TestTokenBudgetIsSharedByTheWholeTurn(t *testing.T) {
	calls := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		calls++
		response := llm.Response{Text: "@reviewer revise", Usage: domain.Usage{TokensIn: 500, TokensOut: 100}}
		if strings.HasPrefix(request.Messages[0].Content, "You are Reviewer") {
			response.Text = "@coder corrija"
		}
		return response, nil
	}))
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.TurnTokenBudget = 1000
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for range 2 { // The budget is new for each user message.
		calls = 0
		f.send(t, "comece")
		if reason := f.waitFor(t, events.AgentError)["reason"].(string); !strings.Contains(reason, "1000 tokens") {
			t.Fatalf("got %q", reason)
		}
		f.waitUntilIdle(t)
		if calls != 2 {
			t.Fatalf("got %d calls, want 2", calls)
		}
	}
}
