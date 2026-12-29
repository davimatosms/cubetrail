//go:build !windows

package orchestrator

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

// slowCommand ends after the moment in which shell_exec still notices the end by itself.
const slowCommand = "sleep 1.8; echo quebrou; exit 3"

func newBackgroundFixture(t *testing.T, answer func(ctx context.Context, request llm.Request) (llm.Response, error)) *fixture {
	t.Helper()
	t.Parallel() // Each test waits for real commands.
	f := newFixture(t, scriptedModel(func(ctx context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		return answer(ctx, request)
	}))
	f.setFullAccess(t, true)
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = t.TempDir()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

func requestTool(name string, arguments map[string]any) llm.Response {
	raw, _ := json.Marshal(arguments)
	return llm.Response{ToolCalls: []domain.ToolCall{{ID: domain.NewID(), Name: name, Arguments: raw}}}
}

func startCommand() llm.Response {
	return requestTool("shell_exec", map[string]any{"command": slowCommand, "background": true, "unprotected": true})
}

func isCommandEnd(request llm.Request) bool {
	return strings.HasPrefix(lastPrompt(request), "This command ended: "+slowCommand)
}

func (f *fixture) waitForText(t *testing.T, text string) {
	t.Helper()
	for deadline := time.Now().Add(40 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if strings.Contains(describe(f.messages(t)), text) {
			f.waitUntilIdle(t)
			return
		}
	}
	t.Fatalf("%q did not arrive:\n%s", text, describe(f.messages(t)))
}

func TestAgentGoesOnWhenItsCommandEndsWithoutInterruptingAnAnswer(t *testing.T) {
	var f *fixture
	f = newBackgroundFixture(t, func(_ context.Context, request llm.Request) (llm.Response, error) {
		switch {
		case isCommandEnd(request):
			if !strings.Contains(lastPrompt(request), "ended with code 3") || !strings.Contains(lastPrompt(request), "quebrou") {
				t.Errorf("incomplete result: %q", lastPrompt(request))
			}
			return llm.Response{Text: "Vi a falha"}, nil
		case lastPrompt(request) == "teste":
			return startCommand(), nil
		}
		time.Sleep(time.Second) // The command ends during this answer.
		return llm.Response{Text: "Deixei rodando"}, nil
	})
	f.send(t, "teste")
	f.waitForText(t, "Vi a falha")
	got := describe(f.messages(t))
	if first, end := strings.Index(got, "Deixei rodando"), strings.Index(got, "This command ended"); first < 0 || first > end {
		t.Errorf("the end came in the middle of the answer:\n%s", got)
	}
}

func TestCommandThatTheAgentSawEndDoesNotComeBack(t *testing.T) {
	var answers atomic.Int32
	f := newBackgroundFixture(t, func(_ context.Context, request llm.Request) (llm.Response, error) {
		answers.Add(1)
		if lastPrompt(request) == "teste" {
			return startCommand(), nil
		}
		if id, _, isRunning := strings.Cut(strings.TrimPrefix(lastPrompt(request), "["), " · running"); isRunning {
			return requestTool("shell_output", map[string]any{"id": id, "wait_seconds": 10}), nil
		}
		return llm.Response{Text: "Terminou"}, nil
	})
	f.send(t, "teste")
	f.waitForText(t, "Terminou")
	time.Sleep(300 * time.Millisecond)
	if got := answers.Load(); got != 3 {
		t.Errorf("the model was called %d times:\n%s", got, describe(f.messages(t)))
	}
}

func TestStoppedWorkOnlyKeepsTheResultOfTheCommand(t *testing.T) {
	var resumed atomic.Bool
	waiting := make(chan struct{})
	f := newBackgroundFixture(t, func(ctx context.Context, request llm.Request) (llm.Response, error) {
		if lastPrompt(request) == "teste" {
			return startCommand(), nil
		}
		resumed.Store(isCommandEnd(request))
		close(waiting)
		<-ctx.Done()
		return llm.Response{}, ctx.Err()
	})
	f.send(t, "teste")
	<-waiting
	f.runner.Stop(f.thread.ID)
	f.waitForText(t, "This command ended")
	time.Sleep(300 * time.Millisecond)
	if resumed.Load() || f.runner.IsBusy(f.thread.ID) {
		t.Error("the agent went on after the user stopped it")
	}
}

func TestSameCommandDoesNotKeepTheAgentGoingForever(t *testing.T) {
	var starts atomic.Int32
	f := newBackgroundFixture(t, func(_ context.Context, request llm.Request) (llm.Response, error) {
		if lastPrompt(request) == "teste" || isCommandEnd(request) {
			starts.Add(1)
			return startCommand(), nil
		}
		return llm.Response{Text: "De novo"}, nil
	})
	f.send(t, "teste")
	f.waitForText(t, "say whether to continue")
	time.Sleep(300 * time.Millisecond)
	if got := starts.Load(); got != maxCommandReturns+1 {
		t.Errorf("the command ran %d times", got)
	}
}

func TestCommandDoesNotGoAroundTheTokenLimit(t *testing.T) {
	var answers atomic.Int32
	f := newBackgroundFixture(t, func(_ context.Context, request llm.Request) (llm.Response, error) {
		answers.Add(1)
		if lastPrompt(request) == "teste" {
			return startCommand(), nil
		}
		return llm.Response{Text: "Deixei rodando", Usage: domain.Usage{TokensIn: 300_000}}, nil
	})
	outcome, err := f.runner.start(t.Context(), f.thread.ID, "teste", nil, turnLimits{tokenBudget: 200_000})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-outcome; err != nil {
		t.Fatal(err)
	}
	f.waitForText(t, "This command ended")
	time.Sleep(300 * time.Millisecond)
	if got := answers.Load(); got != 2 {
		t.Errorf("the model was called %d times", got)
	}
}

func TestWorkThatSomeoneAwaitsIsNotCalledBack(t *testing.T) {
	var notices, calls atomic.Int32
	f := newBackgroundFixture(t, func(_ context.Context, request llm.Request) (llm.Response, error) {
		switch last := lastPrompt(request); {
		case speaker(request) == "Coder" && last == "delegue":
			return llm.Response{Text: "@devops rode os testes"}, nil
		case isCommandEnd(request):
			calls.Add(1)
		case strings.Contains(last, "You will not be called"):
			notices.Add(1)
		case last == "agendado" || speaker(request) == "DevOps":
			return startCommand(), nil
		}
		return llm.Response{Text: "ok"}, nil
	})
	devops, err := f.store.Agent(t.Context(), "devops")
	if err != nil {
		t.Fatal(err)
	}
	devops.FullAccess = true
	if err := f.store.UpdateAgent(t.Context(), devops); err != nil {
		t.Fatal(err)
	}
	if err := f.runToEnd(t, "agendado"); err != nil { // As the scheduler does.
		t.Fatal(err)
	}
	f.send(t, "delegue")
	for deadline := time.Now().Add(20 * time.Second); notices.Load() < 2 && time.Now().Before(deadline); {
		time.Sleep(20 * time.Millisecond)
	}
	time.Sleep(3 * time.Second) // Both commands end.
	if notices.Load() != 2 || calls.Load() != 0 {
		t.Errorf("told to wait %d times, called back %d times", notices.Load(), calls.Load())
	}
}
