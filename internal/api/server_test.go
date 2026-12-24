package api

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const testToken = "token-de-teste"

func newTestServer(options Options) *Server {
	options.Logger = slog.New(slog.DiscardHandler)
	options.SessionToken = testToken
	if options.Hub == nil {
		options.Hub = events.NewHub()
	}
	if options.Background == nil {
		options.Background = tools.NewBackgroundCommands(func(string) {})
	}
	return NewServer(options)
}

func newRequest(method, path, body string) *http.Request {
	request := httptest.NewRequest(method, "http://127.0.0.1:4823"+path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+testToken)
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	return request
}

func respond(server *Server, request *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, request)
	return recorder
}

func TestOnlyTheOwnInterfaceIsAccepted(t *testing.T) {
	server := newTestServer(Options{DevOrigin: "http://localhost:5173"})
	cases := map[string]struct {
		change func(*http.Request)
		want   int
	}{
		"own interface":        {func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:4823") }, 404},
		"development server":   {func(r *http.Request) { r.Header.Set("Origin", "http://localhost:5173") }, 404},
		"DNS rebinding":        {func(r *http.Request) { r.Host = "evil.example:4823" }, 403},
		"foreign site":         {func(r *http.Request) { r.Header.Set("Origin", "https://evil.example") }, 403},
		"other local app":      {func(r *http.Request) { r.Header.Set("Origin", "http://127.0.0.1:3000") }, 403},
		"sandboxed frame":      {func(r *http.Request) { r.Header.Set("Origin", "null") }, 403},
		"no session":           {func(r *http.Request) { r.Header.Del("Authorization") }, 401},
		"wrong session":        {func(r *http.Request) { r.Header.Set("Authorization", "Bearer x") }, 401},
		"empty bearer session": {func(r *http.Request) { r.Header.Set("Authorization", "Bearer ") }, 401},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			request := newRequest("GET", "/api/unknown", "")
			tc.change(request)
			if got := respond(server, request).Code; got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestStartupAddressOpensASession(t *testing.T) {
	server := newTestServer(Options{})
	login := newRequest("GET", "/auth?token="+testToken, "")
	login.Header.Del("Authorization")
	response := respond(server, login)
	cookies := response.Result().Cookies()
	if response.Code != http.StatusSeeOther || len(cookies) != 1 || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteStrictMode {
		t.Fatalf("code=%d cookies=%v", response.Code, cookies)
	}

	withCookie := newRequest("GET", "/api/unknown", "")
	withCookie.Header.Del("Authorization")
	withCookie.AddCookie(cookies[0])
	if got := respond(server, withCookie).Code; got != http.StatusNotFound {
		t.Fatalf("cookie refused: %d", got)
	}
	if got := respond(server, newRequest("GET", "/auth?token=errado", "")).Code; got != http.StatusUnauthorized {
		t.Fatalf("wrong token accepted: %d", got)
	}
}

func TestReadJSONRefusesBadBodies(t *testing.T) {
	server := newTestServer(Options{})
	server.handle("POST /api/echo", func(w http.ResponseWriter, r *http.Request) error {
		var body struct{ Name string }
		return readJSON(w, r, &body)
	})
	cases := map[string]struct {
		body, contentType string
		want              int
	}{
		"valid":         {`{"name":"x"}`, "application/json; charset=utf-8", 200},
		"form":          {`name=x`, "application/x-www-form-urlencoded", 415},
		"unknown field": {`{"nome":"x"}`, "application/json", 400},
		"two objects":   {`{} {}`, "application/json", 400},
		"too large":     {`{"name":"` + strings.Repeat("a", maxBodyBytes) + `"}`, "application/json", 413},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			request := newRequest("POST", "/api/echo", tc.body)
			request.Header.Set("Content-Type", tc.contentType)
			if response := respond(server, request); response.Code != tc.want {
				t.Fatalf("got %d, want %d: %s", response.Code, tc.want, response.Body)
			}
		})
	}
}

func TestPanicAndInternalErrorsHideDetails(t *testing.T) {
	server := newTestServer(Options{})
	server.handle("GET /api/panic", func(http.ResponseWriter, *http.Request) error { panic("detalhe interno") })
	response := respond(server, newRequest("GET", "/api/panic", ""))
	if response.Code != http.StatusInternalServerError || strings.Contains(response.Body.String(), "detalhe interno") {
		t.Fatalf("code=%d body=%s", response.Code, response.Body)
	}
}
