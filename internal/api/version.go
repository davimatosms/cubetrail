package api

import (
	"errors"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/updates"
)

func (s *Server) registerVersionRoutes() {
	s.handle("GET /api/version", s.getVersion)
	s.handle("POST /api/version/download", s.downloadUpdate)
	s.handle("POST /api/version/install", s.installUpdate)
}

type newerVersion struct {
	Version    string `json:"version"`
	URL        string `json:"url"`
	CanInstall bool   `json:"can_install"`
}

// getVersion also says whether there is a newer version. Not knowing is not an error for the user.
func (s *Server) getVersion(w http.ResponseWriter, r *http.Request) error {
	release, err := s.updates.Newer(r.Context())
	if err != nil {
		s.logger.Info("could not check for updates", "error", err)
	}
	var newer *newerVersion
	if release != nil {
		newer = &newerVersion{release.Version, updates.DownloadPage, s.installer.CanInstall(*release)}
	}
	writeJSON(w, http.StatusOK, map[string]any{"version": s.updates.Current, "newer": newer, "update": s.installer.State()})
	return nil
}

func (s *Server) downloadUpdate(w http.ResponseWriter, r *http.Request) error {
	release, err := s.updates.Newer(r.Context())
	if release == nil {
		return errors.Join(updateError(updates.ErrUnavailable), err)
	}
	if err := s.installer.Download(*release); err != nil {
		return updateError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) installUpdate(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		Now bool `json:"now"`
	}
	if err := readJSON(w, r, &input); err != nil {
		return err
	}
	if err := s.installer.Install(input.Now); err != nil {
		return updateError(err)
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func updateError(err error) error {
	if errors.Is(err, updates.ErrUnavailable) || errors.Is(err, updates.ErrNotReady) {
		return &apiError{Status: http.StatusConflict, Code: "update_unavailable", Message: err.Error()}
	}
	return err
}
