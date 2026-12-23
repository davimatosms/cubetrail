package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func callTool(name, arguments string) llm.Response {
	return llm.Response{ToolCalls: []domain.ToolCall{{ID: domain.NewID(), Name: name, Arguments: json.RawMessage(arguments)}}}
}

// scriptedAnswers returns one response per call, in order.
func scriptedAnswers(t *testing.T, requests *[]llm.Request, responses ...llm.Response) scriptedModel {
	return func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		*requests = append(*requests, request)
		if len(*requests) > len(responses) {
			t.Error("the model was called too many times")
			return llm.Response{Text: "fim"}, nil
		}
		return responses[len(*requests)-1], nil
	}
}

func TestToolResultsAndMistakesGoBackToTheModel(t *testing.T) {
	var requests []llm.Request
	f := newFixture(t, scriptedAnswers(t, &requests,
		callTool("memory_save", `{"nota":"errado"}`),
		callTool("memory_save", `{"note":"Usa\n tabs"}`),
		llm.Response{Text: "Pronto."}))
	f.send(t, "lembre que uso tabs")
	if payload := f.waitFor(t, events.ToolResult); payload["status"] != "failed" {
		t.Fatalf("got %v", payload)
	}
	if payload := f.waitFor(t, events.ToolResult); payload["status"] != "complete" {
		t.Fatalf("got %v", payload)
	}
	f.waitUntilIdle(t)

	second := requests[1].Messages[len(requests[1].Messages)-1]
	if second.Role != llm.RoleTool || !strings.Contains(second.Content, "argumentos inválidos") {
		t.Fatalf("the model did not see its mistake: %+v", second)
	}
	learned, err := f.runner.Identities.Read("coder", memory.MemoryFile)
	if err != nil || learned != "- Usa tabs\n" {
		t.Fatalf("got %q, %v", learned, err)
	}
}

func TestStepLimitStopsTheAgent(t *testing.T) {
	calls := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		calls++
		return callTool("memory_save", fmt.Sprintf(`{"note":"passo %d"}`, calls)), nil
	}))
	f.send(t, "comece")
	if reason := f.waitFor(t, events.AgentError)["reason"]; !strings.Contains(reason.(string), "limite") {
		t.Fatalf("got %v", reason)
	}
	if calls != domain.DefaultMaxSteps {
		t.Fatalf("got %d calls", calls)
	}
}
