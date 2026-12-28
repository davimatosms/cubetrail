package orchestrator

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
)

const handoffAnswer = "Here it is:\n## Goal\nStop the loop.\n## State\nThe token limit works.\n### Details\nHalf done.\n## Agents\n- invented\n## Next steps\n1. Run `API_KEY=abc123def npm test`\n## How to check\n```sh\n## Goal\ngo test ./...\n```"

func (f *fixture) save(t *testing.T, message domain.Message) {
	t.Helper()
	message.ID, message.ThreadID, message.Status, message.CreatedAt = domain.NewID(), f.thread.ID, domain.StatusComplete, time.Now()
	if _, err := f.store.AppendMessage(t.Context(), message); err != nil {
		t.Fatal(err)
	}
}

func TestHandoffHasTheFormatAndOnlyWhatWasSaid(t *testing.T) {
	var requests []llm.Request
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		requests = append(requests, request)
		return llm.Response{Text: handoffAnswer, Usage: domain.Usage{TokensIn: 70, TokensOut: 30}}, nil
	}))
	if err := f.runner.Identities.Write("coder", memory.SoulFile, "# Rules\nRead first.\n## Goal\nWrite code."); err != nil {
		t.Fatal(err)
	}
	f.save(t, domain.Message{Role: domain.RoleUser, Content: "stop the loop, password=hunter2secret"})
	f.save(t, domain.Message{Role: domain.RoleAgent, AgentID: "coder", Content: "the limit works", ProviderState: []byte(`{"x":"state-data"}`),
		ToolCalls: []domain.ToolCall{{ID: "1", Name: "fs_read", Arguments: []byte(`{"path":"tool-data"}`)}}})
	f.save(t, domain.Message{Role: domain.RoleTool, ToolCallID: "1", Content: "file-data"})
	f.save(t, domain.Message{Role: domain.RoleEvent, Content: "event-data"})

	result, err := f.runner.WriteHandoff(t.Context(), f.thread.ID, "9.8.7")
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || len(requests[0].Tools) != 0 {
		t.Fatalf("got %d requests: %+v", len(requests), requests)
	}
	sent := requests[0].Messages[1].Content
	for _, private := range []string{"hunter2", "tool-data", "file-data", "event-data", "state-data"} {
		if strings.Contains(sent, private) {
			t.Errorf("the model received %q", private)
		}
	}
	if !strings.Contains(sent, "stop the loop") || !strings.Contains(sent, "the limit works") {
		t.Errorf("the conversation is missing: %s", sent)
	}

	var titles []string
	for line, isCode := range markdownLines(result.Content) {
		if strings.HasPrefix(line, "## ") && !isCode {
			titles = append(titles, strings.TrimPrefix(line, "## "))
		}
	}
	if strings.Join(titles, ",") != strings.Join(handoffSections, ",") {
		t.Errorf("got the sections %v in:\n%s", titles, result.Content)
	}
	for _, expected := range []string{"# Handoff\n\n- Format: handoff/1\n- From: CubeTrail 9.8.7\n- Date: " + time.Now().Format("2006-"), "The token limit works.", "**Details**", "**Rules**", "  Write code.", "## Decisions\nNothing recorded."} {
		if !strings.Contains(result.Content, expected) {
			t.Errorf("%q is missing in:\n%s", expected, result.Content)
		}
	}
	if strings.Count(result.Content, "\n### ") != 1 || strings.Contains(result.Content, "invented") {
		t.Errorf("only the agent of the conversation should be there:\n%s", result.Content)
	}
	if strings.Contains(result.Content, "abc123def") || result.HiddenKeys != 1 {
		t.Errorf("got %d hidden keys in:\n%s", result.HiddenKeys, result.Content)
	}

	if saved := f.messages(t); len(saved) != 4 {
		t.Errorf("the conversation changed: %d messages", len(saved))
	}
	usage, err := f.store.Usage(t.Context(), domain.Period{}, "")
	if err != nil || len(usage) != 1 || usage[0].Usage.Total() != 100 {
		t.Errorf("got usage %+v, %v", usage, err)
	}
}

func TestHandoffOfALongConversationMakesOneCall(t *testing.T) {
	calls, sent := 0, ""
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		calls++
		sent = request.Messages[1].Content
		return llm.Response{Text: handoffAnswer}, nil
	}))
	for _, name := range []string{"oldest-message", "middle", "newest-message"} {
		f.save(t, domain.Message{Role: domain.RoleUser, Content: name + strings.Repeat(" word", 30_000)})
	}
	f.save(t, domain.Message{Role: domain.RoleUser, Content: "last-words"})
	if _, err := f.runner.WriteHandoff(t.Context(), f.thread.ID, "1"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("got %d calls", calls)
	}
	for text, expected := range map[string]bool{"last-words": true, handoffCutNotice: true, "oldest-message": false} {
		if strings.Contains(sent, text) != expected {
			t.Errorf("%q in the request should be %v", text, expected)
		}
	}
}

func TestHandoffOfACompactedConversationLeavesTheSummaryOut(t *testing.T) {
	sent := ""
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		sent = request.Messages[1].Content
		return llm.Response{Text: "## State\n" + sent}, nil // The worst model copies all that it receives.
	}))
	f.save(t, domain.Message{Role: domain.RoleUser, Content: "before-the-summary"})
	f.save(t, domain.Message{Role: domain.RoleAgent, AgentID: "coder", Content: "answer-before"})
	f.save(t, domain.Message{Role: domain.RoleTool, ToolCallID: "1", Content: "tool-data"})
	messages := f.messages(t)
	if err := f.store.SaveSummary(t.Context(), f.thread.ID, "The file has tool-data", messages[len(messages)-1].Position); err != nil {
		t.Fatal(err)
	}
	f.save(t, domain.Message{Role: domain.RoleUser, Content: "after-the-summary"})
	result, err := f.runner.WriteHandoff(t.Context(), f.thread.ID, "1")
	if err != nil {
		t.Fatal(err)
	}
	for text, expected := range map[string]bool{"before-the-summary": true, "answer-before": true, "after-the-summary": true, "tool-data": false, handoffCutNotice: false} {
		if strings.Contains(sent, text) != expected {
			t.Errorf("%q in the request should be %v", text, expected)
		}
		if strings.Contains(result.Content, text) != expected {
			t.Errorf("%q in the file should be %v", text, expected)
		}
	}
}

func TestHandoffHidesTheWholePasswordFromTheModel(t *testing.T) {
	for _, message := range []string{"password=Zx81;aB77qwert", "postgres://me:p@ss81word@host/db"} {
		spoken := spokenMessages([]domain.Message{{Role: domain.RoleUser, Content: message}})
		for _, part := range []string{"Zx81", "aB77", "ss81"} {
			if strings.Contains(spoken[0].Content, part) {
				t.Errorf("%q became %q", message, spoken[0].Content)
			}
		}
	}
}

func TestHandoffRequestCutsTheOnlyMessageThatDoesNotFit(t *testing.T) {
	text := handoffRequest([]domain.Message{{Role: domain.RoleUser, Content: "start" + strings.Repeat("x", 5_000) + "end"}}, 1_000)
	if len(text) > 1_000 || !strings.Contains(text, "start") || !strings.Contains(text, "end") {
		t.Fatalf("got %d characters: %s", len(text), text)
	}
}

func TestHandoffRequestCountsNamesAndAttachments(t *testing.T) {
	message := domain.Message{Role: domain.RoleAgent, AgentID: "coder", Content: "ok", Attachments: []domain.Attachment{{Name: "a-long-file-name.png"}}}
	const limit = 2_000
	text := handoffRequest(slices.Repeat([]domain.Message{message}, 1_000), limit)
	if len(text) > limit || len(text) < limit-2*writtenSize(message) || !strings.HasPrefix(text, handoffCutNotice) {
		t.Fatalf("got %d characters: %s", len(text), text)
	}
}

func TestHandoffFailures(t *testing.T) {
	calls := 0
	answer, failure := "", error(nil)
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		calls++
		return llm.Response{Text: answer}, failure
	}))
	if _, err := f.runner.WriteHandoff(t.Context(), f.thread.ID, "1"); !errors.Is(err, ErrNothingToExport) || calls != 0 {
		t.Fatalf("empty conversation: %v after %d calls", err, calls)
	}
	f.save(t, domain.Message{Role: domain.RoleUser, Content: "hi"})
	for _, answer = range []string{"", "I cannot do it."} {
		if _, err := f.runner.WriteHandoff(t.Context(), f.thread.ID, "1"); !errors.Is(err, errNoHandoff) {
			t.Errorf("answer %q: %v", answer, err)
		}
	}
	failure = errors.New("no network")
	if _, err := f.runner.WriteHandoff(t.Context(), f.thread.ID, "1"); !errors.Is(err, failure) {
		t.Errorf("got %v", err)
	}
}

func TestCancelingTheHandoffStopsTheCall(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	f := newFixture(t, scriptedModel(func(ctx context.Context, _ llm.Request, _ func(string)) (llm.Response, error) {
		cancel()
		<-ctx.Done()
		return llm.Response{}, ctx.Err()
	}))
	f.save(t, domain.Message{Role: domain.RoleUser, Content: "hi"})
	if _, err := f.runner.WriteHandoff(ctx, f.thread.ID, "1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v", err)
	}
}
