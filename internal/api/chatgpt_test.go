package api

import "testing"

func TestChatGPTSignedOut(t *testing.T) {
	server, _ := newServerWithStore(t)
	call(t, server, "GET", "/api/chatgpt", "", 200)
	call(t, server, "GET", "/api/chatgpt/models", "", 409)
	call(t, server, "POST", "/api/chatgpt/login", `{"outra":true}`, 400)
	call(t, server, "POST", "/api/chatgpt/logout", `{}`, 200)
}
