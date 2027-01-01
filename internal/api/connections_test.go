package api

import (
	"fmt"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestConnectionRoutes(t *testing.T) {
	server, store := newServerWithStore(t)
	call(t, server, "POST", "/api/connections", `{"name":"App","url":"http://exemplo.com"}`, 400)
	call(t, server, "POST", "/api/connections", `{"name":"App","url":"http://127.0.0.1:1/mcp"}`, 502)
	connection, err := domain.NewConnection("App", "https://exemplo.com/mcp", false, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateConnection(t.Context(), connection); err != nil {
		t.Fatal(err)
	}
	if got := call(t, server, "GET", "/api/connections/catalog", "", 200)["apps"].([]any); len(got) != 32 {
		t.Fatalf("got %d apps", len(got))
	}
	path := "/api/connections/" + connection.ID
	if got := call(t, server, "PUT", path+"/agents", `{"agent_ids":["coder"]}`, 200); fmt.Sprint(got["agent_ids"]) != "[coder]" {
		t.Fatalf("got %v", got)
	}
	call(t, server, "PUT", path+"/agents", `{"agent_ids":["ninguem"]}`, 404)
	if got := call(t, server, "PUT", path+"/trust", `{"trusts_read_only":true}`, 200); got["trusts_read_only"] != true || fmt.Sprint(got["agent_ids"]) != "[coder]" {
		t.Fatalf("got %v", got)
	}
	call(t, server, "PUT", "/api/connections/ninguem/trust", `{"trusts_read_only":true}`, 404)
	if list := call(t, server, "GET", "/api/connections", "", 200)["connections"].([]any); fmt.Sprint(list[0].(map[string]any)["agent_ids"]) != "[coder]" {
		t.Fatalf("a refused change was applied: %v", list)
	}
	call(t, server, "POST", "/api/connections/login", `{"name":"app","url":"https://exemplo.com"}`, 409)
	call(t, server, "POST", "/api/connections/ninguem/login", `{}`, 404)
	call(t, server, "POST", "/api/connections/login/cancel", "", 204)
	if got := call(t, server, "GET", "/api/connections/login", "", 200); got["in_progress"] != false {
		t.Fatalf("got %v", got)
	}
	call(t, server, "DELETE", path, "", 200)
	call(t, server, "DELETE", path, "", 404)
}
