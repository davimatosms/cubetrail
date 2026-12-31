package api

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestProjectRoutes(t *testing.T) {
	server, _ := newServerWithStore(t)
	add := func(dir string) {
		t.Helper()
		body, err := json.Marshal(map[string]string{"project_dir": dir})
		if err != nil {
			t.Fatal(err)
		}
		call(t, server, "PATCH", "/api/settings", string(body), 200)
	}
	list := func() []any { return call(t, server, "GET", "/api/projects", "", 200)["projects"].([]any) }
	if got := list(); len(got) != 0 {
		t.Fatalf("got %v", got)
	}
	root := t.TempDir()
	one, two := filepath.Join(root, "one"), filepath.Join(root, "two")
	for _, dir := range []string{one, two} {
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		add(dir)
	}
	projects := list()
	first, second := projects[0].(map[string]any), projects[1].(map[string]any)
	if first["current"] != false || second["current"] != true || first["valid"] != true {
		t.Fatalf("got %v", projects)
	}
	id := first["id"].(string)
	call(t, server, "POST", "/api/projects/"+id+"/select", "", 204)
	thread := call(t, server, "POST", "/api/threads", `{"agent_id":"coder","title":"x"}`, 201)
	if thread["project_id"] != id {
		t.Fatalf("got %v", thread)
	}

	moved := filepath.Join(root, "moved")
	if err := os.Rename(one, moved); err != nil {
		t.Fatal(err)
	}
	if got := list()[0].(map[string]any); got["valid"] != false || got["dir"] == "" {
		t.Fatalf("got %v", got)
	}
	body, err := json.Marshal(map[string]string{"dir": moved})
	if err != nil {
		t.Fatal(err)
	}
	call(t, server, "PUT", "/api/projects/"+id, string(body), 204)
	if got := list()[0].(map[string]any); got["valid"] != true || got["id"] != id {
		t.Fatalf("got %v", got)
	}
	call(t, server, "DELETE", "/api/projects/"+id, "", 204)
	if got := list(); len(got) != 1 || got[0].(map[string]any)["current"] != true {
		t.Fatalf("got %v", got)
	}
	call(t, server, "DELETE", "/api/projects/"+second["id"].(string), "", 400)
	call(t, server, "POST", "/api/projects/missing/select", "", 404)
}
