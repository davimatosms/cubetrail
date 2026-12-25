package api

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"rsc.io/qr"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/relay"
	"github.com/davimatosms/cubetrail/internal/secrets"
)

const (
	relaySecretName   = "phone-relay"
	phoneSecretPrefix = "phone-"
	maxPhoneRequests  = 8
	// maxPhoneAnswer keeps one file from filling the queue of the relay.
	maxPhoneAnswer = 8 << 20
)

var errPhoneAnswer = &apiError{Status: http.StatusRequestEntityTooLarge, Code: "computer_only", Message: "this file is too large for the phone, open it on the computer"}

// credentialVault keeps the secrets of the phones and of the relay.
type credentialVault interface {
	Set(name, secret string) error
	Get(name string) (string, error)
	Delete(name string) error
}

// phoneRelay keeps the connection with the relay and the QR code that is waiting for a phone.
type phoneRelay struct {
	vault credentialVault

	mu          sync.Mutex
	stop        func() // Nil when there is no connection to keep.
	isConnected bool
	pending     *pendingPhone

	changing sync.Mutex // Only one change of address at a time.
}

type pendingPhone struct {
	id     string
	secret []byte
	ends   time.Time
}

// phoneMessage is what a phone sends inside the encrypted channel: a request or a command.
type phoneMessage struct {
	ID      int             `json:"id"`
	Method  string          `json:"method"`
	Path    string          `json:"path"`
	Body    string          `json:"body"`
	Command json.RawMessage `json:"command"`
}

// computerMessage is an answer to a request, or an event.
type computerMessage struct {
	ID     int             `json:"id,omitempty"`
	Status int             `json:"status,omitempty"`
	Type   string          `json:"type,omitempty"`
	Body   []byte          `json:"body,omitempty"`
	Event  json.RawMessage `json:"event,omitempty"`
}

func (p *phoneRelay) state() (isConnected bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.isConnected
}

func (p *phoneRelay) newPending() pendingPhone {
	secret := make([]byte, relay.KeySize)
	_, _ = rand.Read(secret) // Never fails.
	p.mu.Lock()
	defer p.mu.Unlock()
	p.pending = &pendingPhone{id: domain.NewID(), secret: secret, ends: time.Now().Add(pairingCodeLife)}
	return *p.pending
}

func (p *phoneRelay) pendingSecret(phoneID string) []byte {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pending == nil || p.pending.id != phoneID || time.Now().After(p.pending.ends) {
		return nil
	}
	return p.pending.secret
}

// usePending accepts a QR code once.
func (p *phoneRelay) usePending(phoneID string) bool {
	if p.pendingSecret(phoneID) == nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.pending == nil || p.pending.id != phoneID {
		return false
	}
	p.pending = nil
	return true
}

func (p *phoneRelay) close() {
	p.mu.Lock()
	stop := p.stop
	p.stop, p.pending = nil, nil
	p.mu.Unlock()
	if stop != nil {
		stop()
	}
}

func (s *Server) registerPhoneRelayRoutes() {
	s.handle("PUT /api/phone/relay", s.setPhoneRelay)
	s.handle("POST /api/phone/qr", s.createPhoneQR)
}

func (s *Server) setPhoneRelay(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Address string `json:"address"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	address := strings.TrimSuffix(strings.TrimSpace(request.Address), "/")
	if address != "" {
		if err := relay.CheckAddress(address); err != nil {
			return &domain.ValidationError{Field: "address", Message: err.Error()}
		}
	}
	s.relay.changing.Lock()
	defer s.relay.changing.Unlock()
	if _, err := s.store.UpdateSettings(r.Context(), func(settings *domain.Settings) error {
		settings.RelayAddress = address
		return nil
	}); err != nil {
		return err
	}
	if err := s.connectRelay(r.Context()); err != nil {
		return err
	}
	return s.phoneStatus(w, r)
}

// connectRelay replaces the connection by one with the address of the settings.
func (s *Server) connectRelay(ctx context.Context) error {
	s.relay.close()
	settings, err := s.store.Settings(ctx)
	if err != nil || settings.RelayAddress == "" {
		return err
	}
	secret, err := s.relaySecret()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	ended := make(chan struct{})
	client := &relay.Client{Address: settings.RelayAddress, Secret: secret, Serve: s.serveRelayedPhone, OnChange: func(isConnected bool) {
		s.relay.mu.Lock()
		defer s.relay.mu.Unlock()
		s.relay.isConnected = isConnected
	}}
	s.relay.mu.Lock()
	defer s.relay.mu.Unlock()
	s.relay.stop = func() { cancel(); <-ended }
	go func() {
		defer close(ended)
		client.Run(ctx)
	}()
	return nil
}

func (s *Server) relaySecret() (string, error) {
	secret, err := s.relay.vault.Get(relaySecretName)
	if errors.Is(err, secrets.ErrNotFound) {
		secret = rand.Text() + rand.Text()
		err = s.relay.vault.Set(relaySecretName, secret)
	}
	return secret, err
}

func (s *Server) createPhoneQR(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	if settings.RelayAddress == "" {
		return badRequest("enter the address of the relay first")
	}
	secret, err := s.relaySecret()
	if err != nil {
		return err
	}
	pending := s.relay.newPending()
	// After the #, which browsers never send to the server.
	address := settings.RelayAddress + "/pair#" + strings.Join([]string{relay.RoomOf(secret), pending.id, base64.RawURLEncoding.EncodeToString(pending.secret)}, ".")
	code, err := qr.Encode(address, qr.M)
	if err != nil {
		return err
	}
	rows := make([]string, code.Size)
	for y := range rows {
		row := make([]byte, code.Size)
		for x := range row {
			row[x] = '0'
			if code.Black(x, y) {
				row[x] = '1'
			}
		}
		rows[y] = string(row)
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusCreated, map[string]any{"rows": rows, "expires_at": pending.ends.UTC()})
	return nil
}

// secretOfPhone finds a paired phone, or the one that the QR code on the screen expects.
func (s *Server) secretOfPhone(ctx context.Context, phoneID string) ([]byte, error) {
	if secret := s.relay.pendingSecret(phoneID); secret != nil {
		return secret, nil
	}
	// The database first, because the id comes from outside and the vault takes any name.
	isPaired, err := s.isPairedPhone(ctx, phoneID)
	if err != nil {
		return nil, err
	}
	if !isPaired {
		return nil, relay.ErrRefused
	}
	encoded, err := s.relay.vault.Get(phoneSecretPrefix + phoneID)
	if errors.Is(err, secrets.ErrNotFound) {
		return nil, relay.ErrRefused // Paired by Tailscale.
	}
	if err != nil {
		return nil, err
	}
	return base64.RawURLEncoding.DecodeString(encoded)
}

func (s *Server) isPairedPhone(ctx context.Context, phoneID string) (bool, error) {
	phones, err := s.store.Phones(ctx)
	if err != nil {
		return false, err
	}
	for _, phone := range phones {
		if subtle.ConstantTimeCompare([]byte(phone.ID), []byte(phoneID)) == 1 {
			return true, nil
		}
	}
	return false, nil
}

// serveRelayedPhone answers one phone until it leaves or loses its access.
func (s *Server) serveRelayedPhone(ctx context.Context, connection *relay.Phone) error {
	phoneID, channel, err := connection.Handshake(func(id string) ([]byte, error) { return s.secretOfPhone(ctx, id) })
	if err != nil {
		if !errors.Is(err, relay.ErrRefused) && ctx.Err() == nil {
			s.logger.Warn("a phone could not connect", "error", err)
		}
		return err
	}
	session := &relayedPhone{connection: connection, channel: channel}
	isPending := s.relay.pendingSecret(phoneID) != nil
	if isPending {
		if err := s.pairRelayedPhone(ctx, session, phoneID); err != nil {
			return err
		}
	}
	tracked, done := s.phones.track(ctx, phoneID)
	defer done()
	// Asked after tracking, so that a phone removed in between does not stay connected.
	if isPaired, err := s.isPairedPhone(ctx, phoneID); err != nil || !isPaired {
		return errors.Join(err, relay.ErrRefused)
	}
	err = s.serveSession(context.WithValue(tracked, phoneKey{}, phoneID), session)
	if ctx.Err() == nil {
		if isPaired, lookupErr := s.isPairedPhone(ctx, phoneID); lookupErr == nil && !isPaired {
			return relay.ErrRefused
		}
	}
	return err
}

// relayedPhone reads and writes whole messages. Frames must leave in the order they are sealed.
type relayedPhone struct {
	connection *relay.Phone
	channel    *relay.Channel
	writing    sync.Mutex
}

func (p *relayedPhone) read(ctx context.Context) (phoneMessage, error) {
	for {
		frame, err := p.connection.Read(ctx)
		if err != nil {
			return phoneMessage{}, err
		}
		content, err := p.channel.Open(frame)
		if err != nil {
			return phoneMessage{}, relay.ErrRefused // The phone does not have the secret.
		}
		if content == nil {
			continue
		}
		var message phoneMessage
		if err := json.Unmarshal(content, &message); err != nil {
			return phoneMessage{}, err
		}
		return message, nil
	}
}

func (p *relayedPhone) write(message computerMessage) error {
	content, err := json.Marshal(message)
	if err != nil {
		return err
	}
	p.writing.Lock()
	defer p.writing.Unlock()
	for _, frame := range p.channel.Seal(content) {
		if err := p.connection.Write(frame); err != nil {
			return err
		}
	}
	return nil
}

// pairRelayedPhone waits for the user to confirm on the phone. Nothing else works before that.
func (s *Server) pairRelayedPhone(ctx context.Context, session *relayedPhone, phoneID string) error {
	ctx, cancel := context.WithTimeout(ctx, pairingCodeLife)
	defer cancel()
	for {
		message, err := session.read(ctx)
		if err != nil {
			return err
		}
		if message.Command != nil {
			continue
		}
		isPaired := false
		answer := s.answerPhone(ctx, message, s.answer(func(w http.ResponseWriter, r *http.Request) error {
			if r.Method != http.MethodPost || r.URL.Path != "/api/pair" {
				return errUnpaired
			}
			if err := s.savePhoneOfQR(w, r, phoneID); err != nil {
				return err
			}
			isPaired = true
			return nil
		}))
		if err := session.write(answer); err != nil || isPaired {
			return err
		}
	}
}

func (s *Server) savePhoneOfQR(w http.ResponseWriter, r *http.Request, phoneID string) error {
	var request struct {
		Name string `json:"name"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	name, err := phoneName(request.Name)
	if err != nil {
		return err
	}
	secret := s.relay.pendingSecret(phoneID)
	if secret == nil || !s.relay.usePending(phoneID) {
		return errWrongCode
	}
	encoded := base64.RawURLEncoding.EncodeToString(secret)
	if err := s.relay.vault.Set(phoneSecretPrefix+phoneID, encoded); err != nil {
		return err
	}
	if err := s.store.CreatePhone(r.Context(), domain.Phone{ID: phoneID, Name: name, CreatedAt: time.Now().UTC()}, hashToken(encoded)); err != nil {
		return errors.Join(err, s.relay.vault.Delete(phoneSecretPrefix+phoneID))
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) serveSession(ctx context.Context, session *relayedPhone) error {
	subscription := s.hub.Subscribe()
	defer subscription.Cancel()
	ctx, cancel := context.WithCancel(ctx)
	var working sync.WaitGroup
	defer working.Wait()
	defer cancel()
	working.Go(func() {
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case event, open := <-subscription.Events:
				if !open || session.write(computerMessage{Event: event}) != nil {
					return
				}
			}
		}
	})

	handler := s.recoverPanics(s.phoneMux(s.mux.ServeHTTP))
	slots := make(chan struct{}, maxPhoneRequests)
	for {
		message, err := session.read(ctx)
		if err != nil {
			return err
		}
		if message.Command != nil {
			if command, err := s.runCommand(ctx, message.Command); err != nil {
				_ = session.write(computerMessage{Event: s.commandErrorEvent(command, err)})
			}
			continue
		}
		select {
		case slots <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		}
		working.Go(func() {
			defer func() { <-slots }()
			_ = session.write(s.answerPhone(ctx, message, handler)) // The reader notices a lost connection.
		})
	}
}

func (s *Server) commandErrorEvent(command Command, err error) []byte {
	return events.Encode(events.Event{
		Type:     events.CommandError,
		ThreadID: command.ThreadID,
		Payload:  events.CommandErrorPayload{Command: command.Type, Message: s.commandErrorMessage(command, err)},
	})
}

// answerPhone runs a request of the phone as if it had arrived by HTTP.
func (s *Server) answerPhone(ctx context.Context, message phoneMessage, handler http.Handler) computerMessage {
	answer := &phoneAnswer{header: http.Header{}, status: http.StatusOK}
	target, err := url.ParseRequestURI(message.Path)
	if err != nil || target.Host != "" || !strings.HasPrefix(target.Path, "/api/") {
		s.writeError(answer, &http.Request{Method: message.Method, URL: &url.URL{}}, errPhoneRoute)
		return answer.message(message.ID)
	}
	request, err := http.NewRequestWithContext(ctx, message.Method, target.String(), strings.NewReader(message.Body))
	if err != nil {
		s.writeError(answer, &http.Request{Method: message.Method, URL: target}, errPhoneRoute)
		return answer.message(message.ID)
	}
	if message.Body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	handler.ServeHTTP(answer, request)
	if answer.isTooLarge {
		answer = &phoneAnswer{header: http.Header{}, status: http.StatusOK}
		s.writeError(answer, request, errPhoneAnswer)
	}
	return answer.message(message.ID)
}

// phoneAnswer keeps an answer in memory, because it travels in one message.
type phoneAnswer struct {
	header     http.Header
	status     int
	body       bytes.Buffer
	isTooLarge bool
}

func (a *phoneAnswer) Header() http.Header    { return a.header }
func (a *phoneAnswer) WriteHeader(status int) { a.status = status }

func (a *phoneAnswer) Write(content []byte) (int, error) {
	if a.body.Len()+len(content) > maxPhoneAnswer {
		a.isTooLarge = true
		return 0, errPhoneAnswer
	}
	return a.body.Write(content)
}

func (a *phoneAnswer) message(id int) computerMessage {
	return computerMessage{ID: id, Status: a.status, Type: a.header.Get("Content-Type"), Body: a.body.Bytes()}
}
