package api

import (
	"context"
	"testing"

	"github.com/davimatosms/cubetrail/internal/ollama"
)

func TestOllamaInstallNeedsConfirmation(t *testing.T) {
	server, _ := newServerWithStore(t)
	opened := ""
	server.openBrowser = func(_ context.Context, address string) error { opened = address; return nil }
	call(t, server, "POST", "/api/ollama/install", `{}`, 400)
	if opened != "" {
		t.Fatal("opened without confirmation")
	}
	call(t, server, "POST", "/api/ollama/install", `{"confirmed":true}`, 200)
	if opened != ollama.DownloadPage {
		t.Fatalf("opened %q", opened)
	}
}

func TestOllamaOfflineIsExplained(t *testing.T) {
	server, _ := newServerWithStore(t)
	call(t, server, "GET", "/api/ollama/models", "", 503)
	call(t, server, "POST", "/api/ollama/downloads/cancel", `{"model":"x"}`, 404)
	call(t, server, "POST", "/api/ollama/downloads", `{"model":""}`, 400)
}
