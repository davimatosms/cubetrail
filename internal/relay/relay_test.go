package relay

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"
)

// dialAsPhone does what the page of the phone does.
func dialAsPhone(t *testing.T, address, room, phoneID string, secret []byte) (*websocket.Conn, *Channel, error) {
	t.Helper()
	socket, _, err := websocket.Dial(t.Context(), address+"/relay/phone/"+room, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { socket.CloseNow() })
	socket.SetReadLimit(maxFrame)
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hello := append([]byte(phoneID), private.PublicKey().Bytes()...)
	if err := socket.Write(t.Context(), websocket.MessageBinary, hello); err != nil {
		t.Fatal(err)
	}
	_, reply, err := socket.Read(t.Context())
	if err != nil {
		return socket, nil, err
	}
	fromPhone, fromComputer, err := deriveKeys(private, reply, secret, hello, reply)
	if err != nil {
		t.Fatal(err)
	}
	return socket, &Channel{seal: fromPhone, open: fromComputer}, nil
}

func startRelay(t *testing.T, serve func(context.Context, *Phone) error) (address, room string) {
	t.Helper()
	mux := http.NewServeMux()
	(&Server{}).Register(mux)
	web := httptest.NewServer(mux)
	t.Cleanup(web.Close)
	secret := strings.Repeat("s", minSecretSize)
	connected := make(chan bool, 8)
	client := &Client{Address: web.URL, Secret: secret, Serve: serve, OnChange: func(isConnected bool) { connected <- isConnected }}
	ctx, cancel := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { client.Run(ctx); close(ended) }()
	t.Cleanup(func() { cancel(); <-ended })
	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("the computer did not connect")
	}
	return web.URL, RoomOf(secret)
}

func TestMessagesCrossTheRelay(t *testing.T) {
	secret := bytes.Repeat([]byte{7}, KeySize)
	large := bytes.Repeat([]byte("a"), maxChunk+100)
	address, room := startRelay(t, func(ctx context.Context, phone *Phone) error {
		id, channel, err := phone.Handshake(func(id string) ([]byte, error) {
			if id != "phone-1" {
				return nil, ErrRefused
			}
			return secret, nil
		})
		if err != nil {
			return err
		}
		for {
			frame, err := phone.Read(ctx)
			if err != nil {
				return err
			}
			message, err := channel.Open(frame)
			if err != nil {
				return ErrRefused
			}
			for _, sealed := range channel.Seal(append([]byte(id+":"+string(message)), large...)) {
				if err := phone.Write(sealed); err != nil {
					return err
				}
			}
		}
	})

	socket, channel, err := dialAsPhone(t, address, room, "phone-1", secret)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := socket.Write(t.Context(), websocket.MessageBinary, channel.Seal([]byte("private"))[0]); err != nil {
			t.Fatal(err)
		}
		var message []byte
		for message == nil {
			_, frame, err := socket.Read(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Contains(frame, []byte("private")) {
				t.Fatal("the relay can read the message")
			}
			if message, err = channel.Open(frame); err != nil {
				t.Fatal(err)
			}
		}
		if string(message) != "phone-1:private"+string(large) {
			t.Fatalf("message of %d bytes", len(message))
		}
	}

	if _, _, err := dialAsPhone(t, address, room, "other", secret); websocket.CloseStatus(err) != CloseRefused {
		t.Errorf("unknown phone: %v", err)
	}
	socket, channel, err = dialAsPhone(t, address, room, "phone-1", bytes.Repeat([]byte{8}, KeySize))
	if err != nil {
		t.Fatal(err)
	}
	if err := socket.Write(t.Context(), websocket.MessageBinary, channel.Seal([]byte("x"))[0]); err != nil {
		t.Fatal(err)
	}
	if _, _, err := socket.Read(t.Context()); websocket.CloseStatus(err) != CloseRefused {
		t.Errorf("wrong secret: %v", err)
	}
	if _, _, err := dialAsPhone(t, address, "no-room", "phone-1", secret); websocket.CloseStatus(err) != CloseOffline {
		t.Errorf("computer offline: %v", err)
	}
}

func TestChannelRefusesRepeatedAndChangedFrames(t *testing.T) {
	secret := bytes.Repeat([]byte{7}, KeySize)
	private, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hello := append([]byte("phone"), private.PublicKey().Bytes()...)
	computer, reply, err := Accept(hello, secret)
	if err != nil {
		t.Fatal(err)
	}
	fromPhone, fromComputer, err := deriveKeys(private, reply, secret, hello, reply)
	if err != nil {
		t.Fatal(err)
	}
	phone := &Channel{seal: fromPhone, open: fromComputer}
	first := phone.Seal([]byte("one"))[0]
	if message, err := computer.Open(first); err != nil || string(message) != "one" {
		t.Fatalf("message=%q err=%v", message, err)
	}
	if _, err := computer.Open(first); err == nil {
		t.Error("accepted a repeated frame")
	}
	second := phone.Seal([]byte("two"))[0]
	second[0] ^= 1
	if _, err := computer.Open(second); err == nil {
		t.Error("accepted a changed frame")
	}
}

func TestCheckAddress(t *testing.T) {
	for address, isValid := range map[string]bool{
		"https://phone.example.com": true, "http://127.0.0.1:4830": true, "http://localhost:4830": true,
		"http://phone.example.com": false, "https://a@b.com": false, "https://b.com/x": false, "ftp://b.com": false, "": false,
	} {
		if err := CheckAddress(address); (err == nil) != isValid {
			t.Errorf("%q: %v", address, err)
		}
	}
}

func TestPageIsMarkedForTheRelay(t *testing.T) {
	page, err := Page(fstest.MapFS{"index.html": {Data: []byte(`<!doctype html><html lang="en">`)}, "assets/a.js": {Data: []byte("1")}})
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]struct {
		status int
		body   string
	}{"/pair": {200, "data-relay"}, "/": {200, "data-relay"}, "/assets/a.js": {200, "1"}, "/missing.js": {404, ""}} {
		response := httptest.NewRecorder()
		page.ServeHTTP(response, httptest.NewRequest("GET", path, nil))
		if response.Code != want.status || !strings.Contains(response.Body.String(), want.body) || response.Header().Get("Content-Security-Policy") == "" {
			t.Errorf("%s: %d %s", path, response.Code, response.Body)
		}
	}
}
