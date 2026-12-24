package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/events"
)

func (s *Server) registerQueueRoutes() {
	s.handle("GET /api/threads/{id}/queue", s.listQueue)
	s.handle("PATCH /api/threads/{id}/queue/{message}", s.editQueued)
	s.handle("DELETE /api/threads/{id}/queue/{message}", s.dropQueued)
	s.handle("POST /api/threads/{id}/queue/{message}/send", s.sendQueuedNow)
}

func (s *Server) listQueue(w http.ResponseWriter, r *http.Request) error {
	queued, err := s.store.QueuedMessages(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, events.NewQueueUpdatedPayload(queued))
	return nil
}

func (s *Server) editQueued(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Content string `json:"content"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if err := s.runner.EditQueued(r.Context(), r.PathValue("id"), r.PathValue("message"), request.Content); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) dropQueued(w http.ResponseWriter, r *http.Request) error {
	if err := s.runner.DropQueued(r.Context(), r.PathValue("id"), r.PathValue("message")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) sendQueuedNow(w http.ResponseWriter, r *http.Request) error {
	if err := s.runner.SendQueuedNow(r.Context(), r.PathValue("id"), r.PathValue("message")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
