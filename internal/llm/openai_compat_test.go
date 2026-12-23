package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func ignoreText(string) {}

func serveStream(t *testing.T, events ...string) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for _, event := range events {
			fmt.Fprintf(w, "data: %s\n\n", event)
		}
	}))
	t.Cleanup(server.Close)
	return server
}

func TestStreamJoinsTextFragmentedToolCallsAndUsage(t *testing.T) {
	server := serveStream(t,
		`{"choices":[{"delta":{"content":"Vou "}}]}`,
		`{"choices":[{"delta":{"content":"ler."}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"a","function":{"name":"fs_read","arguments":"{\"pa"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"function":{"arguments":"th\":\"x\"}"}}]}}]}`,
		`{"choices":[{"delta":{"tool_calls":[{"index":0,"id":"b","function":{"name":"broken","arguments":"{oops"}}]}}]}`,
		`{"choices":[{"delta":{},"finish_reason":"tool_calls"}]}`,
		`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":5,"prompt_tokens_details":{"cached_tokens":7}}}`,
		`[DONE]`)

	var chunks []string
	response, err := NewOpenAICompatible(server.URL+"/", "", server.Client()).Stream(t.Context(), Request{Model: "m"}, func(chunk string) { chunks = append(chunks, chunk) })
	if err != nil {
		t.Fatal(err)
	}
	want := Response{
		Text: "Vou ler.",
		ToolCalls: []domain.ToolCall{
			{ID: "a", Name: "fs_read", Arguments: json.RawMessage(`{"path":"x"}`)},
			{ID: "b", Name: "broken", Arguments: json.RawMessage(`"{oops"`)},
		},
		Usage: domain.Usage{TokensIn: 10, TokensOut: 5, CachedTokens: 7},
	}
	if !reflect.DeepEqual(response, want) || len(chunks) != 2 {
		t.Fatalf("got %+v (%d chunks), want %+v", response, len(chunks), want)
	}
}

func TestStreamReportsConnectionCutInTheMiddle(t *testing.T) {
	server := serveStream(t, `{"choices":[{"delta":{"content":"Pela"}}]}`)
	response, err := NewOpenAICompatible(server.URL, "", server.Client()).Stream(t.Context(), Request{}, ignoreText)
	if !errors.Is(err, ErrIncompleteResponse) || response.Text != "Pela" {
		t.Fatalf("got %q, %v", response.Text, err)
	}
}

func TestStreamErrorsNeverExposeTheKey(t *testing.T) {
	const key = "chave-super-secreta"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+key {
			t.Error("key was not sent")
		}
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, `{"error":{"message":"Incorrect key: %s"}}`, key)
	}))
	defer server.Close()

	_, err := NewOpenAICompatible(server.URL, key, server.Client()).Stream(t.Context(), Request{}, ignoreText)
	var apiError *APIError
	if !errors.As(err, &apiError) || apiError.StatusCode != http.StatusUnauthorized {
		t.Fatalf("got %v", err)
	}
	if strings.Contains(err.Error(), key) {
		t.Fatalf("key leaked: %v", err)
	}
}

func TestCancelStopsTheRequestAndKeepsPartialText(t *testing.T) {
	disconnected := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(io.Discard, r.Body)
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"oi\"}}]}\n\n")
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		close(disconnected)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(t.Context())
	response, err := NewOpenAICompatible(server.URL, "", server.Client()).Stream(ctx, Request{}, func(string) { cancel() })
	if !errors.Is(err, context.Canceled) || response.Text != "oi" {
		t.Fatalf("got %q, %v", response.Text, err)
	}
	select {
	case <-disconnected:
	case <-time.After(5 * time.Second):
		t.Fatal("the provider kept generating after the cancellation")
	}
}

func TestRequestCarriesToolConversation(t *testing.T) {
	var sent map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&sent); err != nil {
			t.Error(err)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	_, err := NewOpenAICompatible(server.URL, "", server.Client()).Stream(t.Context(), Request{
		Model: "m",
		Messages: []Message{
			{Role: RoleAssistant, ToolCalls: []domain.ToolCall{{ID: "a", Name: "fs_read", Arguments: json.RawMessage(`{"path":"x"}`)}}},
			{Role: RoleTool, ToolCallID: "a", Content: "conteúdo"},
		},
		Tools: []ToolSpec{{Name: "fs_read", Schema: json.RawMessage(`{"type":"object"}`)}},
	}, ignoreText)
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(sent)
	for _, want := range []string{`"arguments":"{\"path\":\"x\"}"`, `"tool_call_id":"a"`, `"parameters":{"type":"object"}`, `"include_usage":true`} {
		if !strings.Contains(string(encoded), want) {
			t.Errorf("missing %s in %s", want, encoded)
		}
	}
}

// TestRealOllama runs only when CUBETRAIL_TEST_OLLAMA_MODEL names an installed model.
func TestRealOllama(t *testing.T) {
	model := os.Getenv("CUBETRAIL_TEST_OLLAMA_MODEL")
	if model == "" {
		t.Skip("CUBETRAIL_TEST_OLLAMA_MODEL not set")
	}
	response, err := NewOpenAICompatible("http://localhost:11434/v1", "", http.DefaultClient).Stream(t.Context(), Request{
		Model:    model,
		Messages: []Message{{Role: RoleUser, Content: "Leia o arquivo main.go usando a ferramenta. /no_think"}},
		Tools:    []ToolSpec{{Name: "fs_read", Description: "Lê um arquivo", Schema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`)}},
	}, ignoreText)
	if err != nil {
		t.Fatal(err)
	}
	if len(response.ToolCalls) != 1 || response.ToolCalls[0].Name != "fs_read" || response.Usage.TokensIn == 0 {
		t.Fatalf("unexpected response: %+v", response)
	}
	t.Logf("%s %s", response.ToolCalls[0].Arguments, fmt.Sprint(response.Usage))
}
