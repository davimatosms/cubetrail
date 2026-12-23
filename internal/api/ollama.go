package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/ollama"
)

func (s *Server) registerOllamaRoutes() {
	s.handle("GET /api/ollama", s.getOllamaStatus)
	s.handle("POST /api/ollama/install", s.installOllama)
	s.handle("GET /api/ollama/models", s.listOllamaModels)
	// Model names contain slashes and colons, so they never go in the path.
	s.handle("POST /api/ollama/models/delete", s.deleteOllamaModel)
	s.handle("GET /api/ollama/downloads", s.listOllamaDownloads)
	s.handle("POST /api/ollama/downloads", s.startOllamaDownload)
	s.handle("POST /api/ollama/downloads/cancel", s.cancelOllamaDownload)
}

func (s *Server) getOllamaStatus(w http.ResponseWriter, r *http.Request) error {
	writeJSON(w, http.StatusOK, s.ollama.Status(r.Context()))
	return nil
}

// installOllama opens the official download page, only after the user confirmed it.
func (s *Server) installOllama(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Confirmed bool `json:"confirmed"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if !request.Confirmed {
		return badRequest("confirme a instalação do Ollama")
	}
	if err := s.openBrowser(r.Context(), ollama.DownloadPage); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]string{"opened": ollama.DownloadPage})
	return nil
}

func (s *Server) listOllamaModels(w http.ResponseWriter, r *http.Request) error {
	models, err := s.ollama.Models(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models})
	return nil
}

func (s *Server) deleteOllamaModel(w http.ResponseWriter, r *http.Request) error {
	model, err := readModelName(w, r)
	if err != nil {
		return err
	}
	if err := s.ollama.Delete(r.Context(), model); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) listOllamaDownloads(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, map[string]any{"downloads": s.downloads.Active()})
	return nil
}

func (s *Server) startOllamaDownload(w http.ResponseWriter, r *http.Request) error {
	model, err := readModelName(w, r)
	if err != nil {
		return err
	}
	if err := s.downloads.Start(model); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}

func (s *Server) cancelOllamaDownload(w http.ResponseWriter, r *http.Request) error {
	model, err := readModelName(w, r)
	if err != nil {
		return err
	}
	if err := s.downloads.Cancel(model); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func readModelName(w http.ResponseWriter, r *http.Request) (string, error) {
	var request struct {
		Model string `json:"model"`
	}
	err := readJSON(w, r, &request)
	return request.Model, err
}
