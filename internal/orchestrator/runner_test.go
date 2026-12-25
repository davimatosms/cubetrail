package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// scriptedModel plays the role of both the resolver and the provider.
type scriptedModel func(ctx context.Context, request llm.Request, onText func(string)) (llm.Response, error)

func (m scriptedModel) Resolve(context.Context, domain.Agent, models.Complexity) (models.Selection, error) {
	return models.Selection{Provider: m, ProviderName: "fake", Model: "fake-1"}, nil
}

func (m scriptedModel) Stream(ctx context.Context, request llm.Request, onText func(string)) (llm.Response, error) {
	return m(ctx, request, onText)
}

type noApps struct{}

func (noApps) ToolsFor(context.Context, string) ([]tools.Tool, error) { return nil, nil }

type fixture struct {
	runner *Runner
	store  *memory.Store
	thread domain.Thread
	events *events.Subscription
}

func newFixture(t *testing.T, resolver ModelResolver) *fixture {
	t.Helper()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	thread, err := domain.NewThread("coder", "Teste", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	identities, err := memory.OpenIdentityStore(filepath.Join(t.TempDir(), "agents"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { identities.Close() })
	hub := events.NewHub()
	library, err := skills.Open(store, filepath.Join(t.TempDir(), "skills"))
	if err != nil {
		t.Fatal(err)
	}
	runner := NewRunner(Options{
		Store: store, Identities: identities, Hub: hub, Models: resolver, Logger: slog.New(slog.DiscardHandler),
		Tools: tools.Builtin(identities, tools.Sandbox{}, tools.NewBackgroundCommands(func(string) {}), nil), Apps: noApps{}, Skills: library, Hooks: &hooks.Runner{Store: store, Shell: tools.Sandbox{}},
	})
	t.Cleanup(func() {
		runner.Close()
		store.Close()
	})
	return &fixture{runner: runner, store: store, thread: thread, events: hub.Subscribe()}
}

func (f *fixture) send(t *testing.T, text string) {
	t.Helper()
	if err := f.runner.Send(t.Context(), f.thread.ID, text); err != nil {
		t.Fatal(err)
	}
}

// waitFor returns the payload of the next event of a type, skipping the others.
func (f *fixture) waitFor(t *testing.T, eventType events.Type) map[string]any {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case data := <-f.events.Events:
			var event struct {
				Type    events.Type
				Payload map[string]any
			}
			if err := json.Unmarshal(data, &event); err != nil {
				t.Fatal(err)
			}
			if event.Type == eventType {
				return event.Payload
			}
		case <-timeout:
			t.Fatalf("event %s did not arrive", eventType)
		}
	}
}

func (f *fixture) waitUntilIdle(t *testing.T) {
	t.Helper()
	f.runner.mu.Lock()
	turn := f.runner.active[f.thread.ID]
	f.runner.mu.Unlock()
	if turn == nil {
		return
	}
	select {
	case <-turn.done:
	case <-time.After(5 * time.Second):
		t.Fatal("turn did not end")
	}
}

func (f *fixture) messages(t *testing.T) []domain.Message {
	t.Helper()
	messages, err := f.store.MessagesAfter(t.Context(), f.thread.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	return messages
}

func TestAnswerIsStreamedAndSaved(t *testing.T) {
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, onText func(string)) (llm.Response, error) {
		if last := request.Messages[len(request.Messages)-1]; last.Role != llm.RoleUser || last.Content != "oi" {
			t.Errorf("unexpected prompt end: %+v", last)
		}
		onText("Olá")
		return llm.Response{Text: "Olá", Usage: domain.Usage{TokensIn: 9, TokensOut: 2, CachedTokens: 4}}, nil
	}))
	f.send(t, "  oi ")
	if status := f.waitFor(t, events.ThreadStatus); status["busy"] != true {
		t.Fatalf("the start was not announced: %v", status)
	}
	start := f.waitFor(t, events.MessageStart)
	delta := f.waitFor(t, events.MessageDelta)
	end := f.waitFor(t, events.MessageEnd)
	if start["message_id"] != delta["message_id"] || delta["chunk"] != "Olá" || end["cached_tokens"] != 4.0 || end["status"] != "complete" {
		t.Fatalf("start=%v delta=%v end=%v", start, delta, end)
	}
	if status := f.waitFor(t, events.ThreadStatus); status["busy"] != false || f.runner.IsBusy(f.thread.ID) {
		t.Fatalf("the end was not announced: %v", status)
	}
	messages := f.messages(t)
	if len(messages) != 2 || messages[1].Content != "Olá" || messages[1].Model != "fake-1" || messages[1].Usage.TokensIn != 9 {
		t.Fatalf("got %+v", messages)
	}
}

func TestStopKeepsPartialTextAndFreesTheThread(t *testing.T) {
	f := newFixture(t, scriptedModel(func(ctx context.Context, _ llm.Request, onText func(string)) (llm.Response, error) {
		onText("Pela met")
		<-ctx.Done()
		return llm.Response{Text: "Pela met"}, ctx.Err()
	}))
	f.send(t, "conte uma história")
	f.waitFor(t, events.MessageDelta)
	if _, err := f.runner.Start(t.Context(), f.thread.ID, "outra"); !errors.Is(err, ErrThreadBusy) {
		t.Fatalf("second message during a turn: %v", err)
	}

	f.runner.Stop(f.thread.ID)
	messages := f.messages(t)
	if len(messages) != 2 || messages[1].Status != domain.StatusStopped || messages[1].Content != "Pela met" {
		t.Fatalf("got %+v", messages)
	}
	f.send(t, "de novo")
	f.runner.Stop(f.thread.ID)
	f.runner.Stop(f.thread.ID) // Idle threads are fine.
}

func TestFailureIsExplainedInTheConversation(t *testing.T) {
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		return llm.Response{}, errors.New("modelo sumiu")
	}))
	f.send(t, "oi")
	if reason := f.waitFor(t, events.AgentError)["reason"]; reason != "modelo sumiu" {
		t.Fatalf("got %v", reason)
	}
	f.waitUntilIdle(t)
	messages := f.messages(t)
	if last := messages[len(messages)-1]; last.Role != domain.RoleEvent || !strings.Contains(last.Content, "modelo sumiu") {
		t.Fatalf("got %+v", last)
	}
}

func TestCloseInterruptsAndRefusesNewTurns(t *testing.T) {
	f := newFixture(t, scriptedModel(func(ctx context.Context, _ llm.Request, onText func(string)) (llm.Response, error) {
		onText("x")
		<-ctx.Done()
		return llm.Response{Text: "x"}, ctx.Err()
	}))
	f.send(t, "oi")
	f.waitFor(t, events.MessageDelta)
	f.runner.Close()
	if messages := f.messages(t); messages[len(messages)-1].Status != domain.StatusStopped {
		t.Fatalf("got %+v", messages)
	}
	if err := f.runner.Send(t.Context(), f.thread.ID, "oi"); err == nil {
		t.Fatal("closed runner accepted a message")
	}
}
