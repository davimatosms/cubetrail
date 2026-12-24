package orchestrator

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestPlanModeRefusesChangesUntilThePlanIsApproved(t *testing.T) {
	calls := []domain.ToolCall{
		{ID: "c1", Name: "shell_exec", Arguments: json.RawMessage(`{"command":"touch x"}`)},
		{ID: "c2", Name: "plan_submit", Arguments: json.RawMessage(`{"plan":"first"}`)},
		{ID: "c3", Name: "plan_submit", Arguments: json.RawMessage(`{"plan":"second"}`)},
	}
	step := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		if step++; step > len(calls) {
			return llm.Response{Text: "done"}, nil
		}
		return llm.Response{ToolCalls: calls[step-1 : step]}, nil
	}))
	project := t.TempDir()
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.SetPlanMode(t.Context(), f.thread.ID, true); err != nil {
		t.Fatal(err)
	}
	f.send(t, "plan it")

	first := f.waitFor(t, events.ApprovalRequired)
	if first["tool_name"] != "plan_submit" {
		t.Fatalf("plan mode asked for %v", first["tool_name"])
	}
	if _, err := f.runner.Decide(t.Context(), first["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalRejected, Comment: " add tests "}); err != nil {
		t.Fatal(err)
	}
	second := f.waitFor(t, events.ApprovalRequired)
	if thread, err := f.store.Thread(t.Context(), f.thread.ID); err != nil || !thread.PlanMode {
		t.Fatalf("a rejected plan ended the plan mode: %v", err)
	}
	if _, err := f.runner.Decide(t.Context(), second["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalApproved}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	if thread, err := f.store.Thread(t.Context(), f.thread.ID); err != nil || thread.PlanMode {
		t.Fatalf("the approved plan did not end the plan mode: %v", err)
	}
	var history strings.Builder
	for _, message := range f.messages(t) {
		history.WriteString(message.Content + "\n")
	}
	if got := history.String(); !strings.Contains(got, "plan mode") || !strings.Contains(got, "answered: add tests") {
		t.Fatalf("got %s", got)
	}
}
