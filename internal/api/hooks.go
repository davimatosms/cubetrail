package api

import (
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/hooks"
)

type hookResponse struct {
	ID      string            `json:"id"`
	Moment  domain.HookMoment `json:"moment"`
	Tool    string            `json:"tool"`
	Command string            `json:"command"`
}

func newHookResponse(hook domain.Hook) hookResponse {
	return hookResponse{hook.ID, hook.Moment, hook.Tool, hook.Command}
}

func (s *Server) registerHookRoutes() {
	s.handle("GET /api/hooks", s.listHooks)
	s.handle("POST /api/hooks", s.createHook)
	s.handle("DELETE /api/hooks/{id}", s.deleteHook)
	s.handle("PUT /api/project-hooks/trust", s.trustProjectHooks)
	s.handle("DELETE /api/project-hooks/trust", s.distrustProjectHooks)
}

func (s *Server) listHooks(w http.ResponseWriter, r *http.Request) error {
	own, err := s.store.Hooks(r.Context())
	if err != nil {
		return err
	}
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	project, err := s.hooks.Project(r.Context(), settings.ProjectDir)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"hooks": mapSlice(own, newHookResponse),
		"project": map[string]any{
			"file": hooks.ProjectFile, "status": project.Status, "digest": project.Digest, "error": project.Error, "hooks": mapSlice(project.Hooks, newHookResponse),
		},
	})
	return nil
}

func (s *Server) createHook(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Moment  domain.HookMoment `json:"moment"`
		Tool    string            `json:"tool"`
		Command string            `json:"command"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	hook, err := domain.NewHook(request.Moment, request.Tool, request.Command, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := s.store.CreateHook(r.Context(), hook); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, newHookResponse(hook))
	return nil
}

func (s *Server) deleteHook(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DeleteHook(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// trustProjectHooks receives the digest that the user saw, because the file may have changed since.
func (s *Server) trustProjectHooks(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Digest string `json:"digest"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	project, err := s.hooks.Project(r.Context(), settings.ProjectDir)
	if err != nil {
		return err
	}
	if project.Digest == "" || project.Digest != request.Digest {
		return &domain.ValidationError{Field: "digest", Message: "the file changed. Read the hooks again before trusting them"}
	}
	if err := s.store.TrustHooks(r.Context(), settings.ProjectDir, request.Digest); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) distrustProjectHooks(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	if err := s.store.TrustHooks(r.Context(), settings.ProjectDir, ""); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
