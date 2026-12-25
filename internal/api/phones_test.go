package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

const phoneHost = "mac.tail1.ts.net:8443"

type fakeNetwork struct{ stopped bool }

func (*fakeNetwork) Host(context.Context) (string, error) { return phoneHost, nil }
func (*fakeNetwork) Serve(context.Context, int) error     { return nil }
func (f *fakeNetwork) Stop(context.Context) error         { f.stopped = true; return nil }

func fromPhone(server *Server, method, path, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "https://"+phoneHost+path, strings.NewReader(body))
	request.Header.Set("Origin", "https://"+phoneHost)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	recorder := httptest.NewRecorder()
	server.PhoneHandler().ServeHTTP(recorder, request)
	return recorder
}

func newPairingCode(t *testing.T, server *Server) string {
	t.Helper()
	response := respond(server, newRequest("POST", "/api/phone/code", ""))
	var answer struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &answer); err != nil || response.Code != 201 {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	return answer.Code
}

func newPhoneServer(t *testing.T) (*Server, *http.Cookie) {
	t.Helper()
	server, _ := newServerWithStore(t)
	server.phones.network = &fakeNetwork{}
	if response := respond(server, newRequest("PUT", "/api/phone", `{"enabled":true}`)); response.Code != 200 {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	code := newPairingCode(t, server)
	paired := fromPhone(server, "POST", "/api/pair", `{"code":"`+strings.ToLower(code)+`","name":"My phone"}`)
	if paired.Code != 204 || len(paired.Result().Cookies()) != 1 {
		t.Fatalf("%d %s", paired.Code, paired.Body)
	}
	if again := fromPhone(server, "POST", "/api/pair", `{"code":"`+code+`","name":"Other"}`); again.Code != 403 {
		t.Fatalf("the code worked twice: %d", again.Code)
	}
	return server, paired.Result().Cookies()[0]
}

func TestPhoneReachesOnlyConversationsAndApprovals(t *testing.T) {
	server, cookie := newPhoneServer(t)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie=%+v", cookie)
	}
	for path, status := range map[string]int{
		"GET /api/agents":               200,
		"GET /api/threads":              200,
		"GET /api/approvals":            200,
		"GET /api/settings":             403,
		"PATCH /api/settings":           403,
		"POST /api/permission-rules":    403,
		"POST /api/hooks":               403,
		"PATCH /api/agents/coder":       403,
		"GET /api/agents/coder/soul":    403,
		"POST /api/phone/code":          403,
		"GET /api/actions/export":       403,
		"GET /api/threads/x/browser":    403,
		"GET /auth?token=" + testToken:  403,
		"GET /api/threads/../settings":  307, // Cleaned by the router, and then refused.
		"DELETE /api/threads/x":         403,
		"POST /api/threads/x/rewind":    403,
		"POST /api/connections/x/login": 403,
	} {
		method, target, _ := strings.Cut(path, " ")
		if response := fromPhone(server, method, target, "", cookie); response.Code != status {
			t.Errorf("%s: %d, want %d", path, response.Code, status)
		}
	}
	if response := fromPhone(server, "GET", "/api/agents", ""); response.Code != 401 {
		t.Errorf("without pairing: %d", response.Code)
	}
	if response := fromPhone(server, "POST", "/api/approvals/x/decision", `{"decision":"approved","always":true}`, cookie); response.Code != 403 {
		t.Errorf("permanent rule: %d", response.Code)
	}
	if response := fromPhone(server, "POST", "/api/approvals/x/decision", `{"decision":"approved"}`, cookie); response.Code != 404 {
		t.Errorf("one approval: %d", response.Code)
	}
	// The cookie of a phone is worth nothing on the port of the computer, and neither is another address.
	request := httptest.NewRequest("GET", "http://127.0.0.1:4823/api/agents", nil)
	request.AddCookie(cookie)
	if response := respond(server, request); response.Code != 401 {
		t.Errorf("computer port: %d", response.Code)
	}
	request = httptest.NewRequest("GET", "http://127.0.0.1:4824/api/agents", nil)
	request.AddCookie(cookie)
	recorder := httptest.NewRecorder()
	server.PhoneHandler().ServeHTTP(recorder, request)
	if recorder.Code != 403 {
		t.Errorf("other host: %d", recorder.Code)
	}
}

func TestPairingCodeEndsAfterWrongGuesses(t *testing.T) {
	server, _ := newPhoneServer(t)
	code := newPairingCode(t, server)
	for range maxPairingGuesses {
		if response := fromPhone(server, "POST", "/api/pair", `{"code":"WRONG","name":"x"}`); response.Code != 403 {
			t.Fatalf("wrong code: %d", response.Code)
		}
	}
	if response := fromPhone(server, "POST", "/api/pair", `{"code":"`+code+`","name":"x"}`); response.Code != 403 {
		t.Fatalf("still open after %d guesses: %d", maxPairingGuesses, response.Code)
	}
	code = newPairingCode(t, server)
	server.phones.codeEnds = time.Now().Add(-time.Second)
	if response := fromPhone(server, "POST", "/api/pair", `{"code":"`+code+`","name":"x"}`); response.Code != 403 {
		t.Fatalf("old code: %d", response.Code)
	}
}

func TestRemovedPhoneIsDisconnected(t *testing.T) {
	for name, remove := range map[string]func(t *testing.T, server *Server){
		"removed": func(t *testing.T, server *Server) {
			phones, err := server.store.Phones(t.Context())
			if err != nil || len(phones) != 1 {
				t.Fatalf("phones=%v err=%v", phones, err)
			}
			if response := respond(server, newRequest("DELETE", "/api/phones/"+phones[0].ID, "")); response.Code != 204 {
				t.Fatalf("remove: %d", response.Code)
			}
		},
		"access off": func(t *testing.T, server *Server) {
			if response := respond(server, newRequest("PUT", "/api/phone", `{"enabled":false}`)); response.Code != 200 {
				t.Fatalf("turn off: %d", response.Code)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			server, cookie := newPhoneServer(t)
			web := httptest.NewServer(server.PhoneHandler())
			t.Cleanup(web.Close)
			socket, _, err := websocket.Dial(t.Context(), web.URL+"/api/ws", &websocket.DialOptions{Host: phoneHost, HTTPHeader: http.Header{"Cookie": {cookie.Name + "=" + cookie.Value}, "Origin": {"https://" + phoneHost}}})
			if err != nil {
				t.Fatal(err)
			}
			defer socket.CloseNow()
			command := `{"type":"approval.decision","thread_id":"t","payload":{"approval_id":"x","decision":"approved","always":true}}`
			if err := socket.Write(t.Context(), websocket.MessageText, []byte(command)); err != nil {
				t.Fatal(err)
			}
			if _, reply, err := socket.Read(t.Context()); err != nil || !strings.Contains(string(reply), errPhoneRule.Message) {
				t.Fatalf("reply=%s err=%v", reply, err)
			}
			remove(t, server)
			ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
			defer cancel()
			if _, _, err := socket.Read(ctx); err == nil || ctx.Err() != nil {
				t.Fatalf("still connected: %v", err)
			}
			if response := fromPhone(server, "GET", "/api/agents", "", cookie); response.Code != 401 && response.Code != 403 {
				t.Fatalf("still has access: %d", response.Code)
			}
		})
	}
}
