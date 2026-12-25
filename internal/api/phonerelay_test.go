package api

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/relay"
)

// relayPhone is a phone written only from the protocol, without the code of the computer.
type relayPhone struct {
	t              *testing.T
	socket         *websocket.Conn
	seal, open     cipher.AEAD
	sealed, opened uint64
}

func dialRelay(t *testing.T, address, room, id string, secret []byte) (*relayPhone, error) {
	t.Helper()
	socket, _, err := websocket.Dial(t.Context(), address+"/relay/phone/"+room, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { socket.CloseNow() })
	socket.SetReadLimit(2 << 20)
	private, _ := ecdh.P256().GenerateKey(rand.Reader)
	hello := append([]byte(id), private.PublicKey().Bytes()...)
	if err := socket.Write(t.Context(), websocket.MessageBinary, hello); err != nil {
		t.Fatal(err)
	}
	_, reply, err := socket.Read(t.Context())
	if err != nil {
		return nil, err
	}
	other, err := ecdh.P256().NewPublicKey(reply)
	if err != nil {
		t.Fatal(err)
	}
	shared, _ := private.ECDH(other)
	keys, _ := hkdf.Key(sha256.New, shared, secret, "cubetrail phone v1"+string(hello)+string(reply), 64)
	newCipher := func(key []byte) cipher.AEAD {
		block, _ := aes.NewCipher(key)
		sealer, _ := cipher.NewGCM(block)
		return sealer
	}
	return &relayPhone{t: t, socket: socket, seal: newCipher(keys[:32]), open: newCipher(keys[32:])}, nil
}

func count(counter *uint64) []byte {
	nonce := binary.BigEndian.AppendUint64(make([]byte, 4, 12), *counter)
	*counter++
	return nonce
}

func (p *relayPhone) send(message string) {
	p.t.Helper()
	frame := p.seal.Seal(nil, count(&p.sealed), append([]byte{0}, message...), nil)
	if err := p.socket.Write(p.t.Context(), websocket.MessageBinary, frame); err != nil {
		p.t.Fatal(err)
	}
}

func (p *relayPhone) read() (computerMessage, error) {
	p.t.Helper()
	_, frame, err := p.socket.Read(p.t.Context())
	if err != nil {
		return computerMessage{}, err
	}
	content, err := p.open.Open(nil, count(&p.opened), frame, nil)
	if err != nil {
		p.t.Fatal(err)
	}
	var message computerMessage
	if err := json.Unmarshal(content[1:], &message); err != nil {
		p.t.Fatal(err)
	}
	return message, nil
}

func (p *relayPhone) request(request string) computerMessage {
	p.t.Helper()
	p.send(request)
	message, err := p.read()
	if err != nil {
		p.t.Fatal(err)
	}
	return message
}

func newRelayedServer(t *testing.T) (server *Server, address string) {
	t.Helper()
	server, _ = newServerWithStore(t)
	mux := http.NewServeMux()
	(&relay.Server{}).Register(mux)
	web := httptest.NewServer(mux)
	t.Cleanup(web.Close)
	t.Cleanup(server.relay.close)
	if response := respond(server, newRequest("PUT", "/api/phone/relay", `{"address":"`+web.URL+`/"}`)); response.Code != 200 {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	waitUntil(t, "the relay to connect", server.relay.state)
	return server, web.URL
}

func waitUntil(t *testing.T, what string, isDone func() bool) {
	t.Helper()
	for end := time.Now().Add(5 * time.Second); !isDone(); time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatalf("waited too long for %s", what)
		}
	}
}

// scanQR returns what the code on the screen carries.
func scanQR(t *testing.T, server *Server) (room, id string, secret []byte) {
	t.Helper()
	response := respond(server, newRequest("POST", "/api/phone/qr", ""))
	var code struct{ Rows []string }
	if err := json.Unmarshal(response.Body.Bytes(), &code); err != nil || response.Code != 201 || len(code.Rows) < 21 || len(code.Rows) != len(code.Rows[0]) {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	key, err := server.relaySecret()
	if err != nil {
		t.Fatal(err)
	}
	return relay.RoomOf(key), server.relay.pending.id, server.relay.pending.secret
}

func TestPhonePairsByQRAndTalksThroughTheRelay(t *testing.T) {
	server, address := newRelayedServer(t)
	room, id, secret := scanQR(t, server)
	phone, err := dialRelay(t, address, room, id, secret)
	if err != nil {
		t.Fatal(err)
	}
	if answer := phone.request(`{"id":1,"method":"GET","path":"/api/agents"}`); answer.Status != 401 {
		t.Fatalf("read before pairing: %d %s", answer.Status, answer.Body)
	}
	if answer := phone.request(`{"id":2,"method":"POST","path":"/api/pair","body":"{\"name\":\"\"}"}`); answer.Status != 400 {
		t.Fatalf("empty name: %d %s", answer.Status, answer.Body)
	}
	if answer := phone.request(`{"id":3,"method":"POST","path":"/api/pair","body":"{\"name\":\"My phone\"}"}`); answer.Status != 204 {
		t.Fatalf("%d %s", answer.Status, answer.Body)
	}
	if answer := phone.request(`{"id":4,"method":"GET","path":"/api/agents"}`); answer.ID != 4 || answer.Status != 200 || !strings.HasPrefix(answer.Type, "application/json") {
		t.Fatalf("%+v", answer)
	}
	for _, path := range []string{"/api/settings", "/api/phone", "/api/ws", "/api/../api/settings", "/auth", "//evil/api/agents", "http://evil/api/agents"} {
		if answer := phone.request(`{"id":5,"method":"GET","path":"` + path + `"}`); answer.Status < 300 {
			t.Errorf("%s: %d", path, answer.Status)
		}
	}
	server.hub.Publish(events.Event{Type: events.QueueUpdated, ThreadID: "t1"})
	if message, err := phone.read(); err != nil || !strings.Contains(string(message.Event), `"t1"`) {
		t.Fatalf("event=%s err=%v", message.Event, err)
	}
	if answer := phone.request(`{"command":{"type":"nothing"}}`); !strings.Contains(string(answer.Event), "unknown command") {
		t.Errorf("%s", answer.Event)
	}
	if status := respond(server, newRequest("GET", "/api/phone", "")).Body.String(); !strings.Contains(status, `"connected":true}]`) || strings.Contains(status, base64.RawURLEncoding.EncodeToString(secret)) {
		t.Errorf("%s", status)
	}

	// Comes back with the same secret, and loses the access when removed.
	again, err := dialRelay(t, address, room, id, secret)
	if err != nil {
		t.Fatal(err)
	}
	if answer := again.request(`{"id":6,"method":"GET","path":"/api/threads?agent_id=x"}`); answer.ID != 6 {
		t.Fatalf("%+v", answer)
	}
	if response := respond(server, newRequest("DELETE", "/api/phones/"+id, "")); response.Code != 204 {
		t.Fatalf("%d %s", response.Code, response.Body)
	}
	for _, removed := range []*relayPhone{phone, again} {
		if _, err := removed.read(); websocket.CloseStatus(err) != relay.CloseRefused {
			t.Errorf("removed phone: %v", err)
		}
	}
	if _, err := dialRelay(t, address, room, id, secret); websocket.CloseStatus(err) != relay.CloseRefused {
		t.Errorf("removed phone came back: %v", err)
	}
}

func TestQRWorksOnceAndEnds(t *testing.T) {
	server, address := newRelayedServer(t)
	room, id, secret := scanQR(t, server)
	first, err := dialRelay(t, address, room, id, secret)
	if err != nil {
		t.Fatal(err)
	}
	second, err := dialRelay(t, address, room, id, secret)
	if err != nil {
		t.Fatal(err)
	}
	const pair = `{"id":1,"method":"POST","path":"/api/pair","body":"{\"name\":\"Phone\"}"}`
	if answer := first.request(pair); answer.Status != 204 {
		t.Fatalf("%d %s", answer.Status, answer.Body)
	}
	if answer := second.request(pair); answer.Status != 403 {
		t.Errorf("the code worked twice: %d", answer.Status)
	}

	room, id, secret = scanQR(t, server)
	server.relay.mu.Lock()
	server.relay.pending.ends = time.Now().Add(-time.Second)
	server.relay.mu.Unlock()
	if _, err := dialRelay(t, address, room, id, secret); websocket.CloseStatus(err) != relay.CloseRefused {
		t.Errorf("old code: %v", err)
	}
}

func TestRelayAddressIsChecked(t *testing.T) {
	server, _ := newServerWithStore(t)
	if response := respond(server, newRequest("PUT", "/api/phone/relay", `{"address":"http://relay.example.com"}`)); response.Code != 400 {
		t.Errorf("%d %s", response.Code, response.Body)
	}
	if response := respond(server, newRequest("POST", "/api/phone/qr", "")); response.Code != 400 {
		t.Errorf("%d %s", response.Code, response.Body)
	}
}

func TestPhonesAreOffByDefault(t *testing.T) {
	server := newTestServer(Options{})
	for _, route := range []string{"GET /api/phone", "PUT /api/phone/relay", "POST /api/phone/qr", "POST /api/phone/code"} {
		method, path, _ := strings.Cut(route, " ")
		if response := respond(server, newRequest(method, path, `{}`)); response.Code != 404 {
			t.Errorf("%s: %d", route, response.Code)
		}
	}
}
