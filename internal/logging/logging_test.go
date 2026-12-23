package logging

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestLoggerHidesSecretsAndKeepsUsage(t *testing.T) {
	var output bytes.Buffer
	New(&output, slog.LevelInfo).Info("call",
		"api_key", "leak-1", "access_token", "leak-2", slog.Group("headers", "Authorization", "leak-3"), "tokens_in", 42)

	if strings.Contains(output.String(), "leak") {
		t.Fatalf("secret in log: %s", output.String())
	}
	if !strings.Contains(output.String(), `"tokens_in":42`) {
		t.Fatalf("usage missing from log: %s", output.String())
	}
}
