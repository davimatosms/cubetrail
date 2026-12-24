package api

import (
	"fmt"
	"testing"
)

func TestSkillLifecycle(t *testing.T) {
	server, _ := newServerWithStore(t)
	const draft = `{"name":"notes","description":"Writes notes","steps":"1. Go"}`
	call(t, server, "POST", "/api/skills", draft, 204)
	call(t, server, "POST", "/api/skills", draft, 409)
	call(t, server, "POST", "/api/skills", `{"name":"Bad Name","description":"d","steps":"s"}`, 400)
	call(t, server, "PUT", "/api/skills/notes", `{"description":"Writes notes","steps":"1. Stop"}`, 204)
	call(t, server, "PUT", "/api/skills/notes/agents", `{"agent_ids":["coder"]}`, 204)
	call(t, server, "PUT", "/api/skills/other/agents", `{"agent_ids":[]}`, 404)
	skill := call(t, server, "GET", "/api/skills", "", 200)["skills"].([]any)[0].(map[string]any)
	if skill["steps"] != "1. Stop" || fmt.Sprint(skill["agent_ids"]) != "[coder]" {
		t.Fatalf("got %v", skill)
	}
	call(t, server, "DELETE", "/api/skills/notes", "", 204)
	call(t, server, "DELETE", "/api/skills/notes", "", 404)
}
