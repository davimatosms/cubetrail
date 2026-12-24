package api

import "net/http"

// openInstaller opens an official download page, only after the user confirmed it. The
// user finishes there, so the system checks the signature of what is installed.
func (s *Server) openInstaller(page string) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		var request struct {
			Confirmed bool `json:"confirmed"`
		}
		if err := readJSON(w, r, &request); err != nil {
			return err
		}
		if !request.Confirmed {
			return badRequest("confirm the installation")
		}
		if err := s.openBrowser(r.Context(), page); err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, map[string]string{"opened": page})
		return nil
	}
}
