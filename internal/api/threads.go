package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const (
	defaultMessagePage = 50
	maxMessagePage     = 200
)

type threadResponse struct {
	ID        string    `json:"id"`
	AgentID   string    `json:"agent_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func newThreadResponse(thread domain.Thread) threadResponse {
	return threadResponse{ID: thread.ID, AgentID: thread.AgentID, Title: thread.Title, CreatedAt: thread.CreatedAt, UpdatedAt: thread.UpdatedAt}
}

type messageResponse struct {
	ID           string               `json:"id"`
	Position     int64                `json:"position"`
	ThreadID     string               `json:"thread_id"`
	Role         domain.MessageRole   `json:"role"`
	AgentID      string               `json:"agent_id,omitempty"`
	Content      string               `json:"content"`
	ToolCalls    []domain.ToolCall    `json:"tool_calls,omitempty"`
	ToolCallID   string               `json:"tool_call_id,omitempty"`
	Status       domain.MessageStatus `json:"status"`
	Provider     string               `json:"provider,omitempty"`
	Model        string               `json:"model,omitempty"`
	TokensIn     int                  `json:"tokens_in"`
	TokensOut    int                  `json:"tokens_out"`
	CachedTokens int                  `json:"cached_tokens"`
	CreatedAt    time.Time            `json:"created_at"`
}

func newMessageResponse(message domain.Message) messageResponse {
	return messageResponse{
		ID: message.ID, Position: message.Position, ThreadID: message.ThreadID, Role: message.Role, AgentID: message.AgentID,
		Content: message.Content, ToolCalls: message.ToolCalls, ToolCallID: message.ToolCallID, Status: message.Status,
		Provider: message.Provider, Model: message.Model, TokensIn: message.Usage.TokensIn, TokensOut: message.Usage.TokensOut,
		CachedTokens: message.Usage.CachedTokens, CreatedAt: message.CreatedAt,
	}
}

func (s *Server) registerThreadRoutes() {
	s.handle("GET /api/threads", s.listThreads)
	s.handle("POST /api/threads", s.createThread)
	s.handle("GET /api/threads/{id}", s.getThread)
	s.handle("PATCH /api/threads/{id}", s.renameThread)
	s.handle("DELETE /api/threads/{id}", s.deleteThread)
	s.handle("GET /api/threads/{id}/messages", s.listMessages)
}

func (s *Server) listThreads(w http.ResponseWriter, r *http.Request) error {
	threads, err := s.store.Threads(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"threads": mapSlice(threads, newThreadResponse)})
	return nil
}

func (s *Server) getThread(w http.ResponseWriter, r *http.Request) error {
	thread, err := s.store.Thread(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newThreadResponse(thread))
	return nil
}

func (s *Server) createThread(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		AgentID string `json:"agent_id"`
		Title   string `json:"title"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	thread, err := domain.NewThread(request.AgentID, request.Title, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := s.store.CreateThread(r.Context(), thread); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, newThreadResponse(thread))
	return nil
}

func (s *Server) renameThread(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Title string `json:"title"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	title, err := domain.ValidateThreadTitle(request.Title)
	if err != nil {
		return err
	}
	if err := s.store.RenameThread(r.Context(), r.PathValue("id"), title); err != nil {
		return err
	}
	return s.getThread(w, r)
}

func (s *Server) deleteThread(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DeleteThread(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// listMessages returns one page, oldest first. To read further back, the client passes
// the position of the first message it has as "before".
func (s *Server) listMessages(w http.ResponseWriter, r *http.Request) error {
	before, err := queryNumber(r, "before", 0)
	if err != nil {
		return err
	}
	limit, err := queryNumber(r, "limit", defaultMessagePage)
	if err != nil {
		return err
	}
	if limit < 1 || limit > maxMessagePage {
		return badRequest("limit vai de 1 a 200")
	}
	threadID := r.PathValue("id")
	if _, err := s.store.Thread(r.Context(), threadID); err != nil {
		return err
	}
	// One extra message tells whether there is a previous page.
	messages, err := s.store.MessagesBefore(r.Context(), threadID, before, int(limit)+1)
	if err != nil {
		return err
	}
	hasMore := len(messages) > int(limit)
	if hasMore {
		messages = messages[1:]
	}
	writeJSON(w, http.StatusOK, map[string]any{"messages": mapSlice(messages, newMessageResponse), "has_more": hasMore})
	return nil
}

func queryNumber(r *http.Request, name string, fallback int64) (int64, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return fallback, nil
	}
	number, err := strconv.ParseInt(value, 10, 64)
	if err != nil || number < 0 {
		return 0, badRequest(name + " precisa ser um número positivo")
	}
	return number, nil
}
