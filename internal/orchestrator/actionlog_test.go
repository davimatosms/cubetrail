package orchestrator

import (
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/tools"
)

func requireLastAction(t *testing.T, f *fixture, decision domain.ActionDecision, rule string, outcome domain.ActionOutcome) {
	t.Helper()
	records, err := f.store.Actions(t.Context(), memory.ActionFilter{Limit: 1})
	if err != nil || len(records) != 1 {
		t.Fatalf("records=%+v err=%v", records, err)
	}
	if got := records[0]; got.Decision != decision || got.Rule != rule || got.Outcome != outcome || got.ThreadID != f.thread.ID {
		t.Fatalf("got %+v", got)
	}
}

func TestLogSaysWhoDecided(t *testing.T) {
	for status, outcome := range map[domain.ApprovalStatus]domain.ActionOutcome{domain.ApprovalApproved: domain.ActionDone, domain.ApprovalRejected: domain.ActionNotRun} {
		f, _ := newRuledFixture(t, tools.RiskAskUnlessRule)
		f.send(t, "go")
		id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
		if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: status}); err != nil {
			t.Fatal(err)
		}
		f.waitUntilIdle(t)
		requireLastAction(t, f, domain.DecidedByUser, "", outcome)
	}
	for effect, outcome := range map[domain.RuleEffect]domain.ActionOutcome{domain.RuleAllow: domain.ActionDone, domain.RuleDeny: domain.ActionNotRun} {
		f, _ := newRuledFixture(t, tools.RiskAskUnlessRule)
		if err := f.store.CreatePermissionRule(t.Context(), domain.PermissionRule{ID: "1", Pattern: "npm test", Effect: effect, CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
		f.send(t, "go")
		f.waitUntilIdle(t)
		requireLastAction(t, f, domain.DecidedByRule, "npm test", outcome)
	}
	f, _ := newRuledFixture(t, tools.RiskNone)
	f.send(t, "go")
	f.waitUntilIdle(t)
	requireLastAction(t, f, domain.DecidedByNobody, "", domain.ActionDone)

	stopped, _ := newRuledFixture(t, tools.RiskAlwaysAsk)
	stopped.send(t, "go")
	stopped.waitFor(t, events.ApprovalRequired)
	stopped.runner.Stop(stopped.thread.ID)
	stopped.waitUntilIdle(t)
	requireLastAction(t, stopped, domain.DecidedByTime, "", domain.ActionNotRun)
}
