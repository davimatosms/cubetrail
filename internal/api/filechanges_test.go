package api

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestFileChangeRoutes(t *testing.T) {
	server, store := newServerWithStore(t)
	thread := call(t, server, "POST", "/api/threads", `{"agent_id":"coder","title":"x"}`, 201)["id"].(string)
	if _, err := store.AppendMessage(t.Context(), domain.Message{ID: "m1", ThreadID: thread, Role: domain.RoleUser, Content: "x", Status: domain.StatusComplete, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "kept.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, backup := range []domain.FileBackup{
		{Dir: dir, Path: "back.txt", BeforeHash: "before", Content: []byte("old"), Mode: 0o600, HasCopy: true},
		{Dir: dir, Path: "kept.txt"},
	} {
		if err := store.SaveFileBackup(t.Context(), thread, backup); err != nil {
			t.Fatal(err)
		}
	}
	path := "/api/threads/" + thread + "/changes"
	first := func(field string, got map[string]any) map[string]any { return got[field].([]any)[0].(map[string]any) }
	if got := first("answers", call(t, server, "GET", path, "", 200)); got["message_id"] != "m1" || got["files"] != 2.0 || got["restored"] != 0.0 {
		t.Fatalf("got %v", got)
	}
	files := call(t, server, "GET", path+"/m1", "", 200)["files"].([]any)
	if files[0].(map[string]any)["effect"] != "recreate" || files[1].(map[string]any)["effect"] != "no_copy" {
		t.Fatalf("got %v", files)
	}
	if got := first("answers", call(t, server, "POST", path+"/m1/undo", "", 200)); got["restored"] != 1.0 || got["kept"] != 1.0 {
		t.Fatalf("got %v", got)
	}
	if content, err := os.ReadFile(filepath.Join(dir, "back.txt")); err != nil || string(content) != "old" {
		t.Fatalf("got %q, %v", content, err)
	}
	call(t, server, "GET", path+"/m1", "", 404)
	call(t, server, "POST", path+"/m1/undo", "", 404)
	if got := call(t, server, "GET", "/api/threads/other/changes", "", 200)["answers"].([]any); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
}
