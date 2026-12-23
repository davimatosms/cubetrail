package llm

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestResponsesStreamAndReplay(t *testing.T) {
	server := serveStream(t,
		`{"type":"response.created","response":{"usage":null,"error":null}}`,
		`{"type":"response.output_item.done","item":{"type":"reasoning","id":"r1","encrypted_content":"E"}}`,
		`{"type":"response.output_text.delta","delta":"Vou "}`,
		`{"type":"response.output_text.delta","delta":"ler"}`,
		`{"type":"response.output_item.done","item":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"Vou ler"}]}}`,
		`{"type":"response.output_item.done","item":{"type":"function_call","call_id":"c1","namespace":"cubetrail","name":"fs_read","arguments":"{\"path\":\"a\"}"}}`,
		`{"type":"response.completed","response":{"usage":{"input_tokens":10,"output_tokens":4,"input_tokens_details":{"cached_tokens":6}}}}`)
	response, err := NewOpenAIResponses(server.URL, "t", http.DefaultClient).Stream(t.Context(), Request{Model: "m"}, ignoreText)
	if err != nil {
		t.Fatal(err)
	}
	if response.Text != "Vou ler" || len(response.ToolCalls) != 1 || response.ToolCalls[0].Name != "fs_read" || response.ToolCalls[0].ID != "c1" ||
		response.Usage != (domain.Usage{TokensIn: 10, TokensOut: 4, CachedTokens: 6}) {
		t.Fatalf("got %+v", response)
	}
	encoded, err := json.Marshal(newResponsesRequest(Request{Model: "m",
		Tools: []ToolSpec{{Name: "fs_read", Schema: []byte(`{"type":"object"}`)}},
		Messages: []Message{
			{Role: RoleSystem, Content: "a"}, {Role: RoleSystem, Content: "b"}, {Role: RoleUser, Content: "oi"},
			{Role: RoleAssistant, Content: "Vou ler", ToolCalls: response.ToolCalls, ProviderState: response.ProviderState},
			{Role: RoleTool, ToolCallID: "c1", Content: "1"},
			{Role: RoleAssistant, Content: "outro", ToolCalls: []domain.ToolCall{{ID: "x", Name: "b", Arguments: []byte(`{}`)}}},
		}}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`"instructions":"a\n\nb"`, `"store":false,"stream":true`, `"encrypted_content":"E"`,
		`"tools":[{"type":"namespace","name":"cubetrail"`, `{"type":"function_call_output","call_id":"c1","output":"1"}`,
		`{"type":"message","role":"assistant","content":"outro"},{"type":"function_call","call_id":"x","namespace":"cubetrail","name":"b","arguments":"{}"}`,
	} {
		if !strings.Contains(string(encoded), want) {
			t.Errorf("request misses %s in %s", want, encoded)
		}
	}
	if strings.Count(string(encoded), "Vou ler") != 1 {
		t.Errorf("the answer was repeated: %s", encoded)
	}
}

func TestResponsesFailures(t *testing.T) {
	for event, want := range map[string]error{
		`{"type":"response.output_text.delta","delta":"a"}`:                                               ErrIncompleteResponse,
		`{"type":"response.incomplete","response":{"incomplete_details":{"reason":"max_output_tokens"}}}`: ErrResponseTooLong,
		`{"type":"response.incomplete","response":{"incomplete_details":{"reason":"content_filter"}}}`:    ErrRefused,
	} {
		_, err := NewOpenAIResponses(serveStream(t, event).URL, "t", http.DefaultClient).Stream(t.Context(), Request{}, ignoreText)
		if !errors.Is(err, want) {
			t.Errorf("%s: got %v", event, err)
		}
	}
	server := serveStream(t, `{"type":"response.failed","response":{"error":{"code":"x","message":"limite do plano segredo"}}}`)
	_, err := NewOpenAIResponses(server.URL, "segredo", http.DefaultClient).Stream(t.Context(), Request{}, ignoreText)
	if err == nil || !strings.Contains(err.Error(), "limite do plano") || strings.Contains(err.Error(), "segredo") {
		t.Errorf("got %v", err)
	}
}
