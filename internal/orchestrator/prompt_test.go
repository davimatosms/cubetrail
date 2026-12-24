package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

func toolCall(id string) domain.ToolCall {
	return domain.ToolCall{ID: id, Name: "fs_read", Arguments: json.RawMessage(`{}`)}
}

func TestPromptGoesFromStableToVolatile(t *testing.T) {
	coder, reviewer := domain.Agent{ID: "coder", Name: "Coder"}, domain.Agent{ID: "revisor", Name: "Reviewer"}
	prompt := buildPrompt(promptInput{
		Agent: coder, Team: []domain.Agent{coder, reviewer}, Soul: "Alma", Rules: []workspace.RulesFile{{Name: "AGENTS.md", Content: "Use tabs"}}, Memory: "Lembrança", Summary: "Antes",
		History: []domain.Message{
			{Role: domain.RoleUser, Content: "oi"},
			{Role: domain.RoleAgent, AgentID: "coder", ToolCalls: []domain.ToolCall{toolCall("a"), toolCall("b")}},
			{Role: domain.RoleTool, ToolCallID: "a", Content: "achei"},
			{Role: domain.RoleEvent, Content: "evento"},
			{Role: domain.RoleAgent, AgentID: "revisor", Content: "revisei"},
		},
	})
	var got []string
	for _, message := range prompt {
		got = append(got, string(message.Role)+":"+message.Content)
	}
	if !strings.Contains(got[0], "Alma") || !strings.HasSuffix(got[0], "## AGENTS.md\n\nUse tabs") || strings.Contains(got[0], "Lembrança") || !strings.Contains(got[1], "Lembrança") || !strings.Contains(got[1], "Antes") {
		t.Fatalf("unexpected beginning: %q", got[:2])
	}
	want := []string{"user:oi", "assistant:", "tool:achei", "tool:" + interruptedToolResult, "user:[Reviewer]: revisei"}
	if strings.Join(got[2:], "|") != strings.Join(want, "|") {
		t.Fatalf("got %q, want %q", got[2:], want)
	}
}

func TestCompactionKeepsToolResultsWithTheirCall(t *testing.T) {
	text := func(role domain.MessageRole, tokens int) domain.Message {
		return domain.Message{Role: role, Content: strings.Repeat("a", (tokens-1)*3)}
	}
	history := []domain.Message{text(domain.RoleUser, 50), text(domain.RoleUser, 50), text(domain.RoleAgent, 10), text(domain.RoleTool, 30), text(domain.RoleTool, 30)}
	cases := map[string]struct{ limit, keep, want int }{
		"short enough":               {170, 10, 0},
		"cut at a message":           {100, 75, 2},
		"cut would split the result": {100, 35, 2},
		"last message is too big":    {100, 5, 2},
	}
	for name, tc := range cases {
		if got := compactionPoint(history, tc.limit, tc.keep); got != tc.want {
			t.Errorf("%s: got %d, want %d", name, got, tc.want)
		}
	}
}

func TestLongHistoryIsSummarizedOnce(t *testing.T) {
	summaries, failSummary := 0, true
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if request.Messages[0].Content != summaryInstructions {
			last := request.Messages[len(request.Messages)-1].Content
			return llm.Response{Text: "respondi " + last}, nil
		}
		summaries++
		if failSummary {
			return llm.Response{}, errors.New("sem memória")
		}
		return llm.Response{Text: "resumo", Usage: domain.Usage{TokensIn: 7}}, nil
	}))
	for range 5 {
		_, err := f.store.AppendMessage(t.Context(), domain.Message{
			ID: domain.NewID(), ThreadID: f.thread.ID, Role: domain.RoleUser, Content: strings.Repeat("x", 3000*3), Status: domain.StatusComplete, CreatedAt: time.Now(),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	ask := func(text string) {
		f.send(t, text)
		if end := f.waitFor(t, events.MessageEnd); end["status"] != "complete" {
			t.Fatalf("got %v", end)
		}
		f.waitUntilIdle(t)
	}
	ask("um") // The summary fails, and the agent still answers.
	failSummary = false
	ask("dois")
	ask("três")
	if summaries != 2 {
		t.Fatalf("got %d summaries, want 2", summaries)
	}
	thread, err := f.store.Thread(t.Context(), f.thread.ID)
	if err != nil || thread.Summary != "resumo" {
		t.Fatalf("summary=%q err=%v", thread.Summary, err)
	}
}
