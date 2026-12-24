package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/models"
)

// gatedModel answers one call each time the test releases it, and shows what it was asked.
type gatedModel struct {
	asked   chan llm.Request
	release chan llm.Response
}

func newGatedFixture(t *testing.T) (*fixture, gatedModel) {
	model := gatedModel{asked: make(chan llm.Request, 10), release: make(chan llm.Response)}
	return newFixture(t, scriptedModel(func(ctx context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		model.asked <- request
		select {
		case response := <-model.release:
			return response, nil
		case <-ctx.Done():
			return llm.Response{}, ctx.Err()
		}
	})), model
}

func (f *fixture) queue(t *testing.T) []domain.QueuedMessage {
	t.Helper()
	queued, err := f.store.QueuedMessages(t.Context(), f.thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	return queued
}

func contents(messages []domain.Message) string {
	var parts []string
	for _, message := range messages {
		parts = append(parts, message.Content)
	}
	return strings.Join(parts, "|")
}

func TestQueuedMessagesRunInOrderAfterTheTurn(t *testing.T) {
	f, model := newGatedFixture(t)
	f.send(t, "um")
	<-model.asked
	f.send(t, "dois")
	f.send(t, "três")
	f.send(t, "engano")
	queued := f.queue(t)
	if err := f.runner.EditQueued(t.Context(), f.thread.ID, queued[1].ID, " quatro "); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.DropQueued(t.Context(), f.thread.ID, queued[2].ID); err != nil {
		t.Fatal(err)
	}
	model.release <- llm.Response{Text: "r1"}
	<-model.asked
	model.release <- llm.Response{Text: "r2"}
	<-model.asked
	if len(f.queue(t)) != 0 {
		t.Fatalf("got %+v", f.queue(t))
	}
	model.release <- llm.Response{Text: "r3"}
	f.waitUntilIdle(t)
	if got := contents(f.messages(t)); got != "um|r1|dois|r2|quatro|r3" {
		t.Fatalf("got %s", got)
	}
}

func TestQueueWaitsForTheUserAfterAStop(t *testing.T) {
	f, model := newGatedFixture(t)
	f.send(t, "um")
	<-model.asked
	f.send(t, "dois")
	f.runner.Stop(f.thread.ID)
	queued := f.queue(t)
	if len(queued) != 1 || f.runner.IsBusy(f.thread.ID) {
		t.Fatalf("queue=%+v busy=%v", queued, f.runner.IsBusy(f.thread.ID))
	}
	if err := f.runner.SendQueuedNow(t.Context(), f.thread.ID, queued[0].ID); err != nil {
		t.Fatal(err)
	}
	<-model.asked
	model.release <- llm.Response{Text: "r2"}
	f.waitUntilIdle(t)
	if got := contents(f.messages(t)); !strings.HasSuffix(got, "dois|r2") {
		t.Fatalf("got %s", got)
	}
}

func TestSteeredMessageJoinsTheTurn(t *testing.T) {
	f, model := newGatedFixture(t)
	f.send(t, "um")
	<-model.asked
	f.send(t, "depois")
	f.send(t, "agora")
	if err := f.runner.SendQueuedNow(t.Context(), f.thread.ID, f.queue(t)[1].ID); err != nil {
		t.Fatal(err)
	}
	if first := f.queue(t)[0]; first.Content != "agora" || !first.Steer {
		t.Fatalf("got %+v", first)
	}
	model.release <- llm.Response{Text: "r1"}
	request := <-model.asked
	if last := request.Messages[len(request.Messages)-1]; last.Role != llm.RoleUser || last.Content != "agora" {
		t.Fatalf("got %+v", last)
	}
	if queued := f.queue(t); len(queued) != 1 || queued[0].Content != "depois" {
		t.Fatalf("got %+v", queued)
	}
	f.runner.Stop(f.thread.ID)
}

// steerableLoop is a Claude Code that shows each prompt it receives.
type steerableLoop struct {
	scriptedLoop
	prompts chan llm.Request
}

func (s steerableLoop) RunLoop(ctx context.Context, request llm.Request, maxSteps int, handler llm.LoopHandler) error {
	s.prompts <- request
	if len(s.prompts) > 1 {
		return handler.OnAnswer(llm.Response{Text: "novo rumo"})
	}
	return s.scriptedLoop.RunLoop(ctx, request, maxSteps, handler)
}

type selectLoop struct{ provider llm.AgentLoop }

func (s selectLoop) Resolve(context.Context, domain.Agent, models.Complexity) (models.Selection, error) {
	return models.Selection{Provider: s.provider, ProviderName: "fake", Model: "fake-1"}, nil
}

func TestSteeringRestartsAnAgentLoopAfterTheTool(t *testing.T) {
	f, runs := newDangerousFixture(t)
	loop := steerableLoop{scriptedLoop{answers: []llm.Response{callTool("danger", `{}`), {Text: "nunca"}}}, make(chan llm.Request, 5)}
	f.runner.Models = selectLoop{loop}
	f.send(t, "faça")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	f.send(t, "mude")
	if err := f.runner.SendQueuedNow(t.Context(), f.thread.ID, f.queue(t)[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalApproved}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	if got := contents(f.messages(t)); runs.Load() != 1 || !strings.HasSuffix(got, "feito|mude|novo rumo") {
		t.Fatalf("runs=%d got %s", runs.Load(), got)
	}
}
