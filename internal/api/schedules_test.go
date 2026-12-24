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
