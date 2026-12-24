package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestAgentGetsTheAnswerOfTheUserEvenInPlanMode(t *testing.T) {
	step := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return askTool("c1", "ask_user", `{"question":"Which?","options":["A","A"]}`), nil
		case 2:
			return askTool("c2", "ask_user", `{"question":"Which?","options":["A","B"]}`), nil
		case 3:
			return askTool("c3", "ask_user", `{"question":"Sure?","options":["Yes","No"]}`), nil
		}
		return llm.Response{Text: lastMessage(request).Content}, nil
	}))
	if err := f.runner.SetPlanMode(t.Context(), f.thread.ID, true); err != nil {
		t.Fatal(err)
	}
	f.send(t, "go")
	first := f.waitFor(t, events.ApprovalRequired)
	if _, err := f.runner.Decide(t.Context(), first["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalApproved, Comment: "B"}); err != nil {
		t.Fatal(err)
	}
	second := f.waitFor(t, events.ApprovalRequired)
	if _, err := f.runner.Decide(t.Context(), second["id"].(string), domain.ApprovalAnswer{Decision: domain.ApprovalRejected}); err != nil {
		t.Fatal(err)
	}
	f.waitUntilIdle(t)
	var history strings.Builder
	for _, message := range f.messages(t) {
		history.WriteString(message.Content + "\n")
	}
	for _, want := range []string{"must be different", "The user answered: B", "rejected this action"} {
		if !strings.Contains(history.String(), want) {
			t.Errorf("%q is missing in %s", want, history.String())
		}
	}
}
