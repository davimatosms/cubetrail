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
	"github.com/davimatosms/cubetrail/internal/models"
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
			{Role: domain.RoleEvent, AgentID: "coder", Content: "evento"},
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
	f := newFixture(t, sizedModel{20_000, func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if request.Messages[0].Content != summaryInstructions {
			last := request.Messages[len(request.Messages)-1].Content
			return llm.Response{Text: "respondi " + last}, nil
		}
		summaries++
		if failSummary {
			return llm.Response{}, errors.New("sem memória")
		}
		return llm.Response{Text: "resumo", Usage: domain.Usage{TokensIn: 7}}, nil
	}})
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

// sizedModel is a scriptedModel with a known window.
type sizedModel struct {
	window int
	scriptedModel
}

func (m sizedModel) Resolve(context.Context, domain.Agent, models.Complexity) (models.Selection, error) {
	return models.Selection{Provider: m.scriptedModel, ProviderName: "fake", Model: "fake-1", ContextWindow: func(context.Context) int { return m.window }}, nil
}

// A long history written with a large model has to fit when the user changes to a small one.
func TestEveryRequestFitsInASmallModel(t *testing.T) {
	const window = 4_096
	summaries := 0
	f := newFixture(t, sizedModel{window, func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		size := 0
		for _, message := range request.Messages {
			size += len(message.Content)
		}
		if size/bytesPerToken > window {
			t.Errorf("a request with %d tokens does not fit", size/bytesPerToken)
		}
		if request.Messages[0].Content == summaryInstructions {
			summaries++
			return llm.Response{Text: "resumo"}, nil
		}
		return llm.Response{Text: "fim"}, nil
	}})
	for index := range 12 {
		message := domain.Message{ID: domain.NewID(), ThreadID: f.thread.ID, Role: domain.RoleUser, Content: strings.Repeat("x", 2_400), Status: domain.StatusComplete, CreatedAt: time.Now()}
		// The summary does not shorten these two, but the request still has to fit.
		if index == 0 {
			message.Role, message.ToolCalls = domain.RoleAgent, []domain.ToolCall{{ID: "a", Name: "agent_ask", Arguments: json.RawMessage(`{"question":"` + strings.Repeat("q", 60_000) + `"}`)}}
		}
		if index == 1 {
			message.Role, message.ToolCallID, message.Content = domain.RoleTool, "a", strings.Repeat("a", 60_000)
		}
		if index == 11 {
			message.Role, message.ToolCallID, message.Content = domain.RoleTool, "c", strings.Repeat("y", 60_000)
		}
		if _, err := f.store.AppendMessage(t.Context(), message); err != nil {
			t.Fatal(err)
		}
	}
	f.send(t, "continue")
	f.waitUntilIdle(t)
	if summaries < 2 {
		t.Errorf("got %d summaries, want the history in parts", summaries)
	}
	notices := 0
	for _, message := range f.messages(t) {
		if message.Role == domain.RoleEvent && strings.Contains(message.Content, "summarized to fit the model") {
			notices++
		}
	}
	if notices != 1 {
		t.Errorf("got %d notices, want 1", notices)
	}
}

func TestHistoryLimitFollowsTheModelAndTheBudget(t *testing.T) {
	f := newFixture(t, nil)
	for window, want := range map[int]int{4_096: 3_072 - 100, 200_000: 20_000, 1_000: minHistoryTokens} {
		got, err := f.runner.historyLimit(t.Context(), models.Selection{ContextWindow: func(context.Context) int { return window }}, []llm.Message{{Content: strings.Repeat("a", 300)}}, nil)
		if err != nil || got != want {
			t.Errorf("window %d: got %d, %v, want %d", window, got, err, want)
		}
	}
}

func TestTheSummaryLeavesOutLongOutputs(t *testing.T) {
	long := strings.Repeat("z", 9_000)
	old := []domain.Message{
		{Role: domain.RoleUser, Content: "keep " + long},
		{Role: domain.RoleAgent, ToolCalls: []domain.ToolCall{{Name: "write_file", Arguments: json.RawMessage(`{"path":"a.go","content":"` + long + `"}`)}}, ProviderState: json.RawMessage(long)},
		{Role: domain.RoleTool, Content: "first line " + long + " last line"},
	}
	text := transcript("", shortenOutputs(old))
	for _, want := range []string{"keep " + long, `"path":"a.go"`, "first line", "last line"} {
		if !strings.Contains(text, want) {
			t.Errorf("the summary lost %.20q", want)
		}
	}
	if len(text) > len(long)+3*maxSummarizedOutput {
		t.Errorf("the summary reads %d characters", len(text))
	}
	if !strings.Contains(old[2].Content, long) || !strings.Contains(string(old[1].ToolCalls[0].Arguments), long) {
		t.Error("the history itself was cut")
	}
}

func TestTheSummaryKeepsAnswersThatCannotBeReadAgain(t *testing.T) {
	long := strings.Repeat("z", 9_000)
	for _, name := range []string{"agent_ask", "ask_user", "subtasks_run"} {
		arguments := `{"question":"` + long + `"}`
		text := transcript("", shortenOutputs([]domain.Message{
			{Role: domain.RoleAgent, ToolCalls: []domain.ToolCall{{ID: "1", Name: name, Arguments: json.RawMessage(arguments)}, {ID: "2", Name: "fs_read", Arguments: json.RawMessage(`{}`)}}},
			{Role: domain.RoleTool, ToolCallID: "1", Content: "answer " + long},
			{Role: domain.RoleTool, ToolCallID: "2", Content: "file " + long},
			// Some models use the same ids again in the next step.
			{Role: domain.RoleAgent, ToolCalls: []domain.ToolCall{{ID: "1", Name: "fs_read", Arguments: json.RawMessage(`{}`)}}},
			{Role: domain.RoleTool, ToolCallID: "1", Content: "other " + long},
		}))
		if !strings.Contains(text, arguments) || !strings.Contains(text, "answer "+long) {
			t.Errorf("%s: the summary lost part of the question or of the answer", name)
		}
		if strings.Contains(text, "file "+long) || strings.Contains(text, "other "+long) {
			t.Errorf("%s: the summary reads a whole file", name)
		}
	}
}
