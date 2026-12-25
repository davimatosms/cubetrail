// Package relay carries messages between a computer and the phones paired with it. Both sides
// connect to the server, which only passes encrypted frames along.
package relay

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

// Codes that close the connection of a phone, so that it can tell the user why.
const (
	CloseRefused websocket.StatusCode = 4401 // The computer does not know this phone.
	CloseOffline websocket.StatusCode = 4404 // The computer is not connected.
)

// Between the relay and the computer, a frame starts with its kind and the connection of the phone.
const (
	kindOpen byte = iota + 1
	kindData
	kindClose

	connectionSize = 16
	headerSize     = 1 + connectionSize
)

const (
	maxFrame         = maxPhoneMessage + 1024
	minSecretSize    = 32
	maxComputers     = 5000
	maxPhonesPerRoom = 10
	queuedFrames     = 64
	writeTimeout     = 20 * time.Second
	pingInterval     = 30 * time.Second
)

// Server is the relay. It keeps nothing on disk, and never logs addresses or rooms.
// shortcut: one process holds every connection, and a phone may queue 32 MB; split by room when one machine is not enough.
type Server struct {
	Logger *slog.Logger

	mu    sync.Mutex
	rooms map[string]*room
}

type room struct {
	computer *peer
	phones   map[string]*peer
}

// peer is one side of the relay. Only its own goroutine writes to the socket.
type peer struct {
	socket *websocket.Conn
	frames chan []byte
	cancel context.CancelFunc
}

// RoomOf returns the public name of the room of a computer. Knowing it does not let anyone take the room.
func RoomOf(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:16])
}

// Register adds the two doors of the relay.
func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /relay/computer", s.serveComputer)
	mux.HandleFunc("GET /relay/phone/{room}", s.servePhone)
}

func newPeer(ctx context.Context, socket *websocket.Conn) (*peer, context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	socket.SetReadLimit(maxFrame)
	return &peer{socket: socket, frames: make(chan []byte, queuedFrames), cancel: cancel}, ctx
}

// push never waits: a side that cannot keep up is disconnected, and connects again.
func (p *peer) push(frame []byte) {
	select {
	case p.frames <- frame:
	default:
		p.cancel()
	}
}

func (p *peer) write(ctx context.Context) {
	defer p.cancel()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		var err error
		select {
		case <-ctx.Done():
			return
		case frame := <-p.frames:
			err = writeFrame(ctx, p.socket, frame)
		case <-ping.C:
			err = sendPing(ctx, p.socket)
		}
		if err != nil {
			return
		}
	}
}

func writeFrame(ctx context.Context, socket *websocket.Conn, frame []byte) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return socket.Write(ctx, websocket.MessageBinary, frame)
}

func sendPing(ctx context.Context, socket *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, writeTimeout)
	defer cancel()
	return socket.Ping(ctx)
}

func (s *Server) serveComputer(w http.ResponseWriter, r *http.Request) {
	secret, isBearer := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	// A page in a browser cannot send this header, so only a program gets here.
	if !isBearer || len(secret) < minSecretSize {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	name := RoomOf(secret)
	if s.isFull(name) {
		http.Error(w, "the relay is full", http.StatusServiceUnavailable)
		return
	}
	socket, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept already answered.
	}
	defer socket.CloseNow()
	computer, ctx := newPeer(r.Context(), socket)
	defer computer.cancel()
	s.enter(name, computer)
	defer s.leave(name, computer)
	go computer.write(ctx)
	for {
		_, frame, err := socket.Read(ctx)
		if err != nil {
			return
		}
		if len(frame) < headerSize {
			return
		}
		connection := string(frame[1:headerSize])
		phone := s.phone(name, computer, connection)
		if phone == nil {
			continue
		}
		switch frame[0] {
		case kindData:
			phone.push(frame[headerSize:])
		case kindClose:
			code := websocket.StatusTryAgainLater
			if len(frame) > headerSize {
				code = CloseRefused
			}
			// Closing waits for the answer of the phone, and the other phones cannot wait for it.
			go func() {
				_ = phone.socket.Close(code, "")
				phone.cancel()
			}()
		}
	}
}

func (s *Server) servePhone(w http.ResponseWriter, r *http.Request) {
	// Accept refuses pages of other sites, by the Origin.
	socket, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer socket.CloseNow()
	phone, ctx := newPeer(r.Context(), socket)
	defer phone.cancel()
	connection := rand.Text()[:connectionSize]
	computer := s.join(r.PathValue("room"), connection, phone)
	if computer == nil {
		_ = socket.Close(CloseOffline, "offline")
		return
	}
	header := func(kind byte) []byte { return append([]byte{kind}, connection...) }
	computer.push(header(kindOpen))
	defer func() {
		s.part(r.PathValue("room"), connection)
		computer.push(header(kindClose))
	}()
	go phone.write(ctx)
	for {
		_, frame, err := socket.Read(ctx)
		if err != nil {
			return
		}
		computer.push(append(header(kindData), frame...))
	}
}

func (s *Server) isFull(name string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rooms[name] == nil && len(s.rooms) >= maxComputers
}

// enter gives the room to the newest connection of the computer, because the old one may be lost.
func (s *Server) enter(name string, computer *peer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rooms == nil {
		s.rooms = map[string]*room{}
	}
	if old := s.rooms[name]; old != nil {
		old.close()
	}
	s.rooms[name] = &room{computer: computer, phones: map[string]*peer{}}
}

func (s *Server) leave(name string, computer *peer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current := s.rooms[name]; current != nil && current.computer == computer {
		current.close()
		delete(s.rooms, name)
	}
}

func (r *room) close() {
	r.computer.cancel()
	for _, phone := range r.phones {
		phone.cancel()
	}
}

func (s *Server) join(name, connection string, phone *peer) *peer {
	s.mu.Lock()
	defer s.mu.Unlock()
	current := s.rooms[name]
	if current == nil || len(current.phones) >= maxPhonesPerRoom {
		return nil
	}
	current.phones[connection] = phone
	return current.computer
}

func (s *Server) part(name, connection string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current := s.rooms[name]; current != nil {
		delete(current.phones, connection)
	}
}

func (s *Server) phone(name string, computer *peer, connection string) *peer {
	s.mu.Lock()
	defer s.mu.Unlock()
	if current := s.rooms[name]; current != nil && current.computer == computer {
		return current.phones[connection]
	}
	return nil
}
