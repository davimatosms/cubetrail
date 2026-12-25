package api

import (
	"crypto/subtle"
	"errors"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

const sessionCookieName = "cubetrail_session"

// localHosts are the only names a browser may use to reach the server. Any other Host
// header means a foreign domain was pointed at 127.0.0.1 (DNS rebinding).
var localHosts = []string{"127.0.0.1", "localhost"}

var (
	errForbiddenHost   = &apiError{Status: http.StatusForbidden, Code: "forbidden_host", Message: "address not allowed"}
	errForbiddenOrigin = &apiError{Status: http.StatusForbidden, Code: "forbidden_origin", Message: "origin not allowed"}
	errUnauthenticated = &apiError{Status: http.StatusUnauthorized, Code: "unauthenticated", Message: "open CubeTrail at the address shown when it starts"}
)

// guard refuses requests that do not come from CubeTrail's own interface.
type guard struct {
	sessionToken string
	devOrigin    string // Extra origin allowed in development, such as the Vite server.
}

func (g guard) checkOrigin(r *http.Request) error {
	host := r.Host
	if name, _, err := net.SplitHostPort(host); err == nil {
		host = name
	}
	if !slices.Contains(localHosts, host) {
		return errForbiddenHost
	}
	origin := r.Header.Get("Origin")
	if origin == "" || origin == g.devOrigin {
		return nil // Not sent by same-origin GETs nor by non-browser clients, which still need the token.
	}
	if parsed, err := url.Parse(origin); err != nil || parsed.Scheme != "http" || parsed.Host != r.Host {
		return errForbiddenOrigin
	}
	return nil
}

// checkSession matters even on a local port: other users of the computer can reach it.
func (g guard) checkSession(r *http.Request) error {
	if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok && g.isSessionToken(token) {
		return nil
	}
	if cookie, err := r.Cookie(sessionCookieName); err == nil && g.isSessionToken(cookie.Value) {
		return nil
	}
	return errUnauthenticated
}

func (g guard) isSessionToken(candidate string) bool {
	return g.sessionToken != "" && subtle.ConstantTimeCompare([]byte(candidate), []byte(g.sessionToken)) == 1
}

// protect applies the origin check to everything and the session check to all but public paths.
func (g guard) protect(next http.Handler, publicPaths ...string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		err := g.checkOrigin(r)
		if err == nil && !slices.Contains(publicPaths, r.URL.Path) {
			err = g.checkSession(r)
		}
		if err != nil {
			var refusal *apiError
			errors.As(err, &refusal)
			writeJSON(w, refusal.Status, errorEnvelope{refusal})
			return
		}
		setSecurityHeaders(w)
		next.ServeHTTP(w, r)
	})
}

func setSecurityHeaders(w http.ResponseWriter) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Referrer-Policy", "no-referrer")
}

// startSession trades the token of the startup address for a cookie, and leaves the token
// out of the address bar.
func (g guard) startSession(w http.ResponseWriter, r *http.Request) error {
	if !g.isSessionToken(r.URL.Query().Get("token")) {
		return errUnauthenticated
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookieName, Value: g.sessionToken, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return nil
}
