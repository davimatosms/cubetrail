package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

type projectListResponse struct {
	ID string `json:"id"`
	projectResponse
	Current bool `json:"current"`
}

func (s *Server) registerProjectRoutes() {
	s.handle("GET /api/projects", s.listProjects)
	s.handle("POST /api/projects/{id}/select", s.selectProject)
	s.handle("PUT /api/projects/{id}", s.moveProject)
	s.handle("DELETE /api/projects/{id}", s.removeProject)
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) error {
	projects, err := s.store.Projects(r.Context())
	if err != nil {
		return err
	}
	current, err := s.store.CurrentProject(r.Context())
	if err != nil {
		return err
	}
	list := []projectListResponse{}
	for _, project := range projects {
		details, err := s.describeProject(r.Context(), project.Dir)
		if err != nil {
			return err
		}
		details.Dir = project.Dir
		list = append(list, projectListResponse{ID: project.ID, projectResponse: details, Current: project.ID == current.ID})
	}
	writeJSON(w, http.StatusOK, map[string]any{"projects": list})
	return nil
}

func (s *Server) selectProject(w http.ResponseWriter, r *http.Request) error {
	return s.answerProjectChange(w, s.store.SelectProject(r.Context(), r.PathValue("id")))
}

// moveProject is for a folder that the user moved or renamed.
func (s *Server) moveProject(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Dir string `json:"dir"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	dir, err := workspace.ResolveProject(request.Dir, s.dataDir)
	if err != nil {
		return err
	}
	if err := s.requireIdleProject(r); err != nil {
		return err
	}
	if err := s.store.MoveProject(r.Context(), r.PathValue("id"), dir); err != nil {
		return err
	}
	if err := s.worktrees.Repair(r.Context(), dir); err != nil {
		s.logger.Warn("could not reconnect the isolated copies of a moved project", "error", err)
	}
	return s.answerProjectChange(w, nil)
}

func (s *Server) removeProject(w http.ResponseWriter, r *http.Request) error {
	if err := s.requireIdleProject(r); err != nil {
		return err
	}
	return s.answerProjectChange(w, s.store.RemoveProject(r.Context(), r.PathValue("id")))
}

func (s *Server) requireIdleProject(r *http.Request) error {
	threads, err := s.store.ThreadsOfProject(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	for _, thread := range threads {
		if s.runner.IsBusy(thread.ID) {
			return &apiError{Status: http.StatusConflict, Code: "conflict", Message: "an agent is working in this project, wait for it or stop it first"}
		}
	}
	return nil
}

func (s *Server) answerProjectChange(w http.ResponseWriter, err error) error {
	if err != nil {
		return err
	}
	s.hub.Publish(events.Event{Type: events.SettingsUpdated, Payload: struct{}{}})
	w.WriteHeader(http.StatusNoContent)
	return nil
}
