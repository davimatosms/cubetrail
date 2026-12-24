package api

import (
	"context"
	"net/http"
	"slices"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/skills"
)

type skillResponse struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Steps       string   `json:"steps"`
	Origin      string   `json:"origin"`
	AgentIDs    []string `json:"agent_ids"`
}

func (s *Server) registerSkillRoutes() {
	s.handle("GET /api/skills", s.listSkills)
	s.handle("POST /api/skills", s.createSkill)
	s.handle("PUT /api/skills/{name}", s.updateSkill)
	s.handle("DELETE /api/skills/{name}", s.deleteSkill)
	s.handle("PUT /api/skills/{name}/agents", s.setSkillAgents)
}

func (s *Server) allSkills(ctx context.Context) ([]skills.Skill, error) {
	settings, err := s.store.Settings(ctx)
	if err != nil {
		return nil, err
	}
	return s.skills.All(ctx, settings.ProjectDir)
}

func (s *Server) listSkills(w http.ResponseWriter, r *http.Request) error {
	all, err := s.allSkills(r.Context())
	if err != nil {
		return err
	}
	agents, err := s.store.Agents(r.Context())
	if err != nil {
		return err
	}
	disabled, err := s.store.DisabledSkills(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"skills": mapSlice(all, func(skill skills.Skill) skillResponse {
		response := skillResponse{Name: skill.Name, Description: skill.Description, Steps: skill.Steps, Origin: skill.Origin, AgentIDs: []string{}}
		for _, agent := range agents {
			if !slices.Contains(disabled[skill.Name], agent.ID) {
				response.AgentIDs = append(response.AgentIDs, agent.ID)
			}
		}
		return response
	})})
	return nil
}

func (s *Server) createSkill(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Name        string `json:"name"`
		Description string `json:"description"`
		Steps       string `json:"steps"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if err := s.skills.Create(skills.Skill{Name: request.Name, Description: request.Description, Steps: request.Steps}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) updateSkill(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Description string `json:"description"`
		Steps       string `json:"steps"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if err := s.skills.Update(skills.Skill{Name: r.PathValue("name"), Description: request.Description, Steps: request.Steps}); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) deleteSkill(w http.ResponseWriter, r *http.Request) error {
	if err := s.skills.Delete(r.Context(), r.PathValue("name")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) setSkillAgents(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		AgentIDs []string `json:"agent_ids"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	all, err := s.allSkills(r.Context())
	if err != nil {
		return err
	}
	name := r.PathValue("name")
	if !slices.ContainsFunc(all, func(skill skills.Skill) bool { return skill.Name == name }) {
		return domain.ErrNotFound
	}
	agents, err := s.store.Agents(r.Context())
	if err != nil {
		return err
	}
	var disabled []string
	for _, agent := range agents {
		if !slices.Contains(request.AgentIDs, agent.ID) {
			disabled = append(disabled, agent.ID)
		}
	}
	if err := s.store.DisableSkill(r.Context(), name, disabled); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
