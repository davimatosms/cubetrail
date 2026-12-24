package llm

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestResponsesRequestCanSearchTheWeb(t *testing.T) {
	encoded, err := json.Marshal(newResponsesRequest(Request{Model: "m", SearchesWeb: true}))
	if err != nil || !strings.Contains(string(encoded), `"tools":[{"type":"web_search"}]`) {
		t.Fatalf("got %s, %v", encoded, err)
	}
}
