package orchestrator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/tools"
)

func (f *fixture) setFullAccess(t *testing.T, isOn bool) {
	t.Helper()
	agent, err := f.store.Agent(t.Context(), "coder")
	if err != nil {
		t.Fatal(err)
	}
	agent.FullAccess = isOn
	if err := f.store.UpdateAgent(t.Context(), agent); err != nil {
		t.Fatal(err)
	}
}

// requireQuestion rejects the action that must be waiting for the user.
func (f *fixture) requireQuestion(t *testing.T) {
	t.Helper()
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalRejected}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	requireLastAction(t, f, domain.DecidedByUser, "", domain.ActionNotRun)
}

func TestFullAccessFreesEveryAction(t *testing.T) {
	for name, test := range map[string]struct {
		risk    tools.Risk
		isOn    bool
		decided domain.ActionDecision // Empty when the user is asked.
	}{
		"on, follows the policy":  {tools.RiskFollowsPolicy, true, domain.DecidedByFull},
		"on, asks unless a rule":  {tools.RiskAskUnlessRule, true, domain.DecidedByFull},
		"on, always asks":         {tools.RiskAlwaysAsk, true, domain.DecidedByFull},
		"on, no risk":             {tools.RiskNone, true, domain.DecidedByNobody},
		"off, follows the policy": {tools.RiskFollowsPolicy, false, ""},
		"off, asks unless a rule": {tools.RiskAskUnlessRule, false, ""},
		"off, always asks":        {tools.RiskAlwaysAsk, false, ""},
		"off, no risk":            {tools.RiskNone, false, domain.DecidedByNobody},
	} {
		t.Run(name, func(t *testing.T) {
			f, runs := newRuledFixture(t, test.risk)
			f.setFullAccess(t, test.isOn)
			f.send(t, "go")
			if test.decided == "" {
				f.requireQuestion(t)
				if runs.Load() != 0 {
					t.Fatal("it ran without an approval")
				}
				return
			}
			f.waitUntilIdle(t)
			requireLastAction(t, f, test.decided, "", domain.ActionDone)
		})
	}
}

func TestFullAccessDoesNotCallTheReviewer(t *testing.T) {
	runs := &atomic.Int32{}
	f := newReviewedFixture(t, commandTool{runs: runs, risk: tools.RiskFollowsPolicy, details: "x"}, domain.PolicyAsk, func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		t.Error("the reviewer was asked")
		return llm.Response{}, nil
	})
	f.setFullAccess(t, true)
	f.send(t, "go")
	f.waitUntilIdle(t)
	if runs.Load() != 1 {
		t.Fatalf("runs=%d", runs.Load())
	}
	requireLastAction(t, f, domain.DecidedByFull, "", domain.ActionDone)
}

func TestRulesComeBeforeFullAccess(t *testing.T) {
	for effect, outcome := range map[domain.RuleEffect]domain.ActionOutcome{domain.RuleAllow: domain.ActionDone, domain.RuleDeny: domain.ActionNotRun} {
		f, _ := newRuledFixture(t, tools.RiskAskUnlessRule)
		f.setFullAccess(t, true)
		if err := f.store.CreatePermissionRule(t.Context(), domain.PermissionRule{ID: "1", Pattern: "npm test", Effect: effect, CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
		f.send(t, "go")
		f.waitUntilIdle(t)
		requireLastAction(t, f, domain.DecidedByRule, "npm test", outcome)
	}
}

func TestFullAccessKeepsHooksAndModes(t *testing.T) {
	t.Run("hook", func(t *testing.T) {
		f, runs := newRuledFixture(t, tools.RiskAskUnlessRule)
		f.setFullAccess(t, true)
		addHook(t, f, domain.HookBefore, "danger", "exit 3")
		f.send(t, "go")
		f.waitUntilIdle(t)
		requireLastAction(t, f, domain.DecidedByHook, "exit 3", domain.ActionNotRun)
		if runs.Load() != 0 {
			t.Fatal("the hook did not stop it")
		}
	})
	t.Run("plan mode", func(t *testing.T) {
		f, runs := newRuledFixture(t, tools.RiskFollowsPolicy)
		f.setFullAccess(t, true)
		if err := f.runner.SetPlanMode(t.Context(), f.thread.ID, true); err != nil {
			t.Fatal(err)
		}
		f.send(t, "go")
		f.waitUntilIdle(t)
		requireLastAction(t, f, domain.DecidedByMode, "", domain.ActionNotRun)
		if runs.Load() != 0 {
			t.Fatal("it ran in plan mode")
		}
	})
	t.Run("read only", func(t *testing.T) {
		f, runs := newRuledFixture(t, tools.RiskFollowsPolicy)
		f.setFullAccess(t, true)
		outcome, err := f.runner.Suggest(t.Context(), f.thread.ID, "look", 100_000)
		if err != nil {
			t.Fatal(err)
		}
		if err := <-outcome; err != nil {
			t.Fatal(err)
		}
		requireLastAction(t, f, domain.DecidedByMode, "", domain.ActionNotRun)
		if runs.Load() != 0 {
			t.Fatal("it ran in a turn that only reads")
		}
	})
}

func TestTurningFullAccessOffStopsTheCurrentTurn(t *testing.T) {
	step := 0
	var f *fixture
	f = newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return callTool("danger", `{}`), nil
		case 2:
			f.setFullAccess(t, false)
			return callTool("danger", `{}`), nil
		}
		return llm.Response{Text: "end"}, nil
	}))
	runs := &atomic.Int32{}
	f.runner.Tools = []tools.Tool{ruledTool{dangerousTool{runs}, tools.RiskAskUnlessRule}}
	f.setFullAccess(t, true)
	f.send(t, "go")
	f.requireQuestion(t)
	if runs.Load() != 1 {
		t.Fatalf("runs=%d", runs.Load())
	}
}

func decisionsOf(t *testing.T, f *fixture, tool string) []domain.ActionDecision {
	t.Helper()
	records, err := f.store.Actions(t.Context(), memory.ActionFilter{Limit: 20})
	if err != nil {
		t.Fatal(err)
	}
	var decisions []domain.ActionDecision
	for _, record := range records {
		if record.Tool == tool {
			decisions = append(decisions, record.Decision)
		}
	}
	return decisions
}

func TestSubtaskHasTheFullAccessOfItsAgent(t *testing.T) {
	part, step := 0, 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if isSubtask(request) {
			if part++; part == 1 {
				return askTool("p1", "fs_write", `{"path":"b.txt","content":"new"}`), nil
			}
			return llm.Response{Text: "wrote it"}, nil
		}
		if step++; step == 1 {
			return askTool("c1", "subtasks_run", `{"tasks":[{"title":"Write","prompt":"write b","writes":true}]}`), nil
		}
		return llm.Response{Text: "end"}, nil
	}))
	f.useRepository(t)
	f.setFullAccess(t, true)
	f.send(t, "go")
	f.waitUntilIdle(t)
	if got := decisionsOf(t, f, "fs_write"); len(got) != 1 || got[0] != domain.DecidedByFull {
		t.Fatalf("got %v", got)
	}
}

func TestColleagueDoesNotBorrowTheFullAccess(t *testing.T) {
	step := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return askTool("c1", "agent_ask", `{"agent":"reviewer","question":"what is in a.txt?"}`), nil
		case 2:
			return askTool("p1", "fs_read", `{"path":"a.txt"}`), nil
		}
		return llm.Response{Text: "old"}, nil
	}))
	f.useRepository(t)
	f.setFullAccess(t, true)
	f.send(t, "go")
	f.waitUntilIdle(t)
	if got := decisionsOf(t, f, "fs_read"); len(got) != 1 || got[0] != domain.DecidedByPolicy {
		t.Fatalf("got %v", got)
	}
}

// newCommandFixture has an agent that runs one real command, confined to a project with a password.
func newCommandFixture(t *testing.T, command string) (*fixture, *[]llm.Request) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS confines commands")
	}
	arguments, err := json.Marshal(map[string]string{"command": command})
	if err != nil {
		t.Fatal(err)
	}
	requests := &[]llm.Request{}
	f := newFixture(t, scriptedAnswers(t, requests, callTool("shell_exec", string(arguments)), llm.Response{Text: "end"}))
	project := f.useRepository(t)
	if err := os.WriteFile(filepath.Join(project, ".env"), []byte("KEY=SECRET"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.runner.Tools = []tools.Tool{tools.RunCommand{Sandbox: tools.Sandbox{Home: t.TempDir(), DataDir: t.TempDir(), CacheDir: t.TempDir()}}}
	return f, requests
}

func requireSecretKept(t *testing.T, requests []llm.Request) {
	t.Helper()
	for _, request := range requests {
		for _, message := range request.Messages {
			if strings.Contains(message.Content, "SECRET") {
				t.Fatal("the secret reached the model")
			}
		}
	}
}

func TestCommandThatNamesASecretAsksEvenWhenAllowed(t *testing.T) {
	for name, allow := range map[string]func(*testing.T, *fixture){
		"policy": func(t *testing.T, f *fixture) {
			agent, err := f.store.Agent(t.Context(), "coder")
			if err != nil {
				t.Fatal(err)
			}
			agent.Permissions[domain.ActionRunCommands] = domain.PolicyAllow
			if err := f.store.UpdateAgent(t.Context(), agent); err != nil {
				t.Fatal(err)
			}
		},
		"rule": func(t *testing.T, f *fixture) {
			if err := f.store.CreatePermissionRule(t.Context(), domain.PermissionRule{ID: "1", Pattern: "cat *", Effect: domain.RuleAllow, CreatedAt: time.Now()}); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, requests := newCommandFixture(t, "cat .env")
			allow(t, f)
			f.send(t, "go")
			f.requireQuestion(t)
			requireSecretKept(t, *requests)
		})
	}
}

// The scheduler begins its tasks with Start.
func TestScheduledTurnUsesFullAccess(t *testing.T) {
	start := func(t *testing.T, f *fixture) <-chan error {
		t.Helper()
		f.setFullAccess(t, true)
		outcome, err := f.runner.Start(t.Context(), f.thread.ID, "go")
		if err != nil {
			t.Fatal(err)
		}
		return outcome
	}
	t.Run("common command", func(t *testing.T) {
		f, _ := newCommandFixture(t, "cat a.txt")
		if err := <-start(t, f); err != nil {
			t.Fatal(err)
		}
		requireLastAction(t, f, domain.DecidedByFull, "", domain.ActionDone)
	})
	t.Run("password file", func(t *testing.T) {
		f, _ := newCommandFixture(t, "cat .env")
		if err := <-start(t, f); err != nil {
			t.Fatal(err)
		}
		requireLastAction(t, f, domain.DecidedByFull, "", domain.ActionDone)
	})
}

func TestFullAccessDecidesInsteadOfAskingTheUser(t *testing.T) {
	requests := &[]llm.Request{}
	f := newFixture(t, scriptedAnswers(t, requests, callTool("ask_user", `{"question":"Which?","options":["a","b"]}`), llm.Response{Text: "end"}))
	f.setFullAccess(t, true)
	f.send(t, "go")
	f.waitUntilIdle(t)
	if len(*requests) != 2 || !strings.Contains(lastPrompt((*requests)[1]), "the decision is yours") {
		t.Fatalf("got %d requests", len(*requests))
	}
	if !strings.Contains((*requests)[0].Messages[0].Content, "work until everything") {
		t.Error("the agent does not know that it has full access")
	}
}

func TestPlanStillWaitsForTheUserWithFullAccess(t *testing.T) {
	plan := tools.Call{Risk: tools.RiskAlwaysAsk, IsPlan: true}
	if plan.FreedByFullAccess(domain.Agent{FullAccess: true}) {
		t.Error("the plan was accepted by itself")
	}
}

func TestFullAccessHasNoStepOrTokenLimit(t *testing.T) {
	limited := domain.Agent{Name: "Coder", MaxSteps: 5}
	free := limited
	free.FullAccess = true
	turn := newGuard(100, true)
	for range maxContinuations + 5 {
		turn.recordUsage(domain.Usage{TokensIn: 100})
		if err := turn.beforeModelCall(free, 1_000); err != nil {
			t.Fatal(err)
		}
	}
	if err := turn.beforeModelCall(limited, 5); err == nil {
		t.Error("the step limit of the other agents was lost")
	}
	turn.recordUsage(domain.Usage{TokensIn: 100})
	if err := turn.beforeModelCall(limited, 0); err == nil {
		t.Error("the token limit of the other agents was lost")
	}
}
