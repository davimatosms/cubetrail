package api

import "net/http"

func (s *Server) registerVersionRoutes() { s.handle("GET /api/version", s.getVersion) }

// getVersion also says whether there is a newer version. Not knowing is not an error for the user.
func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) error {
	newer, err := s.updates.Newer(r.Context())
	if err != nil {
		s.logger.Info("could not check for updates", "error", err)
	}
	writeJSON(w, http.StatusOK, map[string]any{"version": s.updates.Current, "newer": newer})
	return nil
}
