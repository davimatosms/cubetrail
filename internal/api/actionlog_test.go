package api

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestActionLogIsSearchedAndExportedWithoutSecrets(t *testing.T) {
	server, store := newServerWithStore(t)
	add := func(at time.Time, agent, target string) {
		t.Helper()
		err := store.RecordAction(t.Context(), domain.ActionRecord{At: at, AgentID: agent, AgentName: agent, ThreadID: "gone", Tool: "shell_exec", Title: "Run a command", Target: target, Decision: domain.DecidedByUser, Outcome: domain.ActionDone})
		if err != nil {
			t.Fatal(err)
		}
	}
	add(time.Now().AddDate(0, 0, -91), "coder", "too old")
	for range actionLogPage {
		add(time.Now(), "coder", "npm test")
	}
	add(time.Now(), "devops", "=HYPERLINK(1) --token abc123secret")

	type page struct {
		Actions    []actionResponse `json:"actions"`
		NextBefore int64            `json:"next_before"`
	}
	list := func(query string) (result page) {
		t.Helper()
		response := respond(server, newRequest("GET", "/api/actions"+query, ""))
		if response.Code != 200 || json.Unmarshal(response.Body.Bytes(), &result) != nil {
			t.Fatalf("%s: %d %s", query, response.Code, response.Body)
		}
		return result
	}
	first := list("")
	if len(first.Actions) != actionLogPage || first.NextBefore == 0 || strings.Contains(first.Actions[0].Target, "abc123") {
		t.Fatalf("first page: %d, next=%d, %+v", len(first.Actions), first.NextBefore, first.Actions[0])
	}
	if last := list("?q=NPM"); len(last.Actions) != actionLogPage || last.NextBefore != 0 {
		t.Fatalf("search found %d", len(last.Actions))
	}
	if found := list("?agent_id=devops"); len(found.Actions) != 1 {
		t.Fatalf("filter found %d", len(found.Actions))
	}
	response := respond(server, newRequest("GET", "/api/actions/export?agent_id=devops", ""))
	lines, err := csv.NewReader(response.Body).ReadAll()
	if err != nil || len(lines) != 2 || lines[1][4] != "'=HYPERLINK(1) --token [hidden]" {
		t.Fatalf("lines=%q err=%v", lines, err)
	}
	if all, err := csv.NewReader(respond(server, newRequest("GET", "/api/actions/export", "")).Body).ReadAll(); err != nil || len(all) != actionLogPage+2 {
		t.Fatalf("exported %d lines, err=%v", len(all), err)
	}
}
