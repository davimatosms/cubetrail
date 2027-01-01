package apps

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// codeApp makes the fake app answer like GitHub: refusals come with status 200.
func codeApp(t *testing.T, manager *Manager, answers ...string) *loginApp {
	t.Helper()
	app := newLoginApp(t, false)
	mux := http.NewServeMux()
	mux.Handle("/", app.Config.Handler)
	mux.HandleFunc("POST /device", func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("client_id") != "cubetrail" || r.FormValue("scope") != "offline_access" {
			t.Errorf("got %v", r.Form)
		}
		answerJSON(w, 200, map[string]any{"device_code": "secreto", "user_code": "WDJB-MJHT", "verification_uri": "https://exemplo.com/device", "interval": 1})
	})
	mux.HandleFunc("POST /code-token", func(w http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		defer app.mu.Unlock()
		renews := r.FormValue("refresh_token") == fmt.Sprintf("refresh-%d", app.generation)
		if r.FormValue("client_id") != "cubetrail" || r.Form.Has("client_secret") || r.Form.Has("resource") {
			t.Errorf("got %v", r.Form)
		}
		if r.FormValue("grant_type") == "refresh_token" && !renews {
			answerJSON(w, 200, map[string]string{"error": "bad_refresh_token"})
			return
		}
		if !renews && r.FormValue("device_code") != "secreto" {
			t.Errorf("got %v", r.Form)
		}
		if !renews && len(answers) > 0 {
			code := answers[0]
			answers = answers[1:]
			if code == "offline" {
				panic(http.ErrAbortHandler)
			}
			answerJSON(w, 200, map[string]string{"error": code})
			return
		}
		app.generation++
		answerJSON(w, 200, map[string]any{"access_token": fmt.Sprintf("access-%d", app.generation), "refresh_token": fmt.Sprintf("refresh-%d", app.generation), "expires_in": 28800})
	})
	app.Config.Handler = mux
	manager.pollUnit = time.Millisecond
	manager.codeServers = map[string]codeServer{app.URL + "/mcp": {clientID: "cubetrail", codeURL: app.URL + "/device", tokenURL: app.URL + "/code-token"}}
	return app
}

func TestLoginWithCodeRenewsAndExpires(t *testing.T) {
	manager, vault := newManager(t)
	app := codeApp(t, manager, "authorization_pending", "slow_down", "offline", "authorization_pending")
	if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	status := waitLogin(t, manager)
	if status.Error != "" || status.ConnectionID == "" || status.Code != nil {
		t.Fatalf("got %+v", status)
	}
	if saved := vault[vaultName(status.ConnectionID)]; !strings.Contains(saved, "refresh-1") || strings.Contains(saved, "access-1") {
		t.Fatalf("the vault has %s", saved)
	}
	if _, err := manager.Refresh(t.Context(), status.ConnectionID); err != nil || app.current("refresh") != "refresh-2" {
		t.Fatalf("got %v, %s", err, app.current("refresh"))
	}
	app.mu.Lock()
	app.generation = 50 // The user removed CubeTrail on the page of the app.
	app.mu.Unlock()
	manager.forgetAccess(status.ConnectionID, "access-2")
	if _, err := manager.Refresh(t.Context(), status.ConnectionID); err == nil || !strings.Contains(err.Error(), "sign in again") {
		t.Fatalf("got %v", err)
	}
}

func TestLoginWithCodeShowsTheCodeUntilCanceled(t *testing.T) {
	manager, vault := newManager(t)
	app := codeApp(t, manager)
	manager.pollUnit = time.Hour
	if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); manager.LoginStatus().Code == nil; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("no code")
		}
	}
	if status := manager.LoginStatus(); *status.Code != (LoginCode{Text: "WDJB-MJHT", URL: "https://exemplo.com/device"}) || status.Name != "App" {
		t.Fatalf("got %+v", status)
	}
	manager.CancelLogin()
	if status := waitLogin(t, manager); status.Error != "" || status.Code != nil || len(vault) != 0 {
		t.Fatalf("got %+v", status)
	}
}

func TestLoginWithCodeRefusals(t *testing.T) {
	for code, want := range map[string]string{"access_denied": "did not approve", "expired_token": "code expired", "device_flow_disabled": "device_flow_disabled"} {
		manager, vault := newManager(t)
		app := codeApp(t, manager, code)
		if err := manager.StartLogin(t.Context(), "App", app.URL+"/mcp", false, OAuthClient{}); err != nil {
			t.Fatal(err)
		}
		if status := waitLogin(t, manager); !strings.Contains(status.Error, want) || status.ConnectionID != "" || len(vault) != 0 {
			t.Errorf("%s: got %+v", code, status)
		}
	}
}

func TestPastedTokenKeepsWorkingWhereACodeIsOffered(t *testing.T) {
	manager, vault := newManager(t)
	app := codeApp(t, manager)
	app.mu.Lock()
	app.generation = 1
	app.mu.Unlock()
	connection, err := manager.Connect(t.Context(), "App", app.URL+"/mcp", "access-1", false)
	if err != nil {
		t.Fatal(err)
	}
	manager.forgetAccess(connection.ID, "access-1")
	if _, err := manager.Refresh(t.Context(), connection.ID); err != nil || !strings.Contains(vault[vaultName(connection.ID)], "access-1") {
		t.Fatalf("got %v", err)
	}
}
