package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tailscale"
)

const (
	phoneCookieName   = "cubetrail_phone"
	phoneCookieAge    = 365 * 24 * time.Hour
	pairingCodeSize   = 8
	pairingCodeLife   = 5 * time.Minute
	maxPairingGuesses = 5
	maxPhoneName      = 60
)

// phoneRoutes is all that a phone reaches. Settings, permissions, agents, apps and files of
// the project stay on the computer, and so does every route added later. The WebSocket is apart,
// because the relay carries events by itself.
var phoneRoutes = []string{
	"GET /api/onboarding",
	"GET /api/version",
	"GET /api/agents",
	"GET /api/agents/{id}/vision",
	"PATCH /api/agents/{id}/listing",
	"GET /api/approvals",
	"POST /api/approvals/{id}/decision",
	"GET /api/attachments/{id}",
	"GET /api/threads",
	"POST /api/threads",
	"GET /api/threads/{id}/messages",
	"GET /api/threads/{id}/approvals",
	"GET /api/threads/{id}/queue",
	"GET /api/threads/{id}/subtasks",
	"GET /api/threads/{id}/background",
}

var (
	errPhoneRoute = &apiError{Status: http.StatusForbidden, Code: "computer_only", Message: "do this on the computer"}
	errPhoneRule  = &apiError{Status: http.StatusForbidden, Code: "computer_only", Message: "a phone can allow only once. Create the rule on the computer"}
	errUnpaired   = &apiError{Status: http.StatusUnauthorized, Code: "unpaired", Message: "pair this phone in the Settings of CubeTrail, on the computer"}
	errWrongCode  = &apiError{Status: http.StatusForbidden, Code: "wrong_code", Message: "this code is wrong or has ended. Create another one on the computer"}
)

// privateNetwork offers a local port to the devices of the user.
type privateNetwork interface {
	Host(ctx context.Context) (string, error)
	Serve(ctx context.Context, localPort int) error
	Stop(ctx context.Context) error
}

// phoneAccess keeps the pairing code and the open connections of the phones.
type phoneAccess struct {
	network privateNetwork
	port    int

	mu       sync.Mutex
	code     string
	codeEnds time.Time
	guesses  int
	sockets  map[string]map[int]context.CancelFunc // By phone.
	next     int
}

type phoneKey struct{}

func isPhone(ctx context.Context) bool { return ctx.Value(phoneKey{}) != nil }

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (p *phoneAccess) newCode() (string, time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.code, p.codeEnds, p.guesses = rand.Text()[:pairingCodeSize], time.Now().Add(pairingCodeLife), 0
	return p.code, p.codeEnds
}

// useCode accepts a code once, and forgets it after a few wrong guesses.
func (p *phoneAccess) useCode(candidate string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.code == "" || time.Now().After(p.codeEnds) {
		return false
	}
	candidate = strings.ToUpper(strings.TrimSpace(candidate))
	isRight := subtle.ConstantTimeCompare([]byte(candidate), []byte(p.code)) == 1
	if p.guesses++; isRight || p.guesses >= maxPairingGuesses {
		p.code = ""
	}
	return isRight
}

// track ends the request when the phone loses its access.
func (p *phoneAccess) track(ctx context.Context, phoneID string) (context.Context, func()) {
	ctx, cancel := context.WithCancel(ctx)
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.sockets == nil {
		p.sockets = map[string]map[int]context.CancelFunc{}
	}
	if p.sockets[phoneID] == nil {
		p.sockets[phoneID] = map[int]context.CancelFunc{}
	}
	p.next++
	id := p.next
	p.sockets[phoneID][id] = cancel
	return ctx, func() {
		cancel()
		p.mu.Lock()
		defer p.mu.Unlock()
		delete(p.sockets[phoneID], id)
	}
}

// disconnect ends what a phone has open, or what every phone has when the id is empty.
func (p *phoneAccess) disconnect(phoneID string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for id, sockets := range p.sockets {
		if phoneID == "" || phoneID == id {
			for _, cancel := range sockets {
				cancel()
			}
		}
	}
}

func (p *phoneAccess) isConnected(phoneID string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.sockets[phoneID]) > 0
}

type listedPhone struct {
	domain.Phone
	Connected bool `json:"connected"`
}

func (s *Server) registerPhoneRoutes() {
	s.handle("GET /api/phone", s.phoneStatus)
	s.handle("PUT /api/phone", s.setPhoneAccess)
	s.handle("POST /api/phone/code", s.createPairingCode)
	s.handle("DELETE /api/phones/{id}", s.deletePhone)
	s.registerPhoneRelayRoutes()
}

func (s *Server) phoneStatus(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	phones, err := s.store.Phones(r.Context())
	if err != nil {
		return err
	}
	listed := make([]listedPhone, len(phones))
	for i, phone := range phones {
		listed[i] = listedPhone{Phone: phone, Connected: s.phones.isConnected(phone.ID)}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"host": settings.PhoneHost, "phones": listed,
		"relay": map[string]any{"address": settings.RelayAddress, "connected": settings.RelayAddress != "" && s.relay.state()},
	})
	return nil
}

func (s *Server) setPhoneAccess(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Enabled bool `json:"enabled"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	host := ""
	if request.Enabled {
		var err error
		if host, err = s.phones.network.Host(r.Context()); err == nil {
			err = s.phones.network.Serve(r.Context(), s.phones.port)
		}
		if err != nil {
			return &apiError{Status: http.StatusBadGateway, Code: "tailscale", Message: err.Error()}
		}
	}
	// Saved before Tailscale stops, so that a failure there never leaves the phones with access.
	if _, err := s.store.UpdateSettings(r.Context(), func(settings *domain.Settings) error {
		settings.PhoneHost = host
		return nil
	}); err != nil {
		return err
	}
	if !request.Enabled {
		s.phones.disconnect("")
		if err := s.phones.network.Stop(r.Context()); err != nil && !errors.Is(err, tailscale.ErrMissing) {
			s.logger.Warn("Tailscale still offers the port, which now refuses everything", "error", err)
		}
	}
	return s.phoneStatus(w, r)
}

func (s *Server) createPairingCode(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	if settings.PhoneHost == "" {
		return badRequest("turn on the access from the phone first")
	}
	code, ends := s.phones.newCode()
	writeJSON(w, http.StatusCreated, map[string]any{"code": code, "expires_at": ends.UTC(), "url": "https://" + settings.PhoneHost + "/pair"})
	return nil
}

func (s *Server) deletePhone(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DeletePhone(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	s.phones.disconnect(r.PathValue("id"))
	if err := s.relay.vault.Delete(phoneSecretPrefix + r.PathValue("id")); err != nil {
		s.logger.Warn("the secret of a removed phone is still in the vault", "error", err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// phoneMux sends what a phone may do to the handler, and refuses the rest.
func (s *Server) phoneMux(handler http.HandlerFunc) *http.ServeMux {
	mux := http.NewServeMux()
	for _, route := range phoneRoutes {
		mux.HandleFunc(route, handler)
	}
	mux.HandleFunc("/api/", s.answer(func(http.ResponseWriter, *http.Request) error { return errPhoneRoute }))
	return mux
}

// PhoneHandler answers the port that Tailscale offers to the phones.
func (s *Server) PhoneHandler() http.Handler {
	mux := s.phoneMux(s.answer(s.servePhone))
	mux.HandleFunc("GET /api/ws", s.answer(s.servePhone))
	mux.HandleFunc("POST /api/pair", s.answer(s.pairPhone))
	mux.HandleFunc("/auth", s.answer(func(http.ResponseWriter, *http.Request) error { return errPhoneRoute }))
	mux.Handle("/", s.mux) // The interface, which has no data of the user.
	return s.recoverPanics(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := s.checkPhoneOrigin(r); err != nil {
			s.writeError(w, r, err)
			return
		}
		setSecurityHeaders(w)
		mux.ServeHTTP(w, r)
	}))
}

func (s *Server) answer(handler handlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := handler(w, r); err != nil {
			s.writeError(w, r, err)
		}
	}
}

func (s *Server) checkPhoneOrigin(r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	if settings.PhoneHost == "" || r.Host != settings.PhoneHost {
		return errForbiddenHost
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		if parsed, err := url.Parse(origin); err != nil || parsed.Scheme != "https" || parsed.Host != settings.PhoneHost {
			return errForbiddenOrigin
		}
	}
	return nil
}

func phoneName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > maxPhoneName {
		return "", &domain.ValidationError{Field: "name", Message: "enter a name of up to 60 characters"}
	}
	return name, nil
}

func (s *Server) pairPhone(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	name, err := phoneName(request.Name)
	if err != nil {
		return err
	}
	if !s.phones.useCode(request.Code) {
		return errWrongCode
	}
	token := rand.Text()
	phone := domain.Phone{ID: domain.NewID(), Name: name, CreatedAt: time.Now().UTC()}
	if err := s.store.CreatePhone(r.Context(), phone, hashToken(token)); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{Name: phoneCookieName, Value: token, Path: "/", MaxAge: int(phoneCookieAge.Seconds()), HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode})
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) servePhone(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(phoneCookieName)
	if err != nil {
		return errUnpaired
	}
	hash := hashToken(cookie.Value)
	phoneID, err := s.store.PhoneByToken(r.Context(), hash)
	if err != nil {
		return err
	}
	if phoneID == "" {
		return errUnpaired
	}
	ctx, done := s.phones.track(r.Context(), phoneID)
	defer done()
	// Asked again after tracking, so that a phone removed in between does not stay connected.
	if phoneID, err = s.store.PhoneByToken(ctx, hash); err != nil || phoneID == "" {
		return errors.Join(err, errUnpaired)
	}
	s.mux.ServeHTTP(w, r.WithContext(context.WithValue(ctx, phoneKey{}, phoneID)))
	return nil
}
