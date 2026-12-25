package api

import (
	"context"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
)

// serveOnLocalPort runs the real server, so the shutdown path is tested too.
func serveOnLocalPort(t *testing.T, server *Server) (address string, stop func()) {
	t.Helper()
	if server.store == nil {
		store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { store.Close() })
		server.store = store
	}
	listener, err := Listen(0)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- server.Serve(ctx, listener, nil) }()
	stopped := false
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		if err := <-done; err != nil {
			t.Error(err)
		}
	}
	t.Cleanup(stop)
	return listener.Addr().(*net.TCPAddr).String(), stop
}

func dialSocket(t *testing.T, address string) *websocket.Conn {
	t.Helper()
	socket, _, err := websocket.Dial(t.Context(), "ws://"+address+"/api/ws", &websocket.DialOptions{
		HTTPHeader: http.Header{"Authorization": {"Bearer " + testToken}},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { socket.CloseNow() })
	return socket
}

func readSocket(t *testing.T, socket *websocket.Conn) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, data, err := socket.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSocketSurvivesBadCommandsAndReceivesEvents(t *testing.T) {
	hub := events.NewHub()
	server := newTestServer(Options{Hub: hub})
	received := make(chan string, 1)
	server.commands["test.ping"] = func(_ context.Context, command Command) error {
		received <- command.ThreadID
		return nil
	}
	address, _ := serveOnLocalPort(t, server)
	first, second := dialSocket(t, address), dialSocket(t, address)

	for _, bad := range []string{`{oops`, `{"type":"nope","thread_id":"t1"}`} {
		if err := first.Write(t.Context(), websocket.MessageText, []byte(bad)); err != nil {
			t.Fatal(err)
		}
		if reply := readSocket(t, first); !strings.Contains(reply, `"command.error"`) {
			t.Fatalf("unexpected reply: %s", reply)
		}
	}
	if err := first.Write(t.Context(), websocket.MessageText, []byte(`{"type":"test.ping","thread_id":"t1"}`)); err != nil {
		t.Fatal(err)
	}
	if got := <-received; got != "t1" {
		t.Fatalf("got %q", got)
	}

	hub.Publish(events.Event{Type: events.MessageDelta, ThreadID: "t1", Payload: events.MessageDeltaPayload{MessageID: "m1", Chunk: "oi"}})
	const want = `{"type":"message.delta","thread_id":"t1","payload":{"message_id":"m1","chunk":"oi"}}`
	for _, socket := range []*websocket.Conn{first, second} {
		if got := readSocket(t, socket); got != want {
			t.Fatalf("got %s", got)
		}
	}
}

func TestShutdownClosesSockets(t *testing.T) {
	address, stop := serveOnLocalPort(t, newTestServer(Options{}))
	socket := dialSocket(t, address)
	closed := make(chan websocket.StatusCode, 1)
	go func() {
		_, _, err := socket.Read(context.Background())
		closed <- websocket.CloseStatus(err)
	}()
	stop()
	if got := <-closed; got != websocket.StatusTryAgainLater {
		t.Fatalf("close status %d", got)
	}
}

func TestSocketRequiresSession(t *testing.T) {
	address, _ := serveOnLocalPort(t, newTestServer(Options{}))
	_, response, err := websocket.Dial(t.Context(), "ws://"+address+"/api/ws", nil)
	if err == nil || response == nil || response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("got %v, %v", response, err)
	}
}
