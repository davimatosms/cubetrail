package claudecode

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

const maxCallBytes = 16 << 20

// toolServer is a small MCP server that lives as long as one run. Its random token keeps
// other programs on the computer from using the agent's tools.
type toolServer struct {
	address string
	token   string
	tools   []llm.ToolSpec
	handler llm.LoopHandler
	run     context.Context // Ends with the run, unlike the context of each request.
	fail    context.CancelCauseFunc
	http    *http.Server

	mu        sync.Mutex
	announced map[string]chan struct{} // By call ID, closed when its answer was handled.
}

func startToolServer(ctx context.Context, fail context.CancelCauseFunc, tools []llm.ToolSpec, handler llm.LoopHandler) (*toolServer, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("open port for Claude Code: %w", err)
	}
	server := &toolServer{
		address: "http://" + listener.Addr().String() + "/mcp", token: rand.Text(), tools: tools, handler: handler,
		run: ctx, fail: fail, announced: map[string]chan struct{}{},
	}
	server.http = &http.Server{Handler: server, ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = server.http.Serve(listener) }() // Always ends with ErrServerClosed.
	return server, nil
}

func (s *toolServer) close() { _ = s.http.Close() }

// announcement returns the channel of a call, whoever asks for it first.
func (s *toolServer) announcement(callID string) chan struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.announced[callID] == nil {
		s.announced[callID] = make(chan struct{})
	}
	return s.announced[callID]
}

// announce lets the tools of an answer run.
func (s *toolServer) announce(calls []domain.ToolCall) {
	for _, call := range calls {
		close(s.announcement(call.ID))
	}
}

type rpcRequest struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcReply struct {
	Version string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// ServeHTTP implements the parts of MCP that Claude Code uses.
func (s *toolServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed) // There is no stream of our own to follow.
		return
	}
	var request rpcRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCallBytes)).Decode(&request); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if len(request.ID) == 0 {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	reply := rpcReply{Version: "2.0", ID: request.ID}
	result, err := s.answer(request)
	if err != nil {
		reply.Error = &rpcError{Code: -32603, Message: err.Error()}
	} else {
		reply.Result = result
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(reply) // The program is gone; there is no one left to tell.
}

func (s *toolServer) answer(request rpcRequest) (any, error) {
	switch request.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		if err := json.Unmarshal(request.Params, &params); err != nil {
			return nil, err
		}
		return map[string]any{
			"protocolVersion": params.ProtocolVersion, "capabilities": map[string]any{"tools": map[string]any{}},
			"serverInfo": map[string]string{"name": serverName, "version": "1"},
		}, nil
	case "ping":
		return map[string]any{}, nil
	case "tools/list":
		type tool struct {
			Name        string          `json:"name"`
			Description string          `json:"description"`
			InputSchema json.RawMessage `json:"inputSchema"`
			Meta        map[string]bool `json:"_meta,omitempty"`
		}
		list := []tool{}
		for _, spec := range s.tools {
			entry := tool{Name: spec.Name, Description: spec.Description, InputSchema: spec.Schema}
			if !spec.OnDemand {
				entry.Meta = map[string]bool{"anthropic/alwaysLoad": true}
			}
			list = append(list, entry)
		}
		return map[string]any{"tools": list}, nil
	case "tools/call":
		return s.useTool(request.Params)
	default:
		return nil, fmt.Errorf("unknown method: %s", request.Method)
	}
}

func (s *toolServer) useTool(raw json.RawMessage) (any, error) {
	var params struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
		Meta      struct {
			ToolUseID string `json:"claudecode/toolUseId"`
		} `json:"_meta"`
	}
	if err := json.Unmarshal(raw, &params); err != nil {
		return nil, err
	}
	if params.Meta.ToolUseID == "" {
		return nil, fmt.Errorf("call without identification")
	}
	if len(params.Arguments) == 0 {
		params.Arguments = json.RawMessage("{}")
	}
	// Claude Code may run a tool before it reports the end of the answer that asked for it.
	select {
	case <-s.announcement(params.Meta.ToolUseID):
	case <-s.run.Done():
		return nil, s.run.Err()
	}
	output, err := s.handler.UseTool(s.run, domain.ToolCall{ID: params.Meta.ToolUseID, Name: params.Name, Arguments: params.Arguments})
	if err != nil {
		s.fail(err)
		return nil, err
	}
	return map[string]any{"content": []map[string]string{{"type": "text", "text": output.Text}}, "isError": output.Failed}, nil
}
