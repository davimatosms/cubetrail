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
)

// defaultPollPause is how long to wait between questions when the server does not say.
const defaultPollPause = 5

// codeServer signs the user in with a code pasted on its page. It needs no client secret,
// which a program installed on the user's computer cannot hide.
type codeServer struct{ clientID, codeURL, tokenURL string }

// LoginCode is what the user pastes on the page of the app.
type LoginCode struct {
	Text string `json:"text"`
	URL  string `json:"url"`
}

// githubClientID identifies the registration of CubeTrail on GitHub. It is public.
const githubClientID = "Iv23liMVlBg2U9KTxRqS"

// githubAppName is the name in the address of the registration.
const githubAppName = "cubetrail"

// codeServers has the apps where CubeTrail is already registered, by MCP address.
func codeServers() map[string]codeServer {
	return map[string]codeServer{
		githubURL: {clientID: githubClientID, codeURL: "https://github.com/login/device/code", tokenURL: "https://github.com/login/oauth/access_token"},
	}
}

// loginWithCode shows a code and waits until the user approves it.
func (m *Manager) loginWithCode(ctx context.Context, connection domain.Connection, server codeServer) (credential, string, error) {
	client := newLoginTransport(connection).client()
	// offline_access asks for an access that expires and can be renewed.
	body, err := oauth.PostForm(ctx, client, server.codeURL, url.Values{"client_id": {server.clientID}, "scope": {"offline_access"}})
	if err != nil {
		return credential{}, "", codeFailure(connection, err)
	}
	var answer struct {
		DeviceCode string `json:"device_code"`
		UserCode   string `json:"user_code"`
		URL        string `json:"verification_uri"`
		Interval   int    `json:"interval"`
	}
	if json.Unmarshal(body, &answer) != nil || answer.DeviceCode == "" || answer.UserCode == "" {
		return credential{}, "", fmt.Errorf("%w: %s did not give a code", ErrUnavailable, connection.Name)
	}
	m.setLoginCode(connection.Name, &LoginCode{Text: answer.UserCode, URL: answer.URL})
	defer m.setLoginCode("", nil)

	pause := answer.Interval
	if pause <= 0 {
		pause = defaultPollPause
	}
	for {
		select {
		case <-ctx.Done():
			return credential{}, "", ctx.Err()
		case <-time.After(time.Duration(pause) * m.pollUnit):
		}
		tokens, err := oauth.RequestTokens(ctx, client, server.tokenURL, url.Values{
			"client_id": {server.clientID}, "device_code": {answer.DeviceCode}, "grant_type": {"urn:ietf:params:oauth:grant-type:device_code"},
		})
		var refusal *oauth.Error
		var offline *url.Error
		switch {
		case err == nil:
			saved := credential{RefreshToken: tokens.RefreshToken, ClientID: server.clientID, TokenURL: server.tokenURL}
			if saved.RefreshToken == "" {
				saved.Token = tokens.AccessToken
			}
			return saved, tokens.AccessToken, nil
		case errors.As(err, &refusal) && refusal.Code == "authorization_pending":
		case errors.As(err, &refusal) && refusal.Code == "slow_down":
			pause += 5
		case errors.As(err, &offline) && ctx.Err() == nil:
			// The connection may come back while the code is still valid.
		case ctx.Err() != nil:
			return credential{}, "", ctx.Err()
		default:
			return credential{}, "", codeFailure(connection, err)
		}
	}
}

func codeFailure(connection domain.Connection, err error) error {
	var refusal *oauth.Error
	if errors.As(err, &refusal) {
		switch refusal.Code {
		case "access_denied":
			return fmt.Errorf("you did not approve the access on %s", connection.Name)
		case "expired_token":
			return errors.New("the code expired, connect again to get a new one")
		}
	}
	return fmt.Errorf("%w: sign in to %s: %w", ErrUnavailable, connection.Name, err)
}

func (m *Manager) setLoginCode(name string, code *LoginCode) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codeName, m.code = name, code
}
