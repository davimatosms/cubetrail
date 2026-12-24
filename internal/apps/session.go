package apps

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const (
	requestTimeout   = 2 * time.Minute
	maxResponseBytes = 16 << 20
	maxErrorRunes    = 500
)

// errRefused means that the app did not accept the credential.
var errRefused = errors.New("refused access, check the sign-in")

type session struct{ *mcp.ClientSession }

// useApp opens a session with the saved credential.
func useApp[T any](ctx context.Context, m *Manager, connection domain.Connection, use func(context.Context, *session) (T, error)) (T, error) {
	if connection.Command != "" {
		return useLocal(ctx, m, connection, use)
	}
	token, err := m.token(ctx, connection)
	if err != nil {
		var none T
		return none, err
	}
	result, err := withSession(ctx, connection, token, use)
	if errors.Is(err, errRefused) {
		m.forgetAccess(connection.ID, token)
	}
	return result, err
}

// withSession opens a session for a single use.
// shortcut: each call connects again, keep sessions open if the extra round trip gets noticeable.
func withSession[T any](ctx context.Context, connection domain.Connection, token string, use func(context.Context, *session) (T, error)) (T, error) {
	var none T
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	address, err := url.Parse(connection.URL)
	if err != nil {
		return none, err
	}
	transport := &guardedTransport{host: address.Host, scheme: address.Scheme, token: token}
	// No capabilities: the app cannot ask for folders, for model answers or for user input.
	client := mcp.NewClient(&mcp.Implementation{Name: "CubeTrail", Version: "1"}, &mcp.ClientOptions{Capabilities: &mcp.ClientCapabilities{}})
	opened, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: connection.URL, MaxRetries: -1, DisableStandaloneSSE: true, MaxEventSize: maxResponseBytes,
		HTTPClient: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil)
	if err != nil {
		return none, transport.explain(ctx, connection.Name, err)
	}
	defer opened.Close()
	result, err := use(ctx, &session{opened})
	if err != nil {
		return none, transport.explain(ctx, connection.Name, err)
	}
	return result, nil
}

// guardedTransport sends the token only to the address of the app, and limits the answers.
type guardedTransport struct {
	scheme, host, token string
	unauthorized        bool // Written before the request returns, read after the session fails.
}

func (t *guardedTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host != t.host || request.URL.Scheme != t.scheme {
		return nil, errors.New("the app tried to use another address")
	}
	if t.token != "" {
		request = request.Clone(request.Context())
		request.Header.Set("Authorization", "Bearer "+t.token)
	}
	response, err := http.DefaultTransport.RoundTrip(request)
	if err != nil {
		return nil, err
	}
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		t.unauthorized = true
	}
	response.Body = struct {
		io.Reader
		io.Closer
	}{io.LimitReader(response.Body, maxResponseBytes), response.Body}
	return response, nil
}

func (t *guardedTransport) explain(ctx context.Context, name string, err error) error {
	switch {
	case errors.Is(ctx.Err(), context.Canceled):
		return ctx.Err()
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return fmt.Errorf("%w in time: %s", ErrUnavailable, name)
	case t.unauthorized:
		return fmt.Errorf("%w: %s %w", ErrUnavailable, name, errRefused)
	}
	message := err.Error()
	if t.token != "" {
		message = strings.ReplaceAll(message, t.token, "[token]")
	}
	return fmt.Errorf("%w: %s: %s", ErrUnavailable, name, shorten(message, maxErrorRunes))
}
