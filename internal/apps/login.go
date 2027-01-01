package apps

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/oauth"
)

const (
	callbackPath     = "/callback"
	maxMetadataBytes = 1 << 20
	// probe is refused by most apps that need a login, and the refusal says where to sign in.
	probe = `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"CubeTrail","version":"1"}}}`
)

var errNeedsClient = errors.New("this app does not register CubeTrail by itself: create an OAuth app in it and enter the Client ID")

// OAuthClient is the registration that some apps require the user to create. Optional.
type OAuthClient struct{ ID, Secret string }

// LoginStatus says what happened to the last sign-in.
type LoginStatus struct {
	InProgress   bool   `json:"in_progress"`
	Error        string `json:"error,omitempty"`
	ConnectionID string `json:"connection_id,omitempty"` // Set after a successful sign-in.
	// Name and Code are set while the user has to paste a code on the page of the app.
	Name string     `json:"name,omitempty"`
	Code *LoginCode `json:"code,omitempty"`
}

// StartLogin connects a new app through the browser and returns. The result shows up in LoginStatus.
func (m *Manager) StartLogin(ctx context.Context, name, address string, trustsReadOnly bool, client OAuthClient) error {
	connection, err := domain.NewConnection(name, address, trustsReadOnly, time.Now().UTC())
	if err != nil {
		return err
	}
	// Better now than after the user signed in.
	if err := m.store.CheckConnectionName(ctx, connection); err != nil {
		return err
	}
	return m.startLogin(connection, client, m.store.CreateConnection)
}

// StartLoginAgain replaces the access of an app that is already connected.
func (m *Manager) StartLoginAgain(ctx context.Context, id string, client OAuthClient) error {
	connection, err := m.store.Connection(ctx, id)
	if err != nil {
		return err
	}
	if connection.Command != "" {
		return &domain.ValidationError{Field: "command", Message: "an app that runs on this computer has no sign-in"}
	}
	if client.ID == "" {
		m.credentials.Lock()
		saved, err := m.load(id)
		m.credentials.Unlock()
		if err == nil && saved.OwnClient {
			client = OAuthClient{ID: saved.ClientID, Secret: saved.ClientSecret}
		}
	}
	return m.startLogin(connection, client, func(ctx context.Context, connection domain.Connection) error {
		return m.store.SaveConnectionTools(ctx, connection.ID, connection.Tools)
	})
}

func (m *Manager) startLogin(connection domain.Connection, client OAuthClient, store func(context.Context, domain.Connection) error) error {
	return m.signIn.Start(func(ctx context.Context) error {
		m.setLastLogin("")
		saved, token, err := m.login(ctx, connection, client)
		if err != nil {
			return err
		}
		if connection.Tools, err = withSession(ctx, connection, token, readTools); err != nil {
			return err
		}
		if err := m.keep(ctx, connection, saved, store); err != nil {
			return err
		}
		m.setLastLogin(connection.ID)
		return nil
	})
}

// keep saves the credential and the app, or neither.
func (m *Manager) keep(ctx context.Context, connection domain.Connection, value credential, store func(context.Context, domain.Connection) error) error {
	m.credentials.Lock()
	defer m.credentials.Unlock()
	previous, err := m.load(connection.ID)
	if err != nil {
		previous = credential{} // Unreadable: signing in again is how the user fixes it.
	}
	if err := m.save(connection.ID, value); err != nil {
		return err
	}
	if err := store(ctx, connection); err != nil {
		if errors.Is(err, domain.ErrNotFound) || previous == (credential{}) {
			return errors.Join(err, m.vault.Delete(vaultName(connection.ID)))
		}
		return errors.Join(err, m.save(connection.ID, previous))
	}
	delete(m.accesses, connection.ID)
	return nil
}

func (m *Manager) setLastLogin(connectionID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastLogin = connectionID
}

// LoginStatus does not use the network.
func (m *Manager) LoginStatus() LoginStatus {
	inProgress, failure := m.signIn.Status()
	m.mu.Lock()
	defer m.mu.Unlock()
	return LoginStatus{InProgress: inProgress, Error: failure, ConnectionID: m.lastLogin, Name: m.codeName, Code: m.code}
}

// CancelLogin gives up on a sign-in left open in the browser.
func (m *Manager) CancelLogin() { m.signIn.Cancel() }

// Close ends a sign-in left open.
func (m *Manager) Close() {
	m.signIn.Close()
	m.mu.Lock()
	m.closed = true
	m.mu.Unlock()
	m.stopLocal("")
}

// login returns what to keep in the vault and an access for immediate use. The SDK finds the
// login server, registers CubeTrail and does the exchange, with PKCE.
func (m *Manager) login(ctx context.Context, connection domain.Connection, client OAuthClient) (credential, string, error) {
	if server, found := m.codeServers[connection.URL]; found && client.ID == "" {
		return m.loginWithCode(ctx, connection, server)
	}
	attempt, err := oauth.Start(callbackPath)
	if err != nil {
		return credential{}, "", err
	}
	defer attempt.Close()
	transport := newLoginTransport(connection)
	var saved credential
	var token string
	config := &auth.AuthorizationCodeHandlerConfig{
		RedirectURL: attempt.RedirectURI, RequestRefreshToken: true, AcceptUnadvertisedIss: true, Client: transport.client(),
		ScopeFilter: func(suggested []string) []string { return loginScopes(connection.URL, suggested) },
		DynamicClientRegistrationConfig: &auth.DynamicClientRegistrationConfig{Metadata: &oauthex.ClientRegistrationMetadata{
			ClientName: "CubeTrail", RedirectURIs: []string{attempt.RedirectURI}, TokenEndpointAuthMethod: "none",
			GrantTypes: []string{"authorization_code", "refresh_token"}, ResponseTypes: []string{"code"},
		}},
		AuthorizationCodeFetcher: func(ctx context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
			return m.askInBrowser(ctx, attempt, args.URL)
		},
		NewTokenSource: func(_ context.Context, config *oauth2.Config, tokens *oauth2.Token) (oauth2.TokenSource, error) {
			token = tokens.AccessToken
			saved = credential{
				RefreshToken: tokens.RefreshToken, ClientID: config.ClientID, ClientSecret: config.ClientSecret, OwnClient: client.ID != "",
				BasicAuth: config.Endpoint.AuthStyle == oauth2.AuthStyleInHeader, TokenURL: config.Endpoint.TokenURL,
			}
			if saved.RefreshToken == "" {
				saved.Token = token
			}
			return oauth2.StaticTokenSource(tokens), nil
		},
	}
	if client.ID != "" {
		config.PreregisteredClient = &oauthex.ClientCredentials{ClientID: client.ID}
		if client.Secret != "" {
			config.PreregisteredClient.ClientSecretAuth = &oauthex.ClientSecretAuth{ClientSecret: client.Secret}
		}
	}
	handler, err := auth.NewAuthorizationCodeHandler(config)
	if err != nil {
		return credential{}, "", err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, connection.URL, strings.NewReader(probe))
	if err != nil {
		return credential{}, "", err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json, text/event-stream")
	prober := transport.client()
	prober.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	response, err := prober.Do(request)
	if err != nil {
		return credential{}, "", loginFailure(ctx, connection, err)
	}
	// Google accepts the first message from anyone and only refuses later, so an accepted
	// probe is not proof that the app needs no login.
	accepted := response.StatusCode == http.StatusOK
	if err := handler.Authorize(ctx, request, response); err != nil {
		if accepted && transport.server.Issuer == "" && ctx.Err() == nil {
			return credential{}, "", nil // The app has no login server.
		}
		if transport.server.Issuer != "" && transport.server.RegistrationEndpoint == "" && client.ID == "" {
			return credential{}, "", errNeedsClient
		}
		return credential{}, "", loginFailure(ctx, connection, err)
	}
	saved.Resource = transport.resource
	if saved.Resource == "" {
		saved.Resource = connection.URL
	}
	if transport.server.TokenEndpoint == saved.TokenURL {
		saved.RevokeURL = transport.server.RevocationEndpoint
	}
	return saved, token, nil
}

// askInBrowser opens the login page. The answer is checked against the state of the attempt,
// which replaces the one of the SDK in the address.
func (m *Manager) askInBrowser(ctx context.Context, attempt *oauth.Attempt, address string) (*auth.AuthorizationResult, error) {
	page, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	query := page.Query()
	expected := query.Get("state")
	query.Set("state", attempt.State)
	if page.Host == "accounts.google.com" {
		// Google only gives a refresh token when asked this way.
		query.Set("access_type", "offline")
		query.Set("prompt", "consent")
	}
	page.RawQuery = query.Encode()
	if err := m.openBrowser(ctx, page.String()); err != nil {
		return nil, err
	}
	answer, err := attempt.Wait(ctx)
	if err != nil {
		return nil, err
	}
	return &auth.AuthorizationResult{Code: answer.Get("code"), State: expected, Iss: answer.Get("iss")}, nil
}

// loginFailure never repeats the body of an answer, which could have a secret.
func loginFailure(ctx context.Context, connection domain.Connection, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, oauth.ErrDenied) {
		return err
	}
	var refusal *oauth2.RetrieveError
	if errors.As(err, &refusal) {
		return fmt.Errorf("%w: %s refused the sign-in (%s)", ErrUnavailable, connection.Name, shorten(refusal.ErrorCode, 60))
	}
	return fmt.Errorf("%w: sign in to %s: %s", ErrUnavailable, connection.Name, shorten(err.Error(), maxErrorRunes))
}

// loginTransport talks to the login server that the app indicates. It refuses plain HTTP, so
// an app on the internet cannot point to a service of this computer, and notes the addresses
// that the SDK uses but does not give back.
type loginTransport struct {
	allowHTTP bool
	server    oauthex.AuthServerMeta
	resource  string
}

func newLoginTransport(connection domain.Connection) *loginTransport {
	return &loginTransport{allowHTTP: strings.HasPrefix(connection.URL, "http://")}
}

func (t *loginTransport) client() *http.Client {
	return &http.Client{Transport: t, Timeout: loginTimeLimit}
}

func (t *loginTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Scheme != "https" && !t.allowHTTP {
		return nil, errors.New("the app gave a sign-in address without https")
	}
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil || request.Method != http.MethodGet || response.StatusCode != http.StatusOK {
		return response, err
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxMetadataBytes))
	response.Body.Close()
	if err != nil {
		return nil, err
	}
	response.Body = io.NopCloser(bytes.NewReader(body))
	var server oauthex.AuthServerMeta
	if json.Unmarshal(body, &server) == nil && server.TokenEndpoint != "" {
		t.server = server
	}
	var protected oauthex.ProtectedResourceMetadata
	if json.Unmarshal(body, &protected) == nil && len(protected.AuthorizationServers) > 0 {
		t.resource = protected.Resource
	}
	return response, nil
}
