package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/events"
)

func (s *Server) registerBackgroundRoutes() {
	s.handle("GET /api/threads/{id}/background", s.listBackground)
	s.handle("GET /api/threads/{id}/background/{command}/output", s.readBackground)
	s.handle("POST /api/threads/{id}/background/{command}/stop", s.stopBackground)
}

func (s *Server) listBackground(w http.ResponseWriter, r *http.Request) error {
	writeJSON(w, http.StatusOK, events.BackgroundUpdatedPayload{Commands: s.background.List(r.PathValue("id"))})
	return nil
}

func (s *Server) readBackground(w http.ResponseWriter, r *http.Request) error {
	output, err := s.background.Output(r.PathValue("id"), r.PathValue("command"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"output": output})
	return nil
}

func (s *Server) stopBackground(w http.ResponseWriter, r *http.Request) error {
	if err := s.background.Stop(r.PathValue("id"), r.PathValue("command")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
