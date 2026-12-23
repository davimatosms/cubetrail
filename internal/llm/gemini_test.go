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

func TestGeminiStreamAndReplay(t *testing.T) {
	server := serveStream(t,
		`{"candidates":[{"content":{"role":"model","parts":[{"text":"pensando","thought":true},{"text":"Vou "}]}}]}`,
		`{"candidates":[{"content":{"parts":[{"text":"ler"}]}}]}`,
		`{"candidates":[{"content":{"parts":[{"functionCall":{"name":"a","args":{"x":1}},"thoughtSignature":"S"},{"functionCall":{"id":"g2","name":"b"}}]},"finishReason":"STOP"}],"usageMetadata":{"promptTokenCount":100,"cachedContentTokenCount":60,"candidatesTokenCount":7,"thoughtsTokenCount":3}}`)
	response, err := NewGemini(server.URL, "chave", http.DefaultClient).Stream(t.Context(), Request{Model: "m"}, ignoreText)
	if err != nil {
		t.Fatal(err)
	}
	if response.Text != "Vou ler" || len(response.ToolCalls) != 2 || string(response.ToolCalls[1].Arguments) != "{}" ||
		response.Usage != (domain.Usage{TokensIn: 100, TokensOut: 10, CachedTokens: 60}) {
		t.Fatalf("got %+v", response)
	}
	encoded, err := json.Marshal(newGeminiRequest(Request{Messages: []Message{
		{Role: RoleAssistant, ToolCalls: response.ToolCalls, ProviderState: response.ProviderState},
		{Role: RoleTool, ToolCallID: response.ToolCalls[0].ID, Content: "1"}, {Role: RoleTool, ToolCallID: "g2", Content: "2"},
	}}))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`{"text":"Vou ler"},{"thoughtSignature":"S","functionCall":{"name":"a","args":{"x":1}}},{"functionCall":{"id":"g2","name":"b"}}`,
		`{"role":"user","parts":[{"functionResponse":{"name":"a","response":{"output":"1"}}},{"functionResponse":{"id":"g2","name":"b","response":{"output":"2"}}}]}`,
	} {
		if !strings.Contains(string(encoded), want) {
			t.Errorf("request misses %s in %s", want, encoded)
		}
	}
}

func TestGeminiRequest(t *testing.T) {
	var body, address, key string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, _ := io.ReadAll(r.Body)
		body, address, key = string(content), r.URL.String(), r.Header.Get("x-goog-api-key")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, `{"error":{"code":400,"message":"API key not valid: chave"}}`)
	}))
	defer server.Close()
	_, err := NewGemini(server.URL, "chave", http.DefaultClient).Stream(t.Context(), Request{Model: "gemini-x",
		Tools: []ToolSpec{{Name: "a", Schema: []byte(`{"type":"object"}`)}},
		Messages: []Message{{Role: RoleSystem, Content: "s"}, {Role: RoleUser, Content: "oi"},
			{Role: RoleAssistant, ToolCalls: []domain.ToolCall{{ID: "1", Name: "a", Arguments: []byte(`{}`)}}}}}, ignoreText)
	if err == nil || strings.Contains(err.Error(), "chave") {
		t.Fatalf("got %v", err)
	}
	if address != "/models/gemini-x:streamGenerateContent?alt=sse" || key != "chave" {
		t.Errorf("address=%s key=%s", address, key)
	}
	for _, want := range []string{`"systemInstruction":{"parts":[{"text":"s"}]}`, `"parametersJsonSchema":{"type":"object"}`, `"thoughtSignature":"` + geminiUnsignedCall} {
		if !strings.Contains(body, want) {
			t.Errorf("request misses %s in %s", want, body)
		}
	}
}

func TestGeminiStopsAreNotSuccess(t *testing.T) {
	const call = `{"candidates":[{"content":{"parts":[{"functionCall":{"name":"a"}}]},"finishReason":"`
	cases := map[string]error{
		call + `MAX_TOKENS"}]}`: ErrResponseTooLong,
		call + `SAFETY"}]}`:     ErrRefused,
		call + `"}]}`:           ErrIncompleteResponse,
		`{"promptFeedback":{"blockReason":"OTHER"}}`: ErrRefused,
	}
	for event, want := range cases {
		response, err := NewGemini(serveStream(t, strings.ReplaceAll(event, "\n", "")).URL, "", http.DefaultClient).Stream(t.Context(), Request{}, ignoreText)
		if !errors.Is(err, want) || len(response.ToolCalls) != 0 {
			t.Errorf("%s: got %+v, %v", event, response, err)
		}
	}
}
