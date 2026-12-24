package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// dangerousTool counts how many times it really ran.
type dangerousTool struct{ runs *atomic.Int32 }

func (dangerousTool) Spec() tools.Spec {
	return tools.Spec{Name: "danger", Schema: json.RawMessage(`{"type":"object"}`), Core: true}
}

func (d dangerousTool) Prepare(context.Context, tools.Scope, json.RawMessage) (tools.Call, error) {
	return tools.Call{Title: "Fazer algo perigoso", Run: func(context.Context) (string, error) {
		d.runs.Add(1)
		return "feito", nil
	}}, nil
}

func newDangerousFixture(t *testing.T) (*fixture, *atomic.Int32) {
	runs := &atomic.Int32{}
	var requests []llm.Request
	f := newFixture(t, scriptedAnswers(t, &requests, callTool("danger", `{}`), llm.Response{Text: "fim"}))
	f.runner.Tools = []tools.Tool{dangerousTool{runs}}
	return f, runs
}

func TestSimultaneousDecisionsCountOnce(t *testing.T) {
	f, runs := newDangerousFixture(t)
	f.send(t, "faça")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	if runs.Load() != 0 {
		t.Fatal("the tool ran before the approval")
	}
	var accepted atomic.Int32
	var group sync.WaitGroup
	for index := range 10 {
		decision := domain.ApprovalApproved
		if index%2 == 1 {
			decision = domain.ApprovalRejected
		}
		group.Go(func() {
			_, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: decision})
			if err == nil {
				accepted.Add(1)
			} else if !errors.Is(err, domain.ErrConflict) {
				t.Error(err)
			}
		})
	}
	group.Wait()
	f.waitUntilIdle(t)
	approvals, err := f.store.ThreadApprovals(t.Context(), f.thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	wantRuns := int32(0)
	if approvals[0].Status == domain.ApprovalApproved {
		wantRuns = 1
	}
	if accepted.Load() != 1 || runs.Load() != wantRuns {
		t.Fatalf("accepted=%d status=%s runs=%d", accepted.Load(), approvals[0].Status, runs.Load())
	}
}

func TestRejectionIsToldToTheModel(t *testing.T) {
	f, runs := newDangerousFixture(t)
	f.send(t, "faça")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: "talvez"}); err == nil {
		t.Fatal("unknown decision accepted")
	}
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalRejected}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	messages := f.messages(t)
	if result := messages[2]; runs.Load() != 0 || result.Status != domain.StatusFailed || messages[3].Content != "fim" {
		t.Fatalf("runs=%d result=%+v", runs.Load(), result)
	}
}

func TestApprovalsExpire(t *testing.T) {
	expired := func(t *testing.T, f *fixture, runs *atomic.Int32) {
		t.Helper()
		approvals, err := f.store.ThreadApprovals(t.Context(), f.thread.ID)
		if err != nil || len(approvals) != 1 || approvals[0].Status != domain.ApprovalExpired || runs.Load() != 0 {
			t.Fatalf("approvals=%+v runs=%d err=%v", approvals, runs.Load(), err)
		}
		if _, err := f.runner.Decide(t.Context(), approvals[0].ID, domain.ApprovalAnswer{Decision: domain.ApprovalApproved}); !errors.Is(err, domain.ErrConflict) {
			t.Fatalf("late approval: %v", err)
		}
	}
	t.Run("when the user stops the turn", func(t *testing.T) {
		f, runs := newDangerousFixture(t)
		f.send(t, "faça")
		f.waitFor(t, events.ApprovalRequired)
		f.runner.Stop(f.thread.ID)
		expired(t, f, runs)
	})
	t.Run("when nobody answers", func(t *testing.T) {
		f, runs := newDangerousFixture(t)
		f.runner.approvals.timeout = 20 * time.Millisecond
		f.send(t, "faça")
		f.waitFor(t, events.ApprovalResolved)
		f.waitUntilIdle(t)
		expired(t, f, runs)
	})
	t.Run("when the app restarts", func(t *testing.T) {
		f, runs := newDangerousFixture(t)
		approval := domain.Approval{ID: "a", ThreadID: f.thread.ID, Details: json.RawMessage(`{}`), Status: domain.ApprovalPending, CreatedAt: time.Now()}
		if err := f.store.CreateApproval(t.Context(), approval); err != nil {
			t.Fatal(err)
		}
		if err := f.store.ExpirePendingApprovals(t.Context()); err != nil {
			t.Fatal(err)
		}
		expired(t, f, runs)
	})
}

// ruledTool is a dangerousTool that the rules of the user can see.
type ruledTool struct {
	dangerousTool
	risk tools.Risk
}

func (r ruledTool) Prepare(ctx context.Context, scope tools.Scope, raw json.RawMessage) (tools.Call, error) {
	call, err := r.dangerousTool.Prepare(ctx, scope, raw)
	call.Risk, call.Subject = r.risk, domain.RuleSubject{Text: "npm test"}
	return call, err
}

func newRuledFixture(t *testing.T, risk tools.Risk) (*fixture, *atomic.Int32) {
	runs := &atomic.Int32{}
	var requests []llm.Request
	f := newFixture(t, scriptedAnswers(t, &requests, callTool("danger", `{}`), llm.Response{Text: "a"}, callTool("danger", `{}`), llm.Response{Text: "b"}))
	f.runner.Tools = []tools.Tool{ruledTool{dangerousTool{runs}, risk}}
	return f, runs
}

func TestAlwaysAllowAsksOnlyOnce(t *testing.T) {
	f, runs := newRuledFixture(t, tools.RiskAskUnlessRule)
	f.send(t, "faça")
	required := f.waitFor(t, events.ApprovalRequired)
	if required["can_always_allow"] != true {
		t.Fatalf("got %v", required)
	}
	if _, err := f.runner.Decide(t.Context(), required["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalApproved, Always: true}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	f.send(t, "de novo")
	f.waitUntilIdle(t)
	approvals, err := f.store.ThreadApprovals(t.Context(), f.thread.ID)
	if err != nil || len(approvals) != 1 || runs.Load() != 2 {
		t.Fatalf("approvals=%d runs=%d, %v", len(approvals), runs.Load(), err)
	}
}

func TestRulesNeverSkipWhatAlwaysAsks(t *testing.T) {
	f, runs := newRuledFixture(t, tools.RiskAlwaysAsk)
	allow := domain.PermissionRule{ID: "1", Pattern: "npm *", Effect: domain.RuleAllow, CreatedAt: time.Now()}
	if err := f.store.CreatePermissionRule(t.Context(), allow); err != nil {
		t.Fatal(err)
	}
	f.send(t, "faça")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	var refused *domain.ValidationError
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalApproved, Always: true}); !errors.As(err, &refused) {
		t.Fatalf("got %v", err)
	}
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalApproved}); err != nil { // Still pending.
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	deny := domain.PermissionRule{ID: "2", Pattern: "npm test", Effect: domain.RuleDeny, CreatedAt: time.Now()}
	if err := f.store.CreatePermissionRule(t.Context(), deny); err != nil {
		t.Fatal(err)
	}
	f.send(t, "de novo")
	f.waitUntilIdle(t)
	if runs.Load() != 1 {
		t.Fatalf("a denied call ran: %d", runs.Load())
	}
}
