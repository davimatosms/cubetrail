package llm

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

var anthropicToolAnswer = []string{
	`{"type":"message_start","message":{"usage":{"input_tokens":5,"cache_creation_input_tokens":10,"cache_read_input_tokens":100,"output_tokens":1}}}`,
	`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":"","signature":""}}`,
	`{"type":"ping"}`,
	`{"type":"content_block_delta","index":0,"delta":{"type":"signature_delta","signature":"assinado"}}`,
	`{"type":"content_block_stop","index":0}`,
	`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":""}}`,
	`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"Vou "}}`,
	`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":"ler"}}`,
	`{"type":"content_block_start","index":2,"content_block":{"type":"tool_use","id":"toolu_1","name":"fs_read","input":{}}}`,
	`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"{\"path\":"}}`,
	`{"type":"content_block_delta","index":2,"delta":{"type":"input_json_delta","partial_json":"\"a\"}"}}`,
	`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"output_tokens":40}}`,
	`{"type":"message_stop"}`,
}

func TestAnthropicStreamAndReplay(t *testing.T) {
	provider := NewAnthropic(serveStream(t, anthropicToolAnswer...).URL, "chave", http.DefaultClient)
	request := Request{Model: "m", Messages: []Message{{Role: RoleSystem, Content: "s"}, {Role: RoleUser, Content: "leia"}}}
	streamed := ""
	response, err := provider.Stream(t.Context(), request, func(text string) { streamed += text })
	if err != nil {
		t.Fatal(err)
	}
	if streamed != "Vou ler" || response.Text != streamed || response.Usage != (domain.Usage{TokensIn: 115, TokensOut: 40, CachedTokens: 100}) ||
		len(response.ToolCalls) != 1 || string(response.ToolCalls[0].Arguments) != `{"path":"a"}` {
		t.Fatalf("got %+v", response)
	}

	request.Messages = append(request.Messages,
		Message{Role: RoleAssistant, Content: response.Text, ToolCalls: response.ToolCalls, ProviderState: response.ProviderState},
		Message{Role: RoleTool, ToolCallID: "toolu_1", Content: ""})
	const thinking = `{"type":"thinking","thinking":"","signature":"assinado"}`
	const rest = `{"type":"text","text":"Vou ler"},{"type":"tool_use","id":"toolu_1","name":"fs_read","input":{"path":"a"}}`
	const result = `{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_1","content":""}]}`
	if got := messagesJSON(t, request); !strings.Contains(got, thinking+","+rest) || !strings.Contains(got, result) {
		t.Fatalf("same conversation: %s", got)
	}
	// Thinking signed for a different conversation would be refused.
	request.Messages[0].Content = "outra instrução"
	if got := messagesJSON(t, request); strings.Contains(got, "assinado") || !strings.Contains(got, rest) {
		t.Fatalf("changed conversation: %s", got)
	}
}

func messagesJSON(t *testing.T, request Request) string {
	t.Helper()
	converted, _ := newAnthropicRequest(request)
	encoded, err := json.Marshal(converted.Messages)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

func TestAnthropicRequestIsCachedAndAuthenticated(t *testing.T) {
	var body, key, version string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, _ := io.ReadAll(r.Body)
		body, key, version = string(content), r.Header.Get("x-api-key"), r.Header.Get("anthropic-version")
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"type":"error","error":{"type":"rate_limit_error","message":"slow down chave"}}`)
	}))
	defer server.Close()
	calls := []domain.ToolCall{{ID: "call:1", Name: "a", Arguments: []byte(`"quebrado"`)}, {ID: "call:2", Name: "b", Arguments: []byte(`{}`)}}
	_, err := NewAnthropic(server.URL, "chave", http.DefaultClient).Stream(t.Context(), Request{Model: "m",
		Tools: []ToolSpec{{Name: "a", Schema: []byte(`{"type":"object"}`)}},
		Messages: []Message{{Role: RoleSystem, Content: "s"}, {Role: RoleUser, Content: "oi"}, {Role: RoleAssistant, ToolCalls: calls},
			{Role: RoleTool, ToolCallID: "call:1", Content: "1"}, {Role: RoleTool, ToolCallID: "call:2", Content: "2"}}}, ignoreText)
	var refusal *APIError
	if !errors.As(err, &refusal) || refusal.StatusCode != 429 || strings.Contains(err.Error(), "chave") {
		t.Fatalf("got %v", err)
	}
	for _, want := range []string{
		`"system":[{"type":"text","text":"s","cache_control":{"type":"ephemeral"}}]`, `"cache_control":{"type":"ephemeral"}}`,
		`"input_schema":{"type":"object"}`, `"id":"call_1","name":"a","input":{"invalid":"quebrado"}`,
		`{"type":"tool_result","tool_use_id":"call_1","content":"1"},{"type":"tool_result","tool_use_id":"call_2","content":"2"}`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("request misses %s in %s", want, body)
		}
	}
	if key != "chave" || version != anthropicVersion {
		t.Errorf("key=%q version=%q", key, version)
	}
}

func TestAnthropicStopsAreNotSuccess(t *testing.T) {
	stopWith := func(reason string) []string {
		events := append([]string{}, anthropicToolAnswer...)
		events[len(events)-2] = `{"type":"message_delta","delta":{"stop_reason":"` + reason + `"}}`
		return events
	}
	cases := map[string]struct {
		events []string
		want   error
	}{
		"max tokens": {stopWith("max_tokens"), ErrResponseTooLong},
		"refusal":    {stopWith("refusal"), ErrRefused},
		"cut":        {anthropicToolAnswer[:9], ErrIncompleteResponse},
		"overloaded": {append(anthropicToolAnswer[:8:8], `{"type":"error","error":{"message":"Overloaded"}}`), nil},
	}
	for name, tc := range cases {
		response, err := NewAnthropic(serveStream(t, tc.events...).URL, "", http.DefaultClient).Stream(t.Context(), Request{}, ignoreText)
		if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) || len(response.ToolCalls) != 0 || response.Text != "Vou ler" {
			t.Errorf("%s: got %+v, %v", name, response, err)
		}
	}
}
