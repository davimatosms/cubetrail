package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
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
	turn := newGuard(0, true)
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
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		calls++
		response := callTool("memory_save", fmt.Sprintf(`{"note":"step %d"}`, calls))
		if calls == 6 {
			response = llm.Response{Text: "@reviewer revise"}
		}
		response.Usage = domain.Usage{TokensIn: 900, TokensOut: 100}
		return response, nil
	}))
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.TurnTokenBudget = 1000
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	for range 2 { // The budget and the continuations are new for each user message.
		calls = 0
		f.send(t, "comece")
		if reason := f.waitFor(t, events.AgentError)["reason"].(string); !strings.Contains(reason, "1000 tokens") {
			t.Fatalf("got %q", reason)
		}
		f.waitUntilIdle(t)
		if calls != maxContinuations+1 {
			t.Fatalf("got %d calls, want %d", calls, maxContinuations+1)
		}
	}
}
