package api

import "testing"

func TestLocalAppNeedsConfirmation(t *testing.T) {
	server, _ := newServerWithStore(t)
	call(t, server, "POST", "/api/connections/local", `{"name":"x","command":"true"}`, 400)
	call(t, server, "POST", "/api/connections/local", `{"name":"x","command":" ","confirmed":true}`, 400)
}
