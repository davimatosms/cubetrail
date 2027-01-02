package api

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestDuplicateKeepsTheLimitsOfTheOriginal(t *testing.T) {
	server, store := newServerWithStore(t)
	rule, err := domain.NewCommandRule("coder", "git push *", domain.RuleDeny, time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreatePermissionRule(t.Context(), rule); err != nil {
		t.Fatal(err)
	}
	if err := store.DisableSkill(t.Context(), "release", []string{"coder"}); err != nil {
		t.Fatal(err)
	}
	respond(server, newRequest("PUT", "/api/agents/coder/soul", `{"content":"Small functions."}`))
	respond(server, newRequest("PUT", "/api/agents/coder/memory", `{"content":"private"}`))
	respond(server, newRequest("PATCH", "/api/agents/coder/listing", `{"pinned":true}`))
	if saved := respond(server, newRequest("PATCH", "/api/agents/coder", `{"full_access":true}`)); !strings.Contains(saved.Body.String(), `"full_access":true`) {
		t.Fatalf("%d %s", saved.Code, saved.Body)
	}
	if kept := respond(server, newRequest("PATCH", "/api/agents/coder", `{"role":"Writes code"}`)); !strings.Contains(kept.Body.String(), `"full_access":true`) {
		t.Fatalf("%d %s", kept.Code, kept.Body)
	}

	if saved := respond(server, newRequest("PATCH", "/api/agents/coder", `{"look":{"head":"cap","face":"none","neck":"none","outfit":"hoodie","hand":"mug"}}`)); saved.Code != 200 {
		t.Fatalf("%d %s", saved.Code, saved.Body)
	}
	if kept := respond(server, newRequest("PATCH", "/api/agents/coder", `{"role":"Writes code"}`)); !strings.Contains(kept.Body.String(), `"outfit":"hoodie"`) {
		t.Fatalf("%d %s", kept.Code, kept.Body)
	}
	response := respond(server, newRequest("POST", "/api/agents/coder/duplicate", ""))
	var copied agentResponse
	if err := json.Unmarshal(response.Body.Bytes(), &copied); err != nil || response.Code != 201 || copied.Name != "Coder 2" || copied.Pinned || copied.FullAccess || copied.Look == nil || copied.Look.Outfit != "hoodie" {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	rules, err := store.PermissionRules(t.Context())
	if err != nil || len(rules) != 2 || rules[0].AgentID == rules[1].AgentID || rules[0].Pattern != rules[1].Pattern || rules[0].Effect != rules[1].Effect {
		t.Fatalf("rules=%+v err=%v", rules, err)
	}
	if disabled, err := store.DisabledSkills(t.Context()); err != nil || len(disabled["release"]) != 2 {
		t.Fatalf("disabled=%v err=%v", disabled, err)
	}
	soul := respond(server, newRequest("GET", "/api/agents/"+copied.ID+"/soul", "")).Body.String()
	notes := respond(server, newRequest("GET", "/api/agents/"+copied.ID+"/memory", "")).Body.String()
	if !strings.Contains(soul, "Small functions.") || strings.Contains(notes, "private") {
		t.Fatalf("soul=%s memory=%s", soul, notes)
	}
}

func TestListingChangesOnlyWhatWasSent(t *testing.T) {
	server, _ := newServerWithStore(t)
	arrange := func(body string) (agent agentResponse) {
		t.Helper()
		response := respond(server, newRequest("PATCH", "/api/agents/coder/listing", body))
		if err := json.Unmarshal(response.Body.Bytes(), &agent); err != nil || response.Code != 200 {
			t.Fatalf("%d %s", response.Code, response.Body)
		}
		return agent
	}
	arrange(`{"pinned":true}`)
	arrange(`{"hidden":true}`)
	if agent := arrange(`{"unread":true}`); !agent.Pinned || !agent.Hidden || agent.SeenAt.UnixMilli() != 0 {
		t.Fatalf("agent=%+v", agent)
	}
	if agent := arrange(`{"unread":false,"hidden":false}`); !agent.Pinned || agent.Hidden || time.Since(agent.SeenAt) > time.Minute {
		t.Fatalf("agent=%+v", agent)
	}
	// Editing the agent does not touch the list.
	respond(server, newRequest("PATCH", "/api/agents/coder", `{"role":"Writes code"}`))
	if agent := arrange(`{}`); !agent.Pinned || agent.Role != "Writes code" {
		t.Fatalf("agent=%+v", agent)
	}
	if response := respond(server, newRequest("PATCH", "/api/agents/nobody/listing", `{}`)); response.Code != 404 {
		t.Fatalf("unknown agent: %d", response.Code)
	}
}
