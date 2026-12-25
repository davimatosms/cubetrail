package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// commandTool follows the permission to run commands, unless risk says something else.
type commandTool struct {
	runs    *atomic.Int32
	risk    tools.Risk
	details string
}

func (commandTool) Spec() tools.Spec {
	return tools.Spec{Name: "command", Schema: json.RawMessage(`{"type":"object"}`), Core: true}
}

func (c commandTool) Prepare(context.Context, tools.Scope, json.RawMessage) (tools.Call, error) {
	return tools.Call{Title: "Run a command", Action: domain.ActionRunCommands, Risk: c.risk, Details: map[string]string{"command": c.details},
		Run: func(context.Context) (string, error) { c.runs.Add(1); return "ok", nil }}, nil
}

// reviewedModels gives the agent one model and the reviewer another.
type reviewedModels struct {
	agent    scriptedModel
	reviewer scriptedModel
}

func (m reviewedModels) Resolve(ctx context.Context, agent domain.Agent, complexity models.Complexity) (models.Selection, error) {
	if agent.Model == "reviewer" {
		return m.reviewer.Resolve(ctx, agent, complexity)
	}
	return m.agent.Resolve(ctx, agent, complexity)
}

func newReviewedFixture(t *testing.T, tool commandTool, policy domain.Policy, reviewer scriptedModel) *fixture {
	t.Helper()
	var requests []llm.Request
	f := newFixture(t, reviewedModels{scriptedAnswers(t, &requests, callTool("command", `{}`), llm.Response{Text: "end"}), reviewer})
	f.runner.Tools = []tools.Tool{tool}
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ReviewerModel = domain.ModelChoice{Provider: "fake", Model: "reviewer"}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	agent, err := f.store.Agent(t.Context(), "coder")
	if err != nil {
		t.Fatal(err)
	}
	agent.Permissions[domain.ActionRunCommands] = policy
	if err := f.store.UpdateAgent(t.Context(), agent); err != nil {
		t.Fatal(err)
	}
	return f
}

func answering(text string, err error) scriptedModel {
	return func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		return llm.Response{Text: text, Usage: domain.Usage{TokensIn: 5, TokensOut: 1}}, err
	}
}

func TestReviewerLetsSafeActionsRun(t *testing.T) {
	runs := &atomic.Int32{}
	var seen string
	f := newReviewedFixture(t, commandTool{runs: runs, risk: tools.RiskFollowsPolicy, details: "npm test"}, domain.PolicyAsk, func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		seen = request.Messages[len(request.Messages)-1].Content
		return llm.Response{Text: "```json\n{\"safe\": true, \"reason\": \"tests\"}\n```"}, nil
	})
	f.send(t, "run the tests")
	f.waitUntilIdle(t)
	if runs.Load() != 1 || !strings.Contains(seen, "run the tests") || !strings.Contains(seen, "npm test") {
		t.Fatalf("runs=%d seen=%s", runs.Load(), seen)
	}
	requireLastAction(t, f, domain.DecidedByReview, "", domain.ActionDone)
}

func TestReviewerLeavesDoubtsToTheUser(t *testing.T) {
	for name, test := range map[string]struct {
		reviewer scriptedModel
		details  string
		concern  string
	}{
		"doubt":     {answering(`{"safe": false, "reason": "It deletes the folder."}`, nil), "x", "It deletes the folder."},
		"failure":   {answering("", errors.New("offline")), "x", "could not check"},
		"no answer": {answering(`{"reason": "fine"}`, nil), "x", "could not check"},
		"chatter":   {answering(`Sure! {"safe": true}`, nil), "x", "could not check"},
		"too large": {answering(`{"safe": true}`, nil), strings.Repeat("x", maxReviewedBytes), "too large"},
	} {
		t.Run(name, func(t *testing.T) {
			runs := &atomic.Int32{}
			// The permission allows the command, and the reviewer still stops it.
			f := newReviewedFixture(t, commandTool{runs: runs, risk: tools.RiskFollowsPolicy, details: test.details}, domain.PolicyAllow, test.reviewer)
			f.send(t, "go")
			approval := f.waitFor(t, events.ApprovalRequired)
			if concern, _ := approval["concern"].(string); !strings.Contains(concern, test.concern) || runs.Load() != 0 {
				t.Fatalf("concern=%q runs=%d", concern, runs.Load())
			}
			if _, err := f.runner.Decide(t.Context(), approval["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalRejected}); err != nil {
				t.Fatal(err)
			}
			f.waitUntilIdle(t)
			requireLastAction(t, f, domain.DecidedByUser, "", domain.ActionNotRun)
		})
	}
}

func TestReviewerNeverDecidesWhatAlwaysAsks(t *testing.T) {
	for _, risk := range []tools.Risk{tools.RiskAlwaysAsk, tools.RiskAskUnlessRule} {
		runs := &atomic.Int32{}
		f := newReviewedFixture(t, commandTool{runs: runs, risk: risk, details: "x"}, domain.PolicyAllow, func(context.Context, llm.Request, func(string)) (llm.Response, error) {
			t.Error("the reviewer was asked")
			return llm.Response{Text: `{"safe": true}`}, nil
		})
		f.send(t, "go")
		f.waitFor(t, events.ApprovalRequired)
		f.runner.Stop(f.thread.ID)
		f.waitUntilIdle(t)
		if records, err := f.store.Actions(t.Context(), memory.ActionFilter{Limit: 1}); err != nil || len(records) != 1 || runs.Load() != 0 {
			t.Fatalf("records=%v runs=%d err=%v", records, runs.Load(), err)
		}
	}
}
