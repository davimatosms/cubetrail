package api

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestAgentGoesToAnotherComputer(t *testing.T) {
	origin, originStore := newServerWithStore(t)
	coder, err := originStore.Agent(t.Context(), "coder")
	if err != nil {
		t.Fatal(err)
	}
	coder.Permissions[domain.ActionRunCommands] = domain.PolicyAllow
	coder.Look = &domain.Look{Head: "detective", Face: "monocle", Neck: "scarf", Outfit: "none", Hand: "magnifier", Tints: map[string]string{"neck": "#8a5a3c"}}
	if err := originStore.UpdateAgent(t.Context(), coder); err != nil {
		t.Fatal(err)
	}
	send := func(server *Server, method, path, body string, status int) string {
		t.Helper()
		response := respond(server, newRequest(method, path, body))
		if response.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, response.Code, response.Body)
		}
		return response.Body.String()
	}
	send(origin, "PUT", "/api/agents/coder/soul", `{"content":"Write small functions."}`, 200)
	send(origin, "PUT", "/api/agents/coder/memory", `{"content":"private-memory"}`, 200)
	for _, name := range []string{"release", "review", "hidden"} {
		send(origin, "POST", "/api/skills", `{"name":"`+name+`","description":"When needed","steps":"Do it."}`, 204)
	}
	send(origin, "PUT", "/api/skills/hidden/agents", `{"agent_ids":[]}`, 204)
	file := send(origin, "GET", "/api/agents/coder/export", "", 200)
	if strings.Contains(file, "private-memory") || strings.Contains(file, "hidden") || strings.Contains(file, "permissions") {
		t.Fatalf("the file has more than it should: %s", file)
	}

	target, store := newServerWithStore(t)
	send(target, "POST", "/api/skills", `{"name":"review","description":"Mine","steps":"My steps."}`, 204)
	var imported struct {
		ID          string             `json:"id"`
		Name        string             `json:"name"`
		Permissions domain.Permissions `json:"permissions"`
		Look        *domain.Look       `json:"look"`
	}
	if err := json.Unmarshal([]byte(send(target, "POST", "/api/agents/import", file, 201)), &imported); err != nil {
		t.Fatal(err)
	}
	if imported.Name != "Coder 2" || imported.Permissions[domain.ActionRunCommands] != domain.PolicyAsk {
		t.Fatalf("imported=%+v", imported)
	}
	if !reflect.DeepEqual(imported.Look, coder.Look) {
		t.Fatalf("look=%+v", imported.Look)
	}
	if soul := send(target, "GET", "/api/agents/"+imported.ID+"/soul", "", 200); !strings.Contains(soul, "Write small functions.") {
		t.Fatalf("soul=%s", soul)
	}
	found := send(target, "GET", "/api/skills", "", 200)
	if !strings.Contains(found, "My steps.") || !strings.Contains(found, `"agent_ids":["`+imported.ID+`"]`) {
		t.Fatalf("skills=%s", found)
	}

	// A bad file leaves nothing behind.
	before, err := store.Agents(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	valid := `{"cubetrail_agent":1,"name":"New","role":"","color":"lime","accessory":"none","max_steps":8,"instructions":"","skills":[]}`
	for name, body := range map[string]string{
		"another version": strings.Replace(valid, `"cubetrail_agent":1`, `"cubetrail_agent":2`, 1),
		"unknown field":   strings.Replace(valid, `"role"`, `"permissions":{},"role"`, 1),
		"bad skill":       strings.Replace(valid, `"skills":[]`, `"skills":[{"name":"../x","description":"a","steps":"b"}]`, 1),
		"long text":       strings.Replace(valid, `"instructions":""`, `"instructions":"`+strings.Repeat("a", 40<<10)+`"`, 1),
	} {
		if response := respond(target, newRequest("POST", "/api/agents/import", body)); response.Code != 400 {
			t.Errorf("%s: %d", name, response.Code)
		}
	}
	if after, err := store.Agents(t.Context()); err != nil || len(after) != len(before) {
		t.Fatalf("before=%d after=%d err=%v", len(before), len(after), err)
	}
}
