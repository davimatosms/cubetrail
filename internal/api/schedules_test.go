package api

import "testing"

func TestScheduleRoutes(t *testing.T) {
	server, _ := newServerWithStore(t)
	call(t, server, "POST", "/api/schedules", `{"agent_id":"ninguem","title":"T","prompt":"p","cron":"0 9 * * *","timezone":"UTC","enabled":true}`, 404)
	call(t, server, "POST", "/api/schedules", `{"agent_id":"coder","title":"T","prompt":"p","cron":"x","timezone":"UTC","enabled":true}`, 400)
	if threads := call(t, server, "GET", "/api/threads", "", 200)["threads"].([]any); len(threads) != 0 {
		t.Fatalf("a refused task left threads: %v", threads)
	}
	created := call(t, server, "POST", "/api/schedules", `{"agent_id":"coder","title":"Revisar","prompt":"Revise","cron":"0 9 * * 1-5","timezone":"America/Sao_Paulo","enabled":true}`, 201)
	if created["next_run_at"] == nil || created["agent_id"] != "coder" {
		t.Fatalf("got %v", created)
	}
	path := "/api/schedules/" + created["id"].(string)
	paused := call(t, server, "PUT", path, `{"title":"Revisar","prompt":"Revise","cron":"0 9 * * 1-5","timezone":"America/Sao_Paulo","enabled":false}`, 200)
	if paused["next_run_at"] != nil || call(t, server, "GET", path, "", 200)["next_run_at"] != nil {
		t.Fatalf("got %v", paused)
	}
	if list := call(t, server, "GET", "/api/schedules", "", 200)["schedules"].([]any); len(list) != 1 {
		t.Fatalf("got %v", list)
	}
	if runs := call(t, server, "GET", path+"/runs", "", 200)["runs"].([]any); len(runs) != 0 {
		t.Fatalf("got %v", runs)
	}
	call(t, server, "POST", "/api/schedules/none/run", "", 404)
	call(t, server, "DELETE", path, "", 204)
	call(t, server, "GET", path, "", 404)
	call(t, server, "GET", "/api/threads/"+created["thread_id"].(string), "", 200)
}

func TestScheduleWithTrigger(t *testing.T) {
	server, _ := newServerWithStore(t)
	body := func(trigger string) string {
		return `"title":"Watch","prompt":"Look","cron":"*/10 * * * *","timezone":"UTC","enabled":true,"trigger":` + trigger + `}`
	}
	for _, refused := range []string{`{"kind":"other"}`, `{"kind":"app"}`, `{"kind":"app","connection_id":"none","tool":"list","arguments":{}}`, `{"kind":"app","connection_id":"x","tool":"list","arguments":[]}`} {
		call(t, server, "POST", "/api/schedules", `{"agent_id":"coder",`+body(refused), 400)
	}
	created := call(t, server, "POST", "/api/schedules", `{"agent_id":"coder",`+body(`{"kind":"project"}`), 201)
	if trigger, _ := created["trigger"].(map[string]any); trigger["kind"] != "project" {
		t.Fatalf("got %v", created)
	}
	if plain := call(t, server, "PUT", "/api/schedules/"+created["id"].(string), "{"+body("null"), 200); plain["trigger"] != nil {
		t.Fatalf("got %v", plain)
	}
}

func TestMainAgentStaysReadOnly(t *testing.T) {
	server, _ := newServerWithStore(t)
	fields := `"title":"Ideas","prompt":"Look","cron":"0 9 * * *","timezone":"UTC","enabled":true`
	call(t, server, "POST", "/api/schedules", `{"agent_id":"coder","suggest_tokens":5,`+fields+`}`, 400)
	created := call(t, server, "POST", "/api/schedules", `{"agent_id":"coder","suggest_tokens":5000,`+fields+`}`, 201)
	call(t, server, "POST", "/api/schedules", `{"agent_id":"devops","suggest_tokens":5000,`+fields+`}`, 409)
	path := "/api/schedules/" + created["id"].(string)
	call(t, server, "PUT", path, `{`+fields+`}`, 400)
	if saved := call(t, server, "PUT", path, `{"suggest_tokens":9000,`+fields+`}`, 200); saved["suggest_tokens"] != 9000.0 {
		t.Fatalf("got %v", saved)
	}
}
