package orchestrator

import (
	"encoding/json"
	"testing"

	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestProviderStateGoesBackOnlyToTheSameModel(t *testing.T) {
	var requests []llm.Request
	f := newFixture(t, scriptedAnswers(t, &requests, llm.Response{Text: "um", ProviderState: json.RawMessage(`{"assinado":1}`)}, llm.Response{Text: "dois"}))
	f.send(t, "a")
	f.waitUntilIdle(t)
	f.send(t, "b")
	f.waitUntilIdle(t)
	stateSent := func(messages []llm.Message) string {
		for _, message := range messages {
			if message.Role == llm.RoleAssistant {
				return string(message.ProviderState)
			}
		}
		t.Fatal("the first answer is missing")
		return ""
	}
	if got := stateSent(requests[1].Messages); got != `{"assinado":1}` {
		t.Fatalf("same model got %q", got)
	}
	agent, err := f.store.Agent(t.Context(), f.thread.AgentID)
	if err != nil {
		t.Fatal(err)
	}
	other := buildPrompt(promptInput{Agent: agent, Provider: "outro", Model: "outro", History: f.messages(t)})
	if got := stateSent(other); got != "" {
		t.Fatalf("another model got %q", got)
	}
}
