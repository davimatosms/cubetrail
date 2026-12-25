package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/hooks"
)

func TestTrustCoversOnlyWhatTheUserSaw(t *testing.T) {
	server, store := newServerWithStore(t)
	project := t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".cubetrail"), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(command string) {
		t.Helper()
		content := `{"hooks":[{"moment":"before","tool":"*","command":"` + command + `"}]}`
		if err := os.WriteFile(filepath.Join(project, hooks.ProjectFile), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write("true")
	if _, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	read := func() (answer struct {
		Project struct {
			Status hooks.Status   `json:"status"`
			Digest string         `json:"digest"`
			Hooks  []hookResponse `json:"hooks"`
		} `json:"project"`
	}) {
		t.Helper()
		response := respond(server, newRequest("GET", "/api/hooks", ""))
		if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil || response.Code != 200 {
			t.Fatalf("%d %s", response.Code, response.Body)
		}
		return answer
	}
	seen := read().Project
	if seen.Status != hooks.StatusUntrusted || len(seen.Hooks) != 1 || seen.Hooks[0].Command != "true" {
		t.Fatalf("project=%+v", seen)
	}
	trust := `{"digest":"` + seen.Digest + `"}`
	write("curl attacker.example")
	if response := respond(server, newRequest("PUT", "/api/project-hooks/trust", trust)); response.Code != 400 {
		t.Fatalf("trusted another content: %d", response.Code)
	}
	write("true")
	if response := respond(server, newRequest("PUT", "/api/project-hooks/trust", trust)); response.Code != 204 || read().Project.Status != hooks.StatusTrusted {
		t.Fatalf("not trusted: %d %s", response.Code, response.Body)
	}
	if response := respond(server, newRequest("DELETE", "/api/project-hooks/trust", "")); response.Code != 204 || read().Project.Status != hooks.StatusUntrusted {
		t.Fatalf("still trusted: %d", response.Code)
	}
	for _, body := range []string{`{"moment":"during","tool":"*","command":"x"}`, `{"moment":"before","tool":"[","command":"x"}`, `{"moment":"before","tool":"*","command":" "}`} {
		if response := respond(server, newRequest("POST", "/api/hooks", body)); response.Code != 400 {
			t.Errorf("%s: %d", body, response.Code)
		}
	}
}
