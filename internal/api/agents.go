package api

import (
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

type agentResponse struct {
	ID            string               `json:"id"`
	Slug          string               `json:"slug"`
	Name          string               `json:"name"`
	Role          string               `json:"role"`
	Provider      string               `json:"provider"`
	Model         string               `json:"model"`
	WorkspaceMode domain.WorkspaceMode `json:"workspace_mode"`
	MaxSteps      int                  `json:"max_steps"`
	Color         string               `json:"color"`
	Accessory     string               `json:"accessory"`
	Permissions   domain.Permissions   `json:"permissions"`
	CreatedAt     time.Time            `json:"created_at"`
}

func newAgentResponse(agent domain.Agent) agentResponse { return agentResponse(agent) }

// agentRequest is used to create and to edit. Absent fields keep their current value.
type agentRequest struct {
	Name          *string               `json:"name"`
	Role          *string               `json:"role"`
	Provider      *string               `json:"provider"`
	Model         *string               `json:"model"`
	WorkspaceMode *domain.WorkspaceMode `json:"workspace_mode"`
	MaxSteps      *int                  `json:"max_steps"`
	Color         *string               `json:"color"`
	Accessory     *string               `json:"accessory"`
	Permissions   domain.Permissions    `json:"permissions"`
}

func (request agentRequest) applyTo(agent *domain.Agent) {
	setIfPresent(&agent.Name, request.Name)
	setIfPresent(&agent.Role, request.Role)
	setIfPresent(&agent.Provider, request.Provider)
	setIfPresent(&agent.Model, request.Model)
	setIfPresent(&agent.WorkspaceMode, request.WorkspaceMode)
	setIfPresent(&agent.MaxSteps, request.MaxSteps)
	setIfPresent(&agent.Color, request.Color)
	setIfPresent(&agent.Accessory, request.Accessory)
	agent.Name = strings.TrimSpace(agent.Name)
	if agent.Permissions == nil {
		agent.Permissions = domain.Permissions{}
	}
	maps.Copy(agent.Permissions, request.Permissions)
}

func setIfPresent[T any](target *T, value *T) {
	if value != nil {
		*target = *value
	}
}

func (s *Server) registerAgentRoutes() {
	s.handle("GET /api/agents", s.listAgents)
	s.handle("POST /api/agents", s.createAgent)
	s.handle("GET /api/agents/{id}", s.getAgent)
	s.handle("PATCH /api/agents/{id}", s.updateAgent)
	s.handle("DELETE /api/agents/{id}", s.deleteAgent)
}

func (s *Server) listAgents(w http.ResponseWriter, r *http.Request) error {
	agents, err := s.store.Agents(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"agents": mapSlice(agents, newAgentResponse)})
	return nil
}

func (s *Server) getAgent(w http.ResponseWriter, r *http.Request) error {
	agent, err := s.store.Agent(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newAgentResponse(agent))
	return nil
}

func (s *Server) createAgent(w http.ResponseWriter, r *http.Request) error {
	var request agentRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	var draft domain.Agent
	request.applyTo(&draft)
	agent, err := domain.NewAgent(draft, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := s.store.CreateAgent(r.Context(), agent); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, newAgentResponse(agent))
	return nil
}

func (s *Server) updateAgent(w http.ResponseWriter, r *http.Request) error {
	var request agentRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	agent, err := s.store.Agent(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	request.applyTo(&agent)
	if err := agent.Validate(); err != nil {
		return err
	}
	if err := s.store.UpdateAgent(r.Context(), agent); err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, newAgentResponse(agent))
	return nil
}

func (s *Server) deleteAgent(w http.ResponseWriter, r *http.Request) error {
	threads, err := s.store.Threads(r.Context())
	if err != nil {
		return err
	}
	for _, thread := range threads {
		if thread.AgentID == r.PathValue("id") {
			s.runner.Stop(thread.ID)
		}
	}
	if err := s.store.DeleteAgent(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func mapSlice[From, To any](items []From, convert func(From) To) []To {
	converted := make([]To, 0, len(items))
	for _, item := range items {
		converted = append(converted, convert(item))
	}
	return converted
}
