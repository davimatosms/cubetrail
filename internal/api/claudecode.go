package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/claudecode"
)

func (s *Server) registerClaudeCodeRoutes() {
	s.handle("GET /api/claude-code", s.getClaudeCodeStatus)
	s.handle("GET /api/claude-code/models", s.listClaudeCodeModels)
	s.handle("GET /api/claude-code/usage", s.getClaudeCodeUsage)
	s.handle("POST /api/claude-code/login", s.startClaudeCodeLogin)
	s.handle("POST /api/claude-code/install", s.openInstaller(claudecode.InstallPage))
}

func (s *Server) getClaudeCodeStatus(w http.ResponseWriter, r *http.Request) error {
	status, err := s.claudeCode.Status(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, status)
	return nil
}

func (s *Server) listClaudeCodeModels(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, map[string]any{"models": claudecode.Models()})
	return nil
}

func (s *Server) getClaudeCodeUsage(w http.ResponseWriter, _ *http.Request) error {
	writeJSON(w, http.StatusOK, s.claudeCode.Usage())
	return nil
}

func (s *Server) startClaudeCodeLogin(w http.ResponseWriter, _ *http.Request) error {
	if err := s.claudeCode.StartLogin(); err != nil {
		return err
	}
	w.WriteHeader(http.StatusAccepted)
	return nil
}
