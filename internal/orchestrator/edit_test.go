package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// letterTool sends the text it has, which the user can change.
type letterTool struct{ sent *[]string }

func (letterTool) Spec() tools.Spec {
	return tools.Spec{Name: "letter", Schema: json.RawMessage(`{"type":"object"}`), Core: true}
}

func (l letterTool) Prepare(context.Context, tools.Scope, json.RawMessage) (tools.Call, error) {
	return l.write("draft"), nil
}

func (l letterTool) write(body string) tools.Call {
	return tools.Call{
		Title: "Send", Risk: tools.RiskAlwaysAsk, Details: map[string]string{"body": body},
		Run: func(context.Context) (string, error) { *l.sent = append(*l.sent, body); return "sent", nil },
		Edit: func(edits map[string]string) (tools.Call, error) {
			if edits["body"] == "" {
				return tools.Call{}, &domain.ValidationError{Field: "edits", Message: "no body"}
			}
			return l.write(edits["body"]), nil
		},
	}
}

func TestEditedRequestRunsAsTheUserLeftIt(t *testing.T) {
	var requests []llm.Request
	var sent []string
	f := newFixture(t, scriptedAnswers(t, &requests, callTool("letter", `{}`), llm.Response{Text: "fim"}))
	f.runner.Tools = []tools.Tool{letterTool{&sent}}
	f.send(t, "send it")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)

	var refused *domain.ValidationError
	for _, answer := range []domain.ApprovalAnswer{
		{Decision: domain.ApprovalApproved, Edits: map[string]string{"other": "x"}},
		{Decision: domain.ApprovalRejected, Edits: map[string]string{"body": "x"}},
	} {
		if _, err := f.runner.Decide(t.Context(), id, answer); !errors.As(err, &refused) {
			t.Fatalf("%+v: got %v", answer, err)
		}
	}
	approval, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalApproved, Edits: map[string]string{"body": "final"}})
	if err != nil || string(approval.Details) != `{"body":"final"}` {
		t.Fatalf("details=%s err=%v", approval.Details, err)
	}
	f.waitUntilIdle(t)
	if len(sent) != 1 || sent[0] != "final" {
		t.Fatalf("sent %q", sent)
	}
	last := requests[len(requests)-1].Messages
	if result := last[len(last)-1].Content; !strings.Contains(result, `{"body":"final"}`) || !strings.HasSuffix(result, "sent") {
		t.Fatalf("the agent got %q", result)
	}
}

func TestRequestsWithoutTextsCannotBeEdited(t *testing.T) {
	f, runs := newDangerousFixture(t)
	f.send(t, "faça")
	id := f.waitFor(t, events.ApprovalRequired)["id"].(string)
	var refused *domain.ValidationError
	if _, err := f.runner.Decide(t.Context(), id, domain.ApprovalAnswer{Decision: domain.ApprovalApproved, Edits: map[string]string{"command": "x"}}); !errors.As(err, &refused) || runs.Load() != 0 {
		t.Fatalf("runs=%d err=%v", runs.Load(), err)
	}
}
