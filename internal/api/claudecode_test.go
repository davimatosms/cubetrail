package api

import "testing"

func TestClaudeCodeModelsHaveNamesAndLabels(t *testing.T) {
	server, _ := newServerWithStore(t)
	models := call(t, server, "GET", "/api/claude-code/models", "", 200)["models"].([]any)
	for _, item := range models {
		model, ok := item.(map[string]any)
		if !ok || model["name"] == "" || model["label"] == "" {
			t.Fatalf("the menu cannot show %v", item)
		}
	}
	if len(models) == 0 {
		t.Fatal("no models")
	}
}
