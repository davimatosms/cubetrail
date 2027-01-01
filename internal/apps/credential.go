package apps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/oauth"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

const (
	renewBefore     = time.Minute
	defaultLifetime = time.Hour // When the server does not say how long the access lasts.
	loginTimeLimit  = 30 * time.Second
	revokeTimeLimit = 10 * time.Second
)

// credential is what the vault keeps for an app. The zero value is an app without login.
type credential struct {
	// Token is an access that is not renewed: pasted by the user, or from a server that
	// gives no refresh token.
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`

	ClientID     string `json:"client_id,omitempty"`
	ClientSecret string `json:"client_secret,omitempty"`
	OwnClient    bool   `json:"own_client,omitempty"` // The user registered the client.
	BasicAuth    bool   `json:"basic_auth,omitempty"` // Where the server wants the client secret.
	TokenURL     string `json:"token_url,omitempty"`  // Empty for a pasted token.
	RevokeURL    string `json:"revoke_url,omitempty"` // Empty when the server has none.
	Resource     string `json:"resource,omitempty"`

	Variables string `json:"variables,omitempty"` // Of an app that runs on this computer.
}

// access is a token kept only in memory.
type access struct {
	token   string
	expires time.Time
}

func vaultName(connectionID string) string { return "connection/" + connectionID }

func (m *Manager) load(connectionID string) (credential, error) {
	var saved credential
	encoded, err := m.vault.Get(vaultName(connectionID))
	if errors.Is(err, secrets.ErrNotFound) {
		return saved, nil
	}
	if err != nil {
		return saved, err
	}
	if json.Unmarshal([]byte(encoded), &saved) != nil {
		return credential{}, errors.New("the saved access to the app is unreadable, connect again")
	}
	return saved, nil
}

func (m *Manager) save(connectionID string, value credential) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return m.vault.Set(vaultName(connectionID), string(encoded))
}

// token returns a valid access, renewing it if needed, or "" when the app needs none.
// shortcut: one lock for all apps, use one per app if a slow login server delays the others.
func (m *Manager) token(ctx context.Context, connection domain.Connection) (string, error) {
	m.credentials.Lock()
	defer m.credentials.Unlock()
	saved, err := m.load(connection.ID)
	if err != nil || saved.RefreshToken == "" {
		if err == nil && saved.Token == "" && saved.TokenURL != "" {
			err = signedOut(connection)
		}
		return saved.Token, err
	}
	if current, found := m.accesses[connection.ID]; found && time.Until(current.expires) > renewBefore {
		return current.token, nil
	}
	// Stopping an agent must not interrupt a renewal: the old refresh token may already be
	// spent, and the new one would be lost.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), loginTimeLimit)
	defer cancel()
	form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {saved.RefreshToken}}
	if saved.Resource != "" {
		form.Set("resource", saved.Resource)
	}
	tokens, err := oauth.RequestTokens(ctx, newLoginTransport(connection).client(), saved.endpoint(saved.TokenURL), saved.form(form))
	var refusal *oauth.Error
	if errors.As(err, &refusal) && (refusal.Code == "invalid_grant" || refusal.Code == "bad_refresh_token") {
		saved.RefreshToken = ""
		delete(m.accesses, connection.ID)
		return "", errors.Join(signedOut(connection), m.save(connection.ID, saved))
	}
	if err != nil {
		return "", fmt.Errorf("%w: renew access to %s: %w", ErrUnavailable, connection.Name, err)
	}
	if tokens.RefreshToken != "" && tokens.RefreshToken != saved.RefreshToken {
		saved.RefreshToken = tokens.RefreshToken
		if err := m.save(connection.ID, saved); err != nil {
			return "", err
		}
	}
	lifetime := defaultLifetime
	if tokens.ExpiresIn > 0 {
		lifetime = time.Duration(tokens.ExpiresIn) * time.Second
	}
	m.accesses[connection.ID] = access{token: tokens.AccessToken, expires: time.Now().Add(lifetime)}
	return tokens.AccessToken, nil
}

func signedOut(connection domain.Connection) error {
	return fmt.Errorf("%w: the sign-in to %s expired, sign in again in Plugins", ErrUnavailable, connection.Name)
}

// forgetAccess makes the next call renew a token that the app refused.
func (m *Manager) forgetAccess(connectionID, token string) {
	m.credentials.Lock()
	defer m.credentials.Unlock()
	if m.accesses[connectionID].token == token {
		delete(m.accesses, connectionID)
	}
}

// revoke asks the server to end the access. It reports false when that was not possible,
// and then the user should remove CubeTrail in the settings of the app.
func (c credential) revoke(ctx context.Context, connection domain.Connection) bool {
	form := url.Values{"token": {c.RefreshToken}, "token_type_hint": {"refresh_token"}}
	if c.RefreshToken == "" {
		form = url.Values{"token": {c.Token}, "token_type_hint": {"access_token"}}
	}
	if form.Get("token") == "" {
		return true // There is nothing left to revoke.
	}
	if c.RevokeURL == "" {
		return false
	}
	ctx, cancel := context.WithTimeout(ctx, revokeTimeLimit)
	defer cancel()
	_, err := oauth.PostForm(ctx, newLoginTransport(connection).client(), c.endpoint(c.RevokeURL), c.form(form))
	return err == nil
}

// form adds the identity of the client, unless it goes in the header.
func (c credential) form(values url.Values) url.Values {
	if !c.BasicAuth {
		values.Set("client_id", c.ClientID)
		if c.ClientSecret != "" {
			values.Set("client_secret", c.ClientSecret)
		}
	}
	return values
}

// endpoint puts the identity of the client in the address when the server wants Basic
// authentication: net/http turns it into the header, and hides the secret in errors.
func (c credential) endpoint(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || !c.BasicAuth {
		return address
	}
	parsed.User = url.UserPassword(url.QueryEscape(c.ClientID), url.QueryEscape(c.ClientSecret))
	return parsed.String()
}
