package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/davimatosms/cubetrail/internal/events"
)

const (
	socketWriteTimeout = 10 * time.Second
	socketPingInterval = 30 * time.Second
)

// Command is what the interface asks through the WebSocket.
type Command struct {
	Type     string          `json:"type"`
	ThreadID string          `json:"thread_id"`
	Payload  json.RawMessage `json:"payload"`
}

// commandHandler runs one kind of command. It must return quickly: long work belongs in
// the orchestrator, and its results arrive as events.
type commandHandler func(ctx context.Context, command Command) error

// serveWebSocket sends every event to the client and runs the commands it sends.
func (s *Server) serveWebSocket(w http.ResponseWriter, r *http.Request) {
	// Counted before the upgrade, while Shutdown still waits for this request.
	s.sockets.Add(1)
	defer s.sockets.Done()
	// The guard already checked the origin, with stricter rules than this library.
	socket, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
	if err != nil {
		return // Accept already answered the client.
	}
	defer socket.CloseNow()
	socket.SetReadLimit(maxBodyBytes)

	subscription := s.hub.Subscribe()
	defer subscription.Cancel()
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	replies := make(chan []byte, 16)
	go func() {
		defer cancel()
		s.readCommands(ctx, socket, replies)
	}()
	s.writeEvents(ctx, socket, subscription.Events, replies)
}

// writeEvents is the only writer of the socket. It returns when the client leaves.
func (s *Server) writeEvents(ctx context.Context, socket *websocket.Conn, published <-chan []byte, replies <-chan []byte) {
	ping := time.NewTicker(socketPingInterval)
	defer ping.Stop()
	for {
		var message []byte
		select {
		case <-ctx.Done():
			return
		case <-ping.C:
			if err := pingSocket(ctx, socket); err != nil {
				return
			}
			continue
		case event, open := <-published:
			if !open {
				socket.Close(websocket.StatusTryAgainLater, "reconnect to continue")
				return
			}
			message = event
		case message = <-replies:
		}
		if err := writeSocket(ctx, socket, message); err != nil {
			return
		}
	}
}

func pingSocket(ctx context.Context, socket *websocket.Conn) error {
	ctx, cancel := context.WithTimeout(ctx, socketWriteTimeout)
	defer cancel()
	return socket.Ping(ctx)
}

func writeSocket(ctx context.Context, socket *websocket.Conn, message []byte) error {
	ctx, cancel := context.WithTimeout(ctx, socketWriteTimeout)
	defer cancel()
	return socket.Write(ctx, websocket.MessageText, message)
}

func (s *Server) readCommands(ctx context.Context, socket *websocket.Conn, replies chan<- []byte) {
	for {
		_, data, err := socket.Read(ctx)
		if err != nil {
			return
		}
		command, err := s.runCommand(ctx, data)
		if err == nil {
			continue
		}
		reply := events.Encode(events.Event{
			Type:     events.CommandError,
			ThreadID: command.ThreadID,
			Payload:  events.CommandErrorPayload{Command: command.Type, Message: s.commandErrorMessage(command, err)},
		})
		select {
		case replies <- reply:
		case <-ctx.Done():
			return
		}
	}
}

func (s *Server) runCommand(ctx context.Context, data []byte) (Command, error) {
	var command Command
	if err := json.Unmarshal(data, &command); err != nil {
		return command, badRequest("the command is not valid JSON")
	}
	handler, known := s.commands[command.Type]
	if !known {
		return command, badRequest("unknown command")
	}
	return command, handler(ctx, command)
}

func (s *Server) commandErrorMessage(command Command, err error) string {
	if known := toAPIError(err); known != nil {
		return known.Message
	}
	s.logger.Error("internal failure", "command", command.Type, "error", err)
	return "something went wrong, check the CubeTrail log"
}

// waitForSockets gives the open connections a moment to say goodbye.
func (s *Server) waitForSockets(ctx context.Context) error {
	closed := make(chan struct{})
	go func() {
		s.sockets.Wait()
		close(closed)
	}()
	select {
	case <-closed:
		return nil
	case <-ctx.Done():
		return errors.New("WebSocket connections did not close in time")
	}
}
