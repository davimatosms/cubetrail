package api

import (
	"errors"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/browser"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
)

func (s *Server) registerBrowserRoutes() {
	s.handle("GET /api/threads/{id}/browser", s.showBrowserAddress)
	s.handle("POST /api/threads/{id}/browser/show", s.showBrowser)
	s.handle("DELETE /api/threads/{id}/browser", s.closeBrowser)
}

func (s *Server) showBrowserAddress(w http.ResponseWriter, r *http.Request) error {
	writeJSON(w, http.StatusOK, events.BrowserUpdatedPayload{URL: s.browser.Address(r.PathValue("id"))})
	return nil
}

func (s *Server) showBrowser(w http.ResponseWriter, r *http.Request) error {
	err := s.browser.Show(r.Context(), r.PathValue("id"))
	if errors.Is(err, browser.ErrNoPage) {
		return domain.ErrNotFound
	}
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) closeBrowser(w http.ResponseWriter, r *http.Request) error {
	if err := s.browser.CloseTab(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
