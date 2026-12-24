package ollama

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
)

// newServer simulates Ollama. The model "lento" never finishes downloading.
func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, `{"version":"1.2.3"}`) })
	mux.HandleFunc("GET /api/tags", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, `{"models":[{"name":"qwen3:8b","size":5,"details":{"parameter_size":"8.2B"}}]}`)
	})
	mux.HandleFunc("DELETE /api/delete", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	mux.HandleFunc("POST /api/pull", func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Model string }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		fmt.Fprintln(w, `{"status":"pulling manifest"}`)
		fmt.Fprintln(w, `{"status":"pulling a","digest":"a","total":100,"completed":40}`)
		fmt.Fprintln(w, `{"status":"pulling b","digest":"b","total":10,"completed":10}`)
		w.(http.Flusher).Flush()
		switch request.Model {
		case "lento":
			<-r.Context().Done()
		case "ruim":
			fmt.Fprintln(w, `{"error":"file does not exist"}`)
		case "cortado":
		default:
			fmt.Fprintln(w, `{"status":"success"}`)
		}
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func TestStatusTellsTheThreeStatesApart(t *testing.T) {
	client := NewClient(newServer(t).URL)
	if got := client.Status(t.Context()); got != (Status{State: Ready, Version: "1.2.3"}) {
		t.Fatalf("got %+v", got)
	}
	offline := NewClient("http://127.0.0.1:1")
	for installed, want := range map[bool]State{true: Stopped, false: NotInstalled} {
		offline.isInstalled = func() bool { return installed }
		if got := offline.Status(t.Context()); got.State != want {
			t.Errorf("installed=%v: got %s", installed, got.State)
		}
	}
	if _, err := offline.Models(t.Context()); !errors.Is(err, ErrUnavailable) {
		t.Errorf("got %v", err)
	}
}

func TestModels(t *testing.T) {
	client := NewClient(newServer(t).URL)
	models, err := client.Models(t.Context())
	if err != nil || len(models) != 1 || models[0] != (Model{Name: "qwen3:8b", SizeBytes: 5, ParameterSize: "8.2B"}) {
		t.Fatalf("got %+v, %v", models, err)
	}
	if err := client.Delete(t.Context(), "nada"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
}

// waitForDownload returns the first event of a model with the given status.
func waitForDownload(t *testing.T, subscription *events.Subscription, model string, status DownloadStatus) Download {
	t.Helper()
	timeout := time.After(5 * time.Second)
	for {
		select {
		case encoded := <-subscription.Events:
			var event struct{ Payload Download }
			if err := json.Unmarshal(encoded, &event); err != nil {
				t.Fatal(err)
			}
			if event.Payload.Model == model && event.Payload.Status == status {
				return event.Payload
			}
		case <-timeout:
			t.Fatalf("%s never became %s", model, status)
		}
	}
}

func TestDownloads(t *testing.T) {
	hub := events.NewHub()
	subscription := hub.Subscribe()
	downloads := NewDownloads(NewClient(newServer(t).URL), hub)
	defer downloads.Close()
	start := func(model string) {
		t.Helper()
		if err := downloads.Start(model); err != nil {
			t.Fatal(err)
		}
	}
	start("bom")
	if got := waitForDownload(t, subscription, "bom", Completed); got.CompletedBytes != 110 || got.TotalBytes != 110 {
		t.Fatalf("got %+v", got)
	}
	start("ruim")
	if got := waitForDownload(t, subscription, "ruim", Failed); got.Error != "file does not exist" {
		t.Fatalf("got %+v", got)
	}
	start("cortado")
	waitForDownload(t, subscription, "cortado", Failed)

	start("lento")
	if err := downloads.Start("lento"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("second download: %v", err)
	}
	if err := downloads.Cancel("lento"); err != nil {
		t.Fatal(err)
	}
	waitForDownload(t, subscription, "lento", Cancelled)
	if err := downloads.Cancel("lento"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("got %v", err)
	}
	start("lento")
	downloads.Close()
	if len(downloads.Active()) != 0 || downloads.Start("bom") == nil {
		t.Fatal("downloads survived the shutdown")
	}
}

func TestContextWindowLoadsTheModelOnlyWhenNeeded(t *testing.T) {
	loads := 0
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/ps", func(w http.ResponseWriter, _ *http.Request) {
		if loads == 0 {
			_, _ = w.Write([]byte(`{"models":[{"name":"outro:1b","context_length":9}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"qwen3:latest","context_length":4096}]}`))
	})
	mux.HandleFunc("POST /api/generate", func(w http.ResponseWriter, _ *http.Request) {
		loads++
		_, _ = w.Write([]byte(`{"done":true}`))
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	client := NewClient(server.URL)
	for range 2 {
		if size, err := client.ContextWindow(t.Context(), "qwen3"); err != nil || size != 4096 {
			t.Fatalf("got %d, %v", size, err)
		}
	}
	if loads != 1 {
		t.Errorf("loaded %d times", loads)
	}
}
