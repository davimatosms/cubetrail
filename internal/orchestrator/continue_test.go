package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// countingTool needs no approval and gives a long result.
type countingTool struct{ runs *atomic.Int32 }

func (countingTool) Spec() tools.Spec {
	return tools.Spec{Name: "count", Schema: json.RawMessage(`{"type":"object"}`), Core: true}
}

func (c countingTool) Prepare(context.Context, tools.Scope, json.RawMessage) (tools.Call, error) {
	return tools.Call{Title: "Count", Risk: tools.RiskNone, Run: func(context.Context) (string, error) {
		c.runs.Add(1)
		return strings.Repeat("word ", 1_000), nil
	}}, nil
}

// longTask is a model that spends 1,000 tokens in each answer and goes on from where it was.
type longTask struct {
	answer  func(number int) llm.Response
	answers int
	starts  []int // The steps given to each run of the loop.
}

func (l *longTask) next(ctx context.Context) (llm.Response, error) {
	l.answers++
	response := l.answer(l.answers)
	response.Usage = domain.Usage{TokensIn: 900, TokensOut: 100, CachedTokens: 800}
	if response.Text == "trava" {
		<-ctx.Done()
		return response, ctx.Err()
	}
	return response, nil
}

func (l *longTask) Stream(ctx context.Context, request llm.Request, onText func(string)) (llm.Response, error) {
	if request.Messages[0].Content == summaryInstructions {
		return llm.Response{Text: "resumo"}, nil
	}
	onText("...")
	return l.next(ctx)
}

// longLoop is the same model behind a loop like the one of Claude Code.
type longLoop struct{ *longTask }

func (l longLoop) RunLoop(ctx context.Context, _ llm.Request, maxSteps int, handler llm.LoopHandler) error {
	l.starts = append(l.starts, maxSteps)
	for range maxSteps {
		handler.OnText("...")
		answer, err := l.next(ctx)
		if err != nil {
			return err
		}
		if err := handler.OnAnswer(answer); err != nil {
			return err
		}
		for _, call := range answer.ToolCalls {
			if _, err := handler.UseTool(ctx, call); err != nil {
				return err
			}
		}
		if len(answer.ToolCalls) == 0 {
			return nil
		}
	}
	return llm.ErrStepLimit
}

type fixedProvider struct{ llm.Provider }

func (p fixedProvider) Resolve(context.Context, domain.Agent, models.Complexity) (models.Selection, error) {
	return models.Selection{Provider: p.Provider, ProviderName: "fake", Model: "fake-1"}, nil
}

func countCall(number int) domain.ToolCall {
	return domain.ToolCall{ID: domain.NewID(), Name: "count", Arguments: json.RawMessage(fmt.Sprintf(`{"n":%d}`, number))}
}

func alwaysCount(number int) llm.Response {
	return llm.Response{ToolCalls: []domain.ToolCall{countCall(number)}}
}

// inBothLoops runs the test with our loop and with the one of the provider. Every answer
// uses the whole budget.
func inBothLoops(t *testing.T, maxSteps int, answer func(int) llm.Response, test func(*testing.T, *fixture, *longTask, *atomic.Int32)) {
	for _, name := range []string{"own loop", "provider loop"} {
		t.Run(name, func(t *testing.T) {
			task := &longTask{answer: answer}
			var provider llm.Provider = task
			if name == "provider loop" {
				provider = longLoop{task}
			}
			f := newFixture(t, fixedProvider{provider})
			runs := &atomic.Int32{}
			f.runner.Tools = []tools.Tool{countingTool{runs}}
			if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
				settings.TurnTokenBudget = 1_000
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			agent, err := f.store.Agent(t.Context(), f.thread.AgentID)
			if err != nil {
				t.Fatal(err)
			}
			agent.MaxSteps = maxSteps
			if err := f.store.UpdateAgent(t.Context(), agent); err != nil {
				t.Fatal(err)
			}
			test(t, f, task, runs)
		})
	}
}

func (f *fixture) outcome(t *testing.T) error {
	t.Helper()
	done, err := f.runner.Start(t.Context(), f.thread.ID, "comece")
	if err != nil {
		t.Fatal(err)
	}
	return <-done
}

func TestTaskContinuesByItselfAtTheBudget(t *testing.T) {
	inBothLoops(t, 8, func(number int) llm.Response {
		switch {
		case number == 1: // Both tools must run before the new count.
			return llm.Response{ToolCalls: []domain.ToolCall{countCall(1), countCall(100)}}
		case number <= 6:
			return alwaysCount(number)
		}
		return llm.Response{Text: "fim"}
	}, func(t *testing.T, f *fixture, task *longTask, runs *atomic.Int32) {
		if err := f.outcome(t); err != nil {
			t.Fatal(err)
		}
		messages := f.messages(t)
		results, summarized := 0, false
		for _, message := range messages {
			if message.Role == domain.RoleTool {
				results++
			}
			summarized = summarized || message.Role == domain.RoleEvent && strings.Contains(message.Content, "summarized")
		}
		if runs.Load() != 7 || results != 7 || task.answers != 7 || messages[len(messages)-1].Content != "fim" {
			t.Fatalf("runs=%d results=%d answers=%d", runs.Load(), results, task.answers)
		}
		if !summarized {
			t.Fatal("the user was not told about the summary")
		}
		if task.starts != nil && !slices.Equal(task.starts, []int{8, 7, 6, 5, 4, 3, 2}) {
			t.Fatalf("got the steps %v", task.starts)
		}
	})
}

func TestContinuingHasLimits(t *testing.T) {
	for name, test := range map[string]struct {
		maxSteps, answers int
		answer            func(int) llm.Response
		reason            string
	}{
		"continuations": {100, maxContinuations + 1, alwaysCount, "continuing by itself 10 times"},
		"steps":         {4, 4, alwaysCount, "limit of 4 steps"},
		"repeated":      {8, maxIdenticalCalls, func(int) llm.Response { return alwaysCount(0) }, "repeated the same action"},
	} {
		t.Run(name, func(t *testing.T) {
			inBothLoops(t, test.maxSteps, test.answer, func(t *testing.T, f *fixture, task *longTask, _ *atomic.Int32) {
				if err := f.outcome(t); err == nil || !strings.Contains(err.Error(), test.reason) || task.answers != test.answers {
					t.Fatalf("got %d answers, %v", task.answers, err)
				}
			})
		})
	}
}

func TestSuggestionsDoNotContinueByThemselves(t *testing.T) {
	inBothLoops(t, 8, alwaysCount, func(t *testing.T, f *fixture, task *longTask, _ *atomic.Int32) {
		done, err := f.runner.Suggest(t.Context(), f.thread.ID, "look", 1_000)
		if err != nil {
			t.Fatal(err)
		}
		if err := <-done; err == nil || !strings.Contains(err.Error(), "1000 tokens") || task.answers != 1 {
			t.Fatalf("got %d answers, %v", task.answers, err)
		}
	})
}

func TestStopWorksAfterContinuing(t *testing.T) {
	inBothLoops(t, 8, func(number int) llm.Response {
		if number == 1 {
			return alwaysCount(number)
		}
		return llm.Response{Text: "trava"}
	}, func(t *testing.T, f *fixture, task *longTask, _ *atomic.Int32) {
		f.send(t, "comece")
		f.waitFor(t, events.ToolResult)
		f.waitFor(t, events.MessageDelta) // The answer after the new count.
		f.runner.Stop(f.thread.ID)
		f.waitUntilIdle(t)
		messages := f.messages(t)
		if last := messages[len(messages)-1]; last.Status != domain.StatusStopped || task.answers > 2 {
			t.Fatalf("got %d answers, %+v", task.answers, last)
		}
	})
}

func TestContinuationsAreSharedWithSubtasks(t *testing.T) {
	agent := domain.Agent{MaxSteps: 5}
	turn := newGuard(100, true)
	for range maxContinuations {
		part := turn.fork()
		part.recordUsage(domain.Usage{TokensIn: 100})
		if err := part.beforeModelCall(agent, 0); err != nil {
			t.Fatal(err)
		}
		if err := turn.beforeModelCall(agent, 0); err != nil { // Uses the count that the part started.
			t.Fatal(err)
		}
	}
	turn.fork().recordUsage(domain.Usage{TokensIn: 100})
	if err := turn.beforeModelCall(agent, 0); err == nil {
		t.Fatal("the continuations of a subtask were not counted")
	}
}

func TestLoopRestartsWhenAnotherAgentRenewedTheCount(t *testing.T) {
	f := newFixture(t, fixedProvider{})
	agent, err := f.store.Agent(t.Context(), f.thread.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	other := newGuard(1_000, true)
	recorder := &loopRecorder{
		runner: f.runner, ctx: t.Context(), scope: tools.Scope{Agent: agent, ThreadID: f.thread.ID},
		toolbox: tools.NewToolbox([]tools.Tool{countingTool{&atomic.Int32{}}}), outputLimit: 1_000, limits: other.fork(),
	}
	first, second := countCall(1), countCall(2)
	if err := recorder.OnAnswer(llm.Response{ToolCalls: []domain.ToolCall{first, second}, Usage: domain.Usage{TokensIn: 1_000}}); err != nil {
		t.Fatal(err)
	}
	if err := other.beforeModelCall(agent, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := recorder.UseTool(t.Context(), first); err != nil {
		t.Fatalf("restarted before the last tool: %v", err)
	}
	if _, err := recorder.UseTool(t.Context(), second); !errors.Is(err, errBudgetReached) {
		t.Fatalf("got %v", err)
	}
}
