package api

import "testing"

func TestBrowserRoutesWithoutAPage(t *testing.T) {
	server, _ := newServerWithStore(t)
	if got := call(t, server, "GET", "/api/threads/t1/browser", "", 200); got["url"] != "" {
		t.Fatalf("got %v", got)
	}
	call(t, server, "POST", "/api/threads/t1/browser/show", "", 404)
	call(t, server, "DELETE", "/api/threads/t1/browser", "", 204)
}
