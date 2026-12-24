// Package oauth has the parts of OAuth that a desktop app needs: receiving the answer of the
// browser on this computer, PKCE, and calls to the token endpoint.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// ErrDenied means that the user refused, or the server did not accept the request.
var ErrDenied = errors.New("access was not authorized")

const donePage = `<!doctype html><html lang="en"><meta charset="utf-8"><title>CubeTrail</title>
<body style="font:16px system-ui;background:#000;color:#fff;display:grid;place-items:center;height:90vh"><p>%s</p></body></html>`

// Attempt is one sign-in: it waits on a local port for the browser to come back.
type Attempt struct {
	RedirectURI string
	State       string
	Verifier    string // The PKCE secret, only sent to the token endpoint.

	path     string
	host     string
	server   *http.Server
	callback chan url.Values
	once     sync.Once
}

// Start opens the local port. path is where the browser returns, such as "/auth/callback".
func Start(path string) (*Attempt, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("open port for the sign-in: %w", err)
	}
	attempt := &Attempt{
		RedirectURI: "http://" + listener.Addr().String() + path, State: rand.Text(),
		Verifier: rand.Text() + rand.Text(), // 52 characters; the standard asks for 43 to 128.
		path:     path, host: listener.Addr().String(), callback: make(chan url.Values, 1),
	}
	attempt.server = &http.Server{Handler: attempt, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = attempt.server.Serve(listener) }() // Always ends with ErrServerClosed.
	return attempt, nil
}

// Challenge is the public half of PKCE, for the S256 method.
func (a *Attempt) Challenge() string {
	digest := sha256.Sum256([]byte(a.Verifier))
	return base64.RawURLEncoding.EncodeToString(digest[:])
}

// ServeHTTP accepts only the answer that carries our state. Anything else is ignored, so
// that another page cannot interrupt the sign-in.
func (a *Attempt) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet || r.URL.Path != a.path || r.Host != a.host {
		http.NotFound(w, r)
		return
	}
	values := r.URL.Query()
	if subtle.ConstantTimeCompare([]byte(values.Get("state")), []byte(a.State)) != 1 {
		http.Error(w, "unknown request", http.StatusBadRequest)
		return
	}
	message := "Done. You can close this tab and go back to CubeTrail."
	if values.Has("error") {
		message = "Access was not authorized. Go back to CubeTrail to try again."
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Referrer-Policy", "no-referrer") // The address has the code.
	_, _ = fmt.Fprintf(w, donePage, message)
	a.once.Do(func() { a.callback <- values })
}

// Wait returns the parameters of a successful answer.
func (a *Attempt) Wait(ctx context.Context) (url.Values, error) {
	select {
	case values := <-a.callback:
		if values.Has("error") {
			return nil, fmt.Errorf("%w (%s)", ErrDenied, shortCode(values.Get("error")))
		}
		if values.Get("code") == "" {
			return nil, errors.New("the sign-in returned without the access code")
		}
		return values, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Close lets the last page finish loading and frees the port.
func (a *Attempt) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if a.server.Shutdown(ctx) != nil {
		_ = a.server.Close()
	}
}

func shortCode(code string) string {
	if len(code) > 60 {
		code = code[:60]
	}
	return code
}

// readLimited protects against a server that never stops answering.
func readLimited(body io.Reader) ([]byte, error) { return io.ReadAll(io.LimitReader(body, 1<<20)) }
