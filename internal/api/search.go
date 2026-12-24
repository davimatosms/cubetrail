package api

import "net/http"

const maxFoundMessages = 20

func (s *Server) registerSearchRoutes() {
	s.handle("GET /api/search", func(w http.ResponseWriter, r *http.Request) error {
		found, err := s.store.SearchMessages(r.Context(), r.URL.Query().Get("q"), maxFoundMessages)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, map[string]any{"messages": found})
		return nil
	})
}
