package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSharingAnAgent(t *testing.T) {
	server, _ := newServerWithStore(t)
	call(t, server, "PUT", "/api/agents/coder/memory", `{"content":"private-memory"}`, 200)
	call(t, server, "PUT", "/api/agents/coder/soul", `{"content":"Use token=abc123 and Flutter."}`, 200)
	response := respond(server, newRequest("GET", "/api/agents/coder/share", ""))
	if body := response.Body.String(); response.Code != 200 || strings.Contains(body, "private-memory") || strings.Contains(body, "permissions") || !strings.Contains(body, `"has_secret":true`) || !strings.Contains(body, "issues/new?") {
		t.Fatalf("%d %s", response.Code, body)
	}
	call(t, server, "PUT", "/api/agents/coder/soul", `{"content":""}`, 200)
	call(t, server, "GET", "/api/agents/coder/share", "", 409)
}

func TestCommunityWithoutInternet(t *testing.T) {
	server, _ := newServerWithStore(t)
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("[]")) }))
	server.communityList = site.URL
	if body := respond(server, newRequest("GET", "/api/community/agents", "")).Body.String(); !strings.Contains(body, `"agents":[]`) {
		t.Fatal(body)
	}
	site.Close()
	call(t, server, "GET", "/api/community/agents", "", 502)
}
