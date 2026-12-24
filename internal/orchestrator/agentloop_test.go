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

// scriptedLoop runs each answer and its tools, like Claude Code.
type scriptedLoop struct {
	answers []llm.Response
	repeat  bool
}

func (s scriptedLoop) Resolve(context.Context, domain.Agent, models.Complexity) (models.Selection, error) {
	return models.Selection{Provider: s, ProviderName: "fake", Model: "fake-1"}, nil
}

func (s scriptedLoop) Stream(context.Context, llm.Request, func(string)) (llm.Response, error) {
	panic("a loop must not be called as a plain model")
}

func (s scriptedLoop) RunLoop(ctx context.Context, _ llm.Request, maxSteps int, handler llm.LoopHandler) error {
	for step := 0; s.repeat || step < len(s.answers); step++ {
		if step == maxSteps {
			return llm.ErrStepLimit
		}
		answer := s.answers[step%len(s.answers)]
		handler.OnText(answer.Text)
		if answer.Text == "trava" {
			<-ctx.Done()
			return ctx.Err()
		}
		if err := handler.OnAnswer(answer); err != nil {
			return err
		}
		for _, call := range answer.ToolCalls {
			if _, err := handler.UseTool(ctx, call); err != nil {
				return err
			}
		}
	}
	return nil
}

func summarize(messages []domain.Message) string {
	var parts []string
	for _, message := range messages {
		parts = append(parts, string(message.Role)+"/"+string(message.Status))
	}
	return strings.Join(parts, " ")
}

func TestAgentLoopAsksForApprovalAndRecordsEverything(t *testing.T) {
	f, runs := newDangerousFixture(t)
	ask := callTool("danger", `{}`)
	ask.Text, ask.Usage = "vou fazer", domain.Usage{TokensIn: 5}
	f.runner.Models = scriptedLoop{answers: []llm.Response{ask, {Text: "fim"}}}
	f.send(t, "faça")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	if runs.Load() != 0 {
		t.Fatal("the tool ran before the approval")
	}
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalApproved}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	messages := f.messages(t)
	if got := summarize(messages); got != "user/complete agent/complete tool/complete agent/complete" || runs.Load() != 1 {
		t.Fatalf("got %s, runs=%d", got, runs.Load())
	}
	if messages[1].Usage.TokensIn != 5 || messages[2].Content != "feito" || messages[3].Content != "fim" {
		t.Fatalf("got %+v", messages)
	}
}

func TestAgentLoopLimitsAndStop(t *testing.T) {
	t.Run("steps", func(t *testing.T) {
		f, _ := newDangerousFixture(t)
		f.runner.Models = scriptedLoop{answers: []llm.Response{{Text: "a"}}, repeat: true}
		f.send(t, "x")
		if reason := f.waitFor(t, events.AgentError)["reason"].(string); !strings.Contains(reason, "steps") {
			t.Fatalf("got %s", reason)
		}
	})
	t.Run("repeated calls", func(t *testing.T) {
		f, _ := newDangerousFixture(t)
		f.runner.Models = scriptedLoop{answers: []llm.Response{callTool("nada", `{}`)}, repeat: true}
		f.send(t, "x")
		if reason := f.waitFor(t, events.AgentError)["reason"].(string); !strings.Contains(reason, "repeated") {
			t.Fatalf("got %s", reason)
		}
	})
	t.Run("stop", func(t *testing.T) {
		f, _ := newDangerousFixture(t)
		f.runner.Models = scriptedLoop{answers: []llm.Response{{Text: "trava"}}}
		f.send(t, "x")
		f.waitFor(t, events.MessageDelta)
		f.runner.Stop(f.thread.ID)
		messages := f.messages(t)
		if got := summarize(messages); got != "user/complete agent/stopped" || messages[1].Content != "trava" {
			t.Fatalf("got %s %+v", got, messages)
		}
	})
}
