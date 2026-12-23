package api

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/davimatosms/cubetrail/internal/git"
)

func TestDeletingAThreadProtectsItsWork(t *testing.T) {
	server, store := newServerWithStore(t)
	project := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@exemplo.com", "-c", "commit.gpgsign=false", "commit", "-q", "--allow-empty", "-m", "x"}} {
		if _, err := git.Run(t.Context(), project, args...); err != nil {
			t.Fatal(err)
		}
	}
	id := call(t, server, "POST", "/api/threads", `{"agent_id":"coder","title":"Loop"}`, 201)["id"].(string)
	call(t, server, "DELETE", "/api/threads/"+id+"/worktree", "", 404)
	thread, err := store.Thread(t.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	dir, err := server.worktrees.Dir(t.Context(), thread, project)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if list := call(t, server, "GET", "/api/worktrees", "", 200)["worktrees"].([]any); len(list) != 1 || list[0].(map[string]any)["unsaved_work"] != true {
		t.Fatalf("got %v", list)
	}
	for _, path := range []string{"/api/threads/" + id + "/worktree", "/api/threads/" + id, "/api/agents/coder"} {
		if refused := call(t, server, "DELETE", path, "", 409); refused["error"].(map[string]any)["code"] != "unsaved_work" {
			t.Fatalf("%s: got %v", path, refused)
		}
	}
	call(t, server, "DELETE", "/api/threads/"+id+"?discard_work=true", "", 204)
	call(t, server, "DELETE", "/api/agents/coder", "", 204)
}
