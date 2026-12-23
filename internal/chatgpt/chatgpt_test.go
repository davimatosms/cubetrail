package chatgpt

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/oauth"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

type mapVault struct {
	mu      sync.Mutex
	secrets map[string]string
}

func (v *mapVault) Get(name string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if secret, found := v.secrets[name]; found {
		return secret, nil
	}
	return "", secrets.ErrNotFound
}

func (v *mapVault) Set(name, secret string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.secrets[name] = secret
	return nil
}

// fakeOpenAI plays the login server, the API and the browser of the user.
type fakeOpenAI struct {
	*httptest.Server
	key    *rsa.PrivateKey // The published one.
	signer *rsa.PrivateKey

	subject, scope, badNonce, denied, refreshError string
	expiresIn                                      int
	apiStatus                                      int
	revokeStatus                                   int
	renewals                                       atomic.Int32
	lastQuery                                      url.Values
}

// newKey is slow with the race detector, so most tests share one.
var newKey = sync.OnceValue(generateKey)

func generateKey() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
}

func newFixture(t *testing.T) (*fakeOpenAI, *Client, *mapVault) {
	t.Helper()
	key := newKey()
	fake := &fakeOpenAI{signer: key, key: key, subject: "pessoa", scope: scopes, expiresIn: 3600, apiStatus: 200, revokeStatus: 200}
	fake.Server = httptest.NewServer(http.HandlerFunc(fake.serve))
	vault := &mapVault{secrets: map[string]string{}}
	client := NewClient(vault, fake.browse)
	client.endpoints = endpoints{issuer: "emissor", authorize: "http://login/authorize", token: fake.URL + "/token", revoke: fake.URL + "/revoke", keys: fake.URL + "/keys", api: fake.URL + "/v1"}
	t.Cleanup(func() { client.Close(); fake.Close() })
	return fake, client, vault
}

// browse signs in at once, like a user who accepts everything.
func (f *fakeOpenAI) browse(_ context.Context, address string) error {
	parsed, err := url.Parse(address)
	if err != nil {
		return err
	}
	f.lastQuery = parsed.Query()
	answer := url.Values{"state": {f.lastQuery.Get("state")}, "code": {"codigo"}}
	if f.lastQuery.Get("client_id") == registrationClientID {
		answer.Set("client_id", "oaiapp_1")
	}
	if f.denied != "" {
		answer.Set("error", f.denied)
	}
	callback := f.lastQuery.Get("redirect_uri")
	go func() {
		// Another page trying to interfere must not end the attempt.
		for _, query := range []string{"state=errado&code=x", answer.Encode()} {
			if response, err := http.Get(callback + "?" + query); err == nil {
				response.Body.Close()
			}
		}
	}()
	return nil
}

func (f *fakeOpenAI) serve(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	encode := base64.RawURLEncoding.EncodeToString
	switch r.URL.Path {
	case "/keys":
		fmt.Fprintf(w, `{"keys":[{"kty":"RSA","kid":"k","n":%q,"e":%q}]}`, encode(f.key.N.Bytes()), encode(big.NewInt(int64(f.key.E)).Bytes()))
	case "/token":
		if r.Form.Get("grant_type") == "refresh_token" {
			number := f.renewals.Add(1)
			if f.refreshError != "" {
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintf(w, `{"error":%q}`, f.refreshError)
				return
			}
			fmt.Fprintf(w, `{"access_token":"acesso-r%d","refresh_token":"renova-r%d","expires_in":3600}`, number, number)
			return
		}
		digest := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
		if encode(digest[:]) != f.lastQuery.Get("code_challenge") || r.Form.Get("client_id") != "oaiapp_1" || r.Form.Get("redirect_uri") != f.lastQuery.Get("redirect_uri") {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error":"invalid_grant"}`)
			return
		}
		claims, _ := json.Marshal(map[string]any{"iss": "emissor", "aud": []string{"oaiapp_1"}, "sub": f.subject, "email": "a@exemplo.com",
			"exp": time.Now().Add(time.Hour).Unix(), "nonce": f.lastQuery.Get("nonce") + f.badNonce})
		signed := encode([]byte(`{"alg":"RS256","kid":"k"}`)) + "." + encode(claims)
		sum := sha256.Sum256([]byte(signed))
		signature, _ := rsa.SignPKCS1v15(rand.Reader, f.signer, crypto.SHA256, sum[:])
		_ = json.NewEncoder(w).Encode(map[string]any{"access_token": "acesso-1", "refresh_token": "renova-1", "expires_in": f.expiresIn, "scope": f.scope, "id_token": signed + "." + encode(signature)})
	case "/revoke":
		w.WriteHeader(f.revokeStatus)
	case "/v1/models":
		w.WriteHeader(f.apiStatus)
		fmt.Fprint(w, `{"models":[{"slug":"m1","display_name":"M 1","visibility":"list"},{"slug":"m2","visibility":"hide"}]}`)
	case "/v1/responses":
		fmt.Fprintf(w, "data: {\"type\":\"response.output_text.delta\",\"delta\":%q}\n\ndata: {\"type\":\"response.completed\"}\n\n", r.Header.Get("Authorization"))
	}
}

// signIn waits for the login in the background to end.
func signIn(t *testing.T, client *Client, otherAccount bool) Status {
	t.Helper()
	if err := client.StartLogin(otherAccount); err != nil {
		t.Fatal(err)
	}
	for signingIn := true; signingIn; time.Sleep(time.Millisecond) {
		signingIn, _ = client.signIn.Status()
	}
	status, err := client.Status()
	if err != nil {
		t.Fatal(err)
	}
	return status
}

func TestLoginUsesThePlanAndKeepsTheAccessTokenOutOfTheVault(t *testing.T) {
	fake, client, vault := newFixture(t)
	if status := signIn(t, client, false); !status.SignedIn || !status.PlanAllowed || status.LoginError != "" || status.Email != "a@exemplo.com" {
		t.Fatalf("got %+v", status)
	}
	if fake.lastQuery.Get("agent_name_hint") != "CubeTrail" || !strings.HasPrefix(fake.lastQuery.Get("redirect_uri"), "http://127.0.0.1:") {
		t.Fatalf("got %v", fake.lastQuery)
	}
	if saved := vault.secrets[secretName]; strings.Contains(saved, "acesso-1") || !strings.Contains(saved, "renova-1") {
		t.Fatalf("vault has %s", saved)
	}
	response, err := client.Stream(t.Context(), llm.Request{Model: "m1"}, func(string) {})
	if err != nil || response.Text != "Bearer acesso-1" {
		t.Fatalf("got %+v, %v", response, err)
	}
	models, err := client.Models(t.Context())
	if err != nil || fmt.Sprint(models) != "[{m1 M 1}]" {
		t.Fatalf("got %v, %v", models, err)
	}
	host := fake.lastQuery.Get("ext_agent_host_id")
	signIn(t, client, false)
	if fake.lastQuery.Get("client_id") != "oaiapp_1" || fake.lastQuery.Has("agent_name_hint") || fake.lastQuery.Get("ext_agent_host_id") != host {
		t.Fatalf("returning sign-in sent %v", fake.lastQuery)
	}
}

func TestLoginRefusals(t *testing.T) {
	for name, change := range map[string]func(*fakeOpenAI){
		"denied":      func(f *fakeOpenAI) { f.denied = "access_denied" },
		"wrong nonce": func(f *fakeOpenAI) { f.badNonce = "x" },
		"wrong key":   func(f *fakeOpenAI) { f.signer = generateKey() },
	} {
		fake, client, _ := newFixture(t)
		change(fake)
		if status := signIn(t, client, false); status.SignedIn || status.LoginError == "" {
			t.Errorf("%s: got %+v", name, status)
		}
	}
	fake, client, _ := newFixture(t)
	signIn(t, client, false)
	fake.subject = "outra pessoa"
	if status := signIn(t, client, false); status.LoginError == "" {
		t.Error("another account replaced the saved one")
	}
	if status := signIn(t, client, true); status.LoginError != "" {
		t.Errorf("got %+v", status)
	}
}

func TestPlanNotAllowed(t *testing.T) {
	fake, client, _ := newFixture(t)
	fake.scope = "openid email"
	if status := signIn(t, client, false); !status.SignedIn || status.PlanAllowed {
		t.Fatalf("got %+v", status)
	}
	if _, err := client.Models(t.Context()); !errors.Is(err, ErrPlanDisabled) {
		t.Fatalf("got %v", err)
	}
	signIn(t, client, false)
	if fake.lastQuery.Get("prompt") != "consent" {
		t.Fatal("did not ask for the permission again")
	}
}

func TestRenewal(t *testing.T) {
	fake, client, vault := newFixture(t)
	fake.expiresIn = 1
	signIn(t, client, false)
	var group sync.WaitGroup
	for range 5 {
		group.Go(func() {
			if token, err := client.access(t.Context()); err != nil || token != "acesso-r1" {
				t.Errorf("got %s, %v", token, err)
			}
		})
	}
	group.Wait()
	if fake.renewals.Load() != 1 || !strings.Contains(vault.secrets[secretName], "renova-r1") {
		t.Fatalf("renewed %d times", fake.renewals.Load())
	}
	fake.apiStatus = http.StatusUnauthorized
	if _, err := client.Models(t.Context()); err == nil {
		t.Fatal("want an error")
	}
	fake.refreshError = "temporarily_unavailable"
	if _, err := client.access(t.Context()); err == nil || errors.Is(err, ErrSignedOut) {
		t.Fatalf("got %v", err)
	}
	fake.refreshError = "invalid_grant"
	if _, err := client.access(t.Context()); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("got %v", err)
	}
	if status, _ := client.Status(); status.SignedIn {
		t.Fatal("kept an account that no longer works")
	}
}

func TestSignOutAndClose(t *testing.T) {
	fake, client, vault := newFixture(t)
	signIn(t, client, false)
	fake.revokeStatus = http.StatusInternalServerError
	if revoked, err := client.SignOut(t.Context()); err != nil || revoked {
		t.Fatalf("got %v, %v", revoked, err)
	}
	if saved := vault.secrets[secretName]; strings.Contains(saved, "renova") || !strings.Contains(saved, "oaiapp_1") {
		t.Fatalf("vault has %s", saved)
	}
	client.openBrowser = func(context.Context, string) error { return nil } // The user never answers.
	if err := client.StartLogin(false); err != nil {
		t.Fatal(err)
	}
	if err := client.StartLogin(false); !errors.Is(err, oauth.ErrLoginInProgress) {
		t.Fatalf("got %v", err)
	}
	client.Close()
	if status, _ := client.Status(); status.SigningIn || status.LoginError != "" {
		t.Fatalf("got %+v", status)
	}
}
