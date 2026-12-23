// Package chatgpt lets agents use the user's ChatGPT plan, through the official "Sign in
// with ChatGPT" for open-source apps that run on the user's computer.
//
// Reference: https://developers.openai.com/siwc/token-sharing-open-source
package chatgpt

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/oauth"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

const (
	// UsagePage is where the user follows and limits what each app spends of the plan.
	UsagePage = "https://chatgpt.com/settings/usage"

	appName              = "CubeTrail"
	registrationClientID = "dynamic_agent_client" // Only for the first sign-in of an account.
	callbackPath         = "/auth/callback"       // Fixed: a registration accepts no other path.
	planScope            = "chatgpt.tokens.use.direct"
	scopes               = "openid profile email offline_access resource.invoke " + planScope
	secretName           = "chatgpt/account"

	loginTimeout   = 10 * time.Minute
	requestTimeout = 30 * time.Second
	renewBefore    = 5 * time.Minute
	revokeAttempts = 3
	maxModelsBytes = 8 << 20
)

var (
	// ErrSignedOut means that the user has to sign in.
	ErrSignedOut = errors.New("entre com o ChatGPT em Configurações para usar o seu plano")
	// ErrPlanDisabled means that the user signed in without allowing the use of the plan.
	ErrPlanDisabled = errors.New("o uso do plano do ChatGPT não foi autorizado, entre de novo e permita")
	// ErrLoginInProgress means that the browser is already waiting for the user.
	ErrLoginInProgress = errors.New("o login do ChatGPT já está aberto no navegador")

	errOtherAccount = errors.New("a conta escolhida não é a mesma de antes, use a opção de entrar com outra conta")
	errClosed       = errors.New("o CubeTrail está fechando")
)

// finalRefreshErrors mean that the refresh token will never work again.
var finalRefreshErrors = []string{"invalid_grant", "invalid_refresh_token", "token_expired", "refresh_token_expired", "refresh_token_invalidated", "refresh_token_reused"}

type endpoints struct{ issuer, authorize, token, revoke, keys, api string }

var official = endpoints{
	issuer:    "https://auth.openai.com",
	authorize: "https://auth.openai.com/api/accounts/authorize",
	token:     "https://auth.openai.com/api/accounts/oauth/token",
	revoke:    "https://auth.openai.com/api/accounts/oauth/revoke",
	keys:      "https://auth.openai.com/.well-known/jwks.json",
	api:       "https://api.openai.com/v1",
}

// Vault keeps the account.
type Vault interface {
	Get(name string) (string, error)
	Set(name, secret string) error
}

// account is what the vault keeps. The access token is left out: it lasts one hour, and
// macOS limits each secret to about 3 KB.
type account struct {
	HostID       string `json:"host_id"` // Stays the same for this computer.
	ClientID     string `json:"client_id,omitempty"`
	Subject      string `json:"subject,omitempty"`
	Email        string `json:"email,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	PlanAllowed  bool   `json:"plan_allowed,omitempty"`
}

// Status says whether agents can use the plan.
type Status struct {
	SignedIn    bool   `json:"signed_in"`
	PlanAllowed bool   `json:"plan_allowed"`
	Email       string `json:"email,omitempty"`
	SigningIn   bool   `json:"signing_in"`
	LoginError  string `json:"login_error,omitempty"`
	UsagePage   string `json:"usage_page"`
}

// Model is one the account can use.
type Model struct {
	Name  string `json:"name"`
	Label string `json:"label"`
}

// Client holds one account.
// shortcut: one ChatGPT account at a time, add a list if people ask to switch between them.
type Client struct {
	vault       Vault
	http        *http.Client
	openBrowser func(ctx context.Context, address string) error
	endpoints   endpoints

	session     sync.Mutex // One use of the refresh token at a time, because it changes each time.
	accessToken string
	expires     time.Time

	mu         sync.Mutex
	closed     bool
	cancel     context.CancelFunc // Of the login in progress, or nil.
	loginError string
	logins     sync.WaitGroup
}

// NewClient does not touch the vault until it is needed.
func NewClient(vault Vault, openBrowser func(ctx context.Context, address string) error) *Client {
	return &Client{vault: vault, http: llm.NewHTTPClient(), openBrowser: openBrowser, endpoints: official}
}

func (c *Client) load() (account, error) {
	content, err := c.vault.Get(secretName)
	if errors.Is(err, secrets.ErrNotFound) {
		return account{}, nil
	}
	if err != nil {
		return account{}, err
	}
	var saved account
	if json.Unmarshal([]byte(content), &saved) != nil {
		return account{}, errors.New("a conta do ChatGPT guardada no cofre está ilegível, entre de novo com outra conta")
	}
	return saved, nil
}

func (c *Client) save(value account) error {
	content, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return c.vault.Set(secretName, string(content))
}

// Status does not use the network.
func (c *Client) Status() (Status, error) {
	saved, err := c.load()
	if err != nil {
		return Status{}, err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return Status{
		SignedIn: saved.RefreshToken != "", PlanAllowed: saved.RefreshToken != "" && saved.PlanAllowed, Email: saved.Email,
		SigningIn: c.cancel != nil, LoginError: c.loginError, UsagePage: UsagePage,
	}, nil
}

// StartLogin opens the browser and returns. The result shows up in Status.
func (c *Client) StartLogin(otherAccount bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errClosed
	}
	if c.cancel != nil {
		return ErrLoginInProgress
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginTimeout)
	c.cancel, c.loginError = cancel, ""
	c.logins.Go(func() {
		err := c.login(ctx, otherAccount)
		cancel()
		c.mu.Lock()
		defer c.mu.Unlock()
		c.cancel = nil
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			c.loginError = "o login não foi concluído a tempo"
		case err != nil && !errors.Is(err, context.Canceled):
			c.loginError = err.Error()
		}
	})
	return nil
}

// CancelLogin gives up on a login left open in the browser.
func (c *Client) CancelLogin() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cancel != nil {
		c.cancel()
	}
}

// Close ends a login left open.
func (c *Client) Close() {
	c.mu.Lock()
	c.closed = true
	c.mu.Unlock()
	c.CancelLogin()
	c.logins.Wait()
}

func (c *Client) login(ctx context.Context, otherAccount bool) error {
	saved, err := c.load()
	if err != nil && !otherAccount {
		return err
	}
	if saved.HostID == "" {
		saved.HostID = "urn:uuid:" + uuid.NewString()
	}
	attempt, err := oauth.Start(callbackPath)
	if err != nil {
		return err
	}
	defer attempt.Close()

	firstTime := otherAccount || saved.ClientID == ""
	nonce := rand.Text()
	query := url.Values{
		"client_id": {saved.ClientID}, "ext_agent_host_id": {saved.HostID}, "response_type": {"code"}, "redirect_uri": {attempt.RedirectURI},
		"scope": {scopes}, "resource": {c.endpoints.api}, "state": {attempt.State}, "nonce": {nonce},
		"code_challenge": {attempt.Challenge()}, "code_challenge_method": {"S256"},
	}
	switch {
	case firstTime:
		query.Set("client_id", registrationClientID)
		query.Set("agent_name_hint", appName)
	case !saved.PlanAllowed:
		query.Set("prompt", "consent") // Otherwise the earlier refusal would be repeated.
	}
	if !firstTime && saved.Email != "" {
		query.Set("login_hint", saved.Email)
	}
	if err := c.openBrowser(ctx, c.endpoints.authorize+"?"+query.Encode()); err != nil {
		return err
	}
	answer, err := attempt.Wait(ctx)
	if err != nil {
		return err
	}
	clientID, err := issuedClientID(answer.Get("client_id"), saved.ClientID, firstTime)
	if err != nil {
		return err
	}
	if issuer := answer.Get("iss"); issuer != "" && issuer != c.endpoints.issuer {
		return errors.New("a resposta do login veio de outro servidor")
	}

	tokens, err := oauth.RequestTokens(ctx, c.http, c.endpoints.token, url.Values{
		"grant_type": {"authorization_code"}, "client_id": {clientID}, "code": {answer.Get("code")}, "code_verifier": {attempt.Verifier},
		"redirect_uri": {attempt.RedirectURI}, "resource": {c.endpoints.api},
	})
	if err != nil {
		return err
	}
	identity, err := oauth.VerifyIDToken(ctx, c.http, tokens.IDToken, oauth.IDTokenCheck{KeysURL: c.endpoints.keys, Issuer: c.endpoints.issuer, ClientID: clientID, Nonce: nonce})
	if err != nil {
		return err
	}
	if !firstTime && identity.Subject != saved.Subject {
		return errOtherAccount
	}
	if tokens.RefreshToken == "" {
		return errors.New("o login não permitiu manter a conta conectada")
	}

	c.session.Lock()
	defer c.session.Unlock()
	if err := ctx.Err(); err != nil { // Cancelled while the answer was being checked.
		return err
	}
	err = c.save(account{
		HostID: saved.HostID, ClientID: clientID, Subject: identity.Subject, Email: identity.Email,
		RefreshToken: tokens.RefreshToken, PlanAllowed: slices.Contains(strings.Fields(tokens.Scope), planScope),
	})
	if err != nil {
		return err
	}
	c.keepAccess(tokens)
	return nil
}

func issuedClientID(received, saved string, firstTime bool) (string, error) {
	switch {
	case firstTime && (received == "" || received == registrationClientID):
		return "", errors.New("o ChatGPT não concluiu o registro do CubeTrail")
	case firstTime:
		return received, nil
	case received != "" && received != saved:
		return "", errOtherAccount
	default:
		return saved, nil
	}
}

func (c *Client) keepAccess(tokens oauth.Tokens) {
	c.accessToken, c.expires = tokens.AccessToken, time.Now().Add(time.Duration(tokens.ExpiresIn)*time.Second)
}

// access returns a token that is still valid for a while, renewing it if needed.
func (c *Client) access(ctx context.Context) (string, error) {
	c.session.Lock()
	defer c.session.Unlock()
	saved, err := c.load()
	switch {
	case err != nil:
		return "", err
	case saved.RefreshToken == "":
		return "", ErrSignedOut
	case !saved.PlanAllowed:
		return "", ErrPlanDisabled
	case c.accessToken != "" && time.Until(c.expires) > renewBefore:
		return c.accessToken, nil
	}
	// Stopping an agent must not interrupt a renewal: the old refresh token may already be
	// spent, and the new one would be lost.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), requestTimeout)
	defer cancel()
	tokens, err := oauth.RequestTokens(ctx, c.http, c.endpoints.token, url.Values{
		"grant_type": {"refresh_token"}, "client_id": {saved.ClientID}, "refresh_token": {saved.RefreshToken}, "resource": {c.endpoints.api},
	})
	var refusal *oauth.Error
	if errors.As(err, &refusal) && slices.Contains(finalRefreshErrors, refusal.Code) {
		c.accessToken, saved.RefreshToken = "", ""
		return "", errors.Join(ErrSignedOut, c.save(saved))
	}
	if err != nil {
		return "", err
	}
	if tokens.RefreshToken != "" {
		saved.RefreshToken = tokens.RefreshToken
		if err := c.save(saved); err != nil {
			return "", err
		}
	}
	c.keepAccess(tokens)
	return c.accessToken, nil
}

// SignOut forgets the tokens. revoked is false when OpenAI could not be told, and then the
// user should disconnect the app in the ChatGPT settings. The registration is kept for the
// next sign-in.
func (c *Client) SignOut(ctx context.Context) (revoked bool, err error) {
	c.CancelLogin()
	c.session.Lock()
	defer c.session.Unlock()
	saved, err := c.load()
	if err != nil {
		return false, err
	}
	if saved.RefreshToken == "" {
		return true, nil
	}
	form := url.Values{"token": {saved.RefreshToken}, "token_type_hint": {"refresh_token"}, "client_id": {saved.ClientID}}
	for attempt := range revokeAttempts {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
			case <-ctx.Done():
			}
		}
		requestCtx, cancel := context.WithTimeout(ctx, requestTimeout/revokeAttempts)
		_, err := oauth.PostForm(requestCtx, c.http, c.endpoints.revoke, form)
		cancel()
		if revoked = err == nil; revoked || ctx.Err() != nil {
			break
		}
	}
	c.accessToken, saved.RefreshToken = "", ""
	return revoked, c.save(saved)
}

// forgetAccess makes the next call renew a token that the API refused.
func (c *Client) forgetAccess(token string, err error) {
	var refusal *llm.APIError
	if !errors.As(err, &refusal) || refusal.StatusCode != http.StatusUnauthorized {
		return
	}
	c.session.Lock()
	defer c.session.Unlock()
	if c.accessToken == token {
		c.accessToken = ""
	}
}

// Stream implements llm.Provider.
func (c *Client) Stream(ctx context.Context, request llm.Request, onText func(string)) (llm.Response, error) {
	token, err := c.access(ctx)
	if err != nil {
		return llm.Response{}, err
	}
	response, err := llm.NewOpenAIResponses(c.endpoints.api, token, c.http).Stream(ctx, request, onText)
	c.forgetAccess(token, err)
	return response, err
}

// Models lists what the account can use, in the order chosen by OpenAI.
func (c *Client) Models(ctx context.Context) ([]Model, error) {
	token, err := c.access(ctx)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoints.api+"/models", nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := c.http.Do(request)
	if err != nil {
		return nil, fmt.Errorf("listar modelos do ChatGPT: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, maxModelsBytes))
	if err != nil {
		return nil, fmt.Errorf("listar modelos do ChatGPT: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		err := llm.NewAPIError(response.StatusCode, body, token)
		c.forgetAccess(token, err)
		return nil, err
	}
	var list struct {
		Models []struct {
			Slug        string `json:"slug"`
			DisplayName string `json:"display_name"`
			Visibility  string `json:"visibility"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("listar modelos do ChatGPT: %w", err)
	}
	models := []Model{}
	for _, model := range list.Models {
		if model.Visibility == "list" {
			models = append(models, Model{Name: model.Slug, Label: model.DisplayName})
		}
	}
	return models, nil
}
