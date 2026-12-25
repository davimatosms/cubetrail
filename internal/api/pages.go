package api

import (
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
)

type pageResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	AgentID   string    `json:"agent_id"`
	OwnerID   string    `json:"owner_id"`
	ThreadID  string    `json:"thread_id"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *Server) registerPageRoutes() {
	s.handle("GET /api/pages", s.listPages)
	s.handle("DELETE /api/pages/{id}", s.deletePage)
}

func (s *Server) listPages(w http.ResponseWriter, r *http.Request) error {
	pages, err := s.store.Pages(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": mapSlice(pages, func(page domain.Page) pageResponse { return pageResponse(page) })})
	return nil
}

func (s *Server) deletePage(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DeletePage(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	s.hub.Publish(events.Event{Type: events.PagesUpdated, Payload: struct{}{}})
	w.WriteHeader(http.StatusNoContent)
	return nil
}
