package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Tokens is the answer of a token endpoint.
type Tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	IDToken      string `json:"id_token"`
	ExpiresIn    int    `json:"expires_in"` // Seconds.
	Scope        string `json:"scope"`
}

// Error is a refusal of the server. It carries only the code, never what was sent.
type Error struct {
	StatusCode int
	Code       string
}

func (e *Error) Error() string {
	if e.Code == "" {
		return fmt.Sprintf("the sign-in server answered with error %d", e.StatusCode)
	}
	return fmt.Sprintf("the sign-in server answered with error %d (%s)", e.StatusCode, e.Code)
}

// PostForm calls an OAuth endpoint.
func PostForm(ctx context.Context, client *http.Client, endpoint string, form url.Values) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("Accept", "application/json")
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("connect to the sign-in server: %w", err)
	}
	defer response.Body.Close()
	body, err := readLimited(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read response from the sign-in server: %w", err)
	}
	if response.StatusCode != http.StatusOK {
		return nil, &Error{StatusCode: response.StatusCode, Code: shortCode(errorCode(body))}
	}
	return body, nil
}

// RequestTokens exchanges a code or a refresh token.
func RequestTokens(ctx context.Context, client *http.Client, endpoint string, form url.Values) (Tokens, error) {
	body, err := PostForm(ctx, client, endpoint, form)
	if err != nil {
		return Tokens{}, err
	}
	var tokens Tokens
	if json.Unmarshal(body, &tokens) != nil || tokens.AccessToken == "" {
		// GitHub refuses with status 200.
		if code := shortCode(errorCode(body)); code != "" {
			return Tokens{}, &Error{StatusCode: http.StatusOK, Code: code}
		}
		return Tokens{}, fmt.Errorf("the sign-in server did not return the access")
	}
	return tokens, nil
}

// errorCode reads {"error": "code"} and {"error": {"code": "code"}}.
func errorCode(body []byte) string {
	var envelope struct {
		Error json.RawMessage `json:"error"`
	}
	if json.Unmarshal(body, &envelope) != nil {
		return ""
	}
	var code string
	if json.Unmarshal(envelope.Error, &code) == nil {
		return code
	}
	var detail struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(envelope.Error, &detail) // An unknown shape has no code.
	return detail.Code
}
