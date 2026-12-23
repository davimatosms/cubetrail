package apps

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// loginApp is an app with its own login server. Each refresh token works only once.
type loginApp struct {
	*httptest.Server
	mu           sync.Mutex
	registers    bool
	acceptsProbe bool
	lifetime     int
	generation   int
	challenge    string
	revoked      []string
	basicClients []string
}

func newLoginApp(t *testing.T, registers bool) *loginApp {
	t.Helper()
	app := &loginApp{registers: registers, lifetime: 3600}
	server := mcp.NewServer(&mcp.Implementation{Name: "app", Version: "1"}, nil)
	server.AddTool(&mcp.Tool{Name: "read", InputSchema: json.RawMessage(`{"type":"object"}`)}, func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "ok"}}}, nil
	})
	protected := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil)
	mux := http.NewServeMux()
	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if app.acceptsProbe && r.Header.Get("Authorization") == "" {
			answerJSON(w, 200, map[string]any{"jsonrpc": "2.0", "id": 1, "result": map[string]any{}})
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+app.current("access") {
			w.Header().Set("WWW-Authenticate", `Bearer resource_metadata="`+app.URL+`/.well-known/oauth-protected-resource/mcp"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		protected.ServeHTTP(w, r)
	})
	mux.HandleFunc("GET /.well-known/oauth-protected-resource/mcp", func(w http.ResponseWriter, _ *http.Request) {
		answerJSON(w, 200, map[string]any{"resource": app.URL + "/mcp", "authorization_servers": []string{app.URL}})
	})
	mux.HandleFunc("GET /.well-known/oauth-authorization-server", func(w http.ResponseWriter, _ *http.Request) {
		metadata := map[string]any{
			"issuer": app.URL, "authorization_endpoint": app.URL + "/authorize", "token_endpoint": app.URL + "/token", "revocation_endpoint": app.URL + "/revoke",
			"response_types_supported": []string{"code"}, "code_challenge_methods_supported": []string{"S256"},
			"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "none"}, "authorization_response_iss_parameter_supported": true,
		}
		if registers {
			metadata["registration_endpoint"] = app.URL + "/register"
		}
		answerJSON(w, 200, metadata)
	})
	mux.HandleFunc("POST /register", func(w http.ResponseWriter, r *http.Request) {
		var request map[string]any
		_ = json.NewDecoder(r.Body).Decode(&request)
		request["client_id"] = "registrado"
		answerJSON(w, 201, request)
	})
	mux.HandleFunc("POST /token", app.exchange)
	mux.HandleFunc("POST /revoke", func(_ http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		defer app.mu.Unlock()
		app.revoked = append(app.revoked, r.FormValue("token"))
	})
	app.Server = httptest.NewServer(mux)
	t.Cleanup(app.Close)
	return app
}

func answerJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (a *loginApp) current(kind string) string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return fmt.Sprintf("%s-%d", kind, a.generation)
}

func (a *loginApp) exchange(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	digest := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	validCode := r.FormValue("code") == "codigo" && base64.RawURLEncoding.EncodeToString(digest[:]) == a.challenge
	validRefresh := r.FormValue("grant_type") == "refresh_token" && r.FormValue("refresh_token") == fmt.Sprintf("refresh-%d", a.generation)
	if (!validCode && !validRefresh) || r.FormValue("resource") != a.URL+"/mcp" {
		answerJSON(w, 400, map[string]string{"error": "invalid_grant"})
		return
	}
	if id, secret, found := r.BasicAuth(); found {
		a.basicClients = append(a.basicClients, id+":"+secret)
	}
	a.generation++
	answerJSON(w, 200, map[string]any{"access_token": fmt.Sprintf("access-%d", a.generation), "refresh_token": fmt.Sprintf("refresh-%d", a.generation), "token_type": "Bearer", "expires_in": a.lifetime})
}

// browser plays the user. change alters what comes back to CubeTrail.
func (a *loginApp) browser(t *testing.T, change func(url.Values)) func(context.Context, string) error {
	return func(_ context.Context, address string) error {
		page, err := url.Parse(address)
		if err != nil {
			return err
		}
		query := page.Query()
		redirect := query.Get("redirect_uri")
		if !strings.HasPrefix(redirect, "http://127.0.0.1:") || query.Get("code_challenge_method") != "S256" {
			t.Errorf("unsafe request: %s", address)
		}
		a.mu.Lock()
		a.challenge = query.Get("code_challenge")
		a.mu.Unlock()
		answer := url.Values{"code": {"codigo"}, "state": {query.Get("state")}, "iss": {a.URL}}
		change(answer)
		response, err := http.Get(redirect + "?" + answer.Encode())
		if err == nil {
			response.Body.Close()
		}
		return err
	}
}

func waitLogin(t *testing.T, manager *Manager) LoginStatus {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(5 * time.Millisecond) {
		if status := manager.LoginStatus(); !status.InProgress {
			return status
		}
	}
	t.Fatal("the login did not end")
	return LoginStatus{}
}

func TestLoginRenewsAndRevokes(t *testing.T) {
	for _, client := range []OAuthClient{{}, {ID: "meu app", Secret: "s&gredo"}} {
		manager, vault := newManager(t)
		app := newLoginApp(t, client.ID == "")
		manager.openBrowser = app.browser(t, func(url.Values) {})
		if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, client); err != nil {
			t.Fatal(err)
		}
		status := waitLogin(t, manager)
		if status.Error != "" || status.ConnectionID == "" {
			t.Fatalf("got %+v", status)
		}
		saved := vault[vaultName(status.ConnectionID)]
		if !strings.Contains(saved, "refresh-1") || strings.Contains(saved, "access-1") {
			t.Fatalf("the vault has %s", saved)
		}
		// The first use renews, and the second one reuses the access kept in memory.
		for range 2 {
			if connection, err := manager.Refresh(t.Context(), status.ConnectionID); err != nil || len(connection.Tools) != 1 {
				t.Fatalf("got %+v, %v", connection, err)
			}
		}
		if got := app.current("refresh"); got != "refresh-2" || !strings.Contains(vault[vaultName(status.ConnectionID)], got) {
			t.Fatalf("got %s, vault %v", got, vault)
		}
		if client.ID != "" {
			want := url.QueryEscape(client.ID) + ":" + url.QueryEscape(client.Secret)
			if len(app.basicClients) != 2 || app.basicClients[1] != want {
				t.Fatalf("got %v", app.basicClients)
			}
		}
		if revoked, err := manager.Disconnect(t.Context(), status.ConnectionID); err != nil || !revoked || len(vault) != 0 {
			t.Fatalf("got %v, %v, vault %v", revoked, err, vault)
		}
		if fmt.Sprint(app.revoked) != "[refresh-2]" {
			t.Fatalf("revoked %v", app.revoked)
		}
	}
}

func TestExpiredLoginAsksToSignInAgain(t *testing.T) {
	manager, _ := newManager(t)
	app := newLoginApp(t, true)
	manager.openBrowser = app.browser(t, func(url.Values) {})
	if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	id := waitLogin(t, manager).ConnectionID
	app.mu.Lock()
	app.generation = 50 // The server forgot the session.
	app.mu.Unlock()
	for range 2 {
		if _, err := manager.Refresh(t.Context(), id); err == nil || !strings.Contains(err.Error(), "entre de novo") {
			t.Fatalf("got %v", err)
		}
	}
	if err := manager.StartLoginAgain(t.Context(), id, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	if status := waitLogin(t, manager); status.Error != "" || status.ConnectionID != id {
		t.Fatalf("got %+v", status)
	}
	if _, err := manager.Refresh(t.Context(), id); err != nil {
		t.Fatal(err)
	}
}

func TestLoginRefusals(t *testing.T) {
	for name, test := range map[string]struct {
		registers bool
		change    func(url.Values)
		want      string
	}{
		"another server":   {true, func(answer url.Values) { answer.Set("iss", "https://outro.com") }, "issuer"},
		"user said no":     {true, func(answer url.Values) { answer.Set("error", "access_denied") }, "access_denied"},
		"wrong code":       {true, func(answer url.Values) { answer.Set("code", "x") }, "invalid_grant"},
		"needs own client": {false, func(url.Values) {}, "Client ID"},
	} {
		t.Run(name, func(t *testing.T) {
			manager, vault := newManager(t)
			app := newLoginApp(t, test.registers)
			manager.openBrowser = app.browser(t, test.change)
			if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
				t.Fatal(err)
			}
			status := waitLogin(t, manager)
			connections, _ := manager.store.Connections(t.Context())
			if !strings.Contains(status.Error, test.want) || status.ConnectionID != "" || len(vault) != 0 || len(connections) != 0 {
				t.Fatalf("got %+v, vault %v, %d connections", status, vault, len(connections))
			}
		})
	}
}

func TestWrongStateIsIgnored(t *testing.T) {
	manager, _ := newManager(t)
	app := newLoginApp(t, true)
	opened := make(chan struct{})
	open := app.browser(t, func(answer url.Values) { answer.Set("state", "forjado") })
	manager.openBrowser = func(ctx context.Context, address string) error {
		defer close(opened)
		return open(ctx, address)
	}
	if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	<-opened
	if !manager.LoginStatus().InProgress {
		t.Fatal("a forged answer ended the login")
	}
	manager.CancelLogin()
	if status := waitLogin(t, manager); status.ConnectionID != "" || app.current("access") != "access-0" {
		t.Fatalf("got %+v", status)
	}
}

func TestLoginServerMustUseHTTPS(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "http://127.0.0.1:1/x", nil)
	if _, err := (&loginTransport{}).RoundTrip(request); err == nil || !strings.Contains(err.Error(), "https") {
		t.Fatalf("got %v", err)
	}
}

func TestAppWithoutLoginServerConnectsWithoutAccess(t *testing.T) {
	manager, _ := newManager(t)
	server := mcp.NewServer(&mcp.Implementation{Name: "app", Version: "1"}, nil)
	app := httptest.NewServer(mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return server }, nil))
	defer app.Close()
	manager.openBrowser = func(context.Context, string) error { return errors.New("the browser should not open") }
	if err := manager.StartLogin(t.Context(), "App", app.URL, false, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	if status := waitLogin(t, manager); status.Error != "" || status.ConnectionID == "" {
		t.Fatalf("got %+v", status)
	}
}

func TestLoginWhenTheAppAcceptsTheFirstMessage(t *testing.T) {
	manager, vault := newManager(t)
	app := newLoginApp(t, true)
	app.acceptsProbe = true
	manager.openBrowser = app.browser(t, func(url.Values) {})
	if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	if status := waitLogin(t, manager); status.Error != "" || !strings.Contains(vault[vaultName(status.ConnectionID)], "refresh-1") {
		t.Fatalf("got %+v", status)
	}
}
