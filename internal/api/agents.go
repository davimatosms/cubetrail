package api

import (
	"cmp"
	"maps"
	"net/http"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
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
	Look          *domain.Look         `json:"look"`
	Permissions   domain.Permissions   `json:"permissions"`
	FullAccess    bool                 `json:"full_access"`
	Pinned        bool                 `json:"pinned"`
	Hidden        bool                 `json:"hidden"`
	SeenAt        time.Time            `json:"seen_at"`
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
	Look          *domain.Look          `json:"look"`
	Permissions   domain.Permissions    `json:"permissions"`
	FullAccess    *bool                 `json:"full_access"`
}

type identityBody struct {
	Content string `json:"content"`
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
	if request.Look != nil {
		agent.Look = request.Look
	}
	setIfPresent(&agent.FullAccess, request.FullAccess)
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
	s.handle("GET /api/agents/templates", listAgentTemplates)
	s.handle("POST /api/agents", s.changesTeam(s.createAgent))
	s.handle("POST /api/agents/import", s.changesTeam(s.importAgent))
	s.handle("GET /api/agents/{id}/export", s.exportAgent)
	s.handle("GET /api/agents/{id}/share", s.shareAgent)
	s.handle("GET /api/community/agents", s.listCommunityAgents)
	s.handle("GET /api/agents/{id}", s.getAgent)
	s.handle("PATCH /api/agents/{id}", s.changesTeam(s.updateAgent))
	s.handle("PATCH /api/agents/{id}/listing", s.changesTeam(s.arrangeAgent))
	s.handle("POST /api/agents/{id}/duplicate", s.changesTeam(s.duplicateAgent))
	s.handle("DELETE /api/agents/{id}", s.changesTeam(s.deleteAgent))
	s.handle("GET /api/memory", s.readIdentity(memory.MemoryFile))
	s.handle("PUT /api/memory", s.writeIdentity(memory.MemoryFile))
	for path, file := range map[string]memory.IdentityFile{"soul": memory.SoulFile, "memory": memory.MemoryFile} {
		s.handle("GET /api/agents/{id}/"+path, s.readIdentity(file))
		s.handle("PUT /api/agents/{id}/"+path, s.writeIdentity(file))
	}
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

// changesTeam tells every open page to read the agents again. The strip around the camera is a page
// of its own, so it does not see what the main window changes.
func (s *Server) changesTeam(handler handlerFunc) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		if err := handler(w, r); err != nil {
			return err
		}
		s.hub.Publish(events.Event{Type: events.AgentsUpdated, Payload: struct{}{}})
		return nil
	}
}

func (s *Server) createAgent(w http.ResponseWriter, r *http.Request) error {
	var request agentRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	draft := domain.Agent{MaxSteps: settings.MaxSteps}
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

// identitySlug is the one of the team in routes without an agent.
func (s *Server) identitySlug(r *http.Request) (string, error) {
	id := r.PathValue("id")
	if id == "" {
		project, err := s.store.CurrentProject(r.Context())
		return project.Memory, err
	}
	agent, err := s.store.Agent(r.Context(), id)
	return agent.Slug, err
}

func (s *Server) readIdentity(file memory.IdentityFile) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		slug, err := s.identitySlug(r)
		if err != nil {
			return err
		}
		content, err := s.identities.Read(slug, file)
		if err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, identityBody{Content: content})
		return nil
	}
}

func (s *Server) writeIdentity(file memory.IdentityFile) handlerFunc {
	return func(w http.ResponseWriter, r *http.Request) error {
		var body identityBody
		if err := readJSON(w, r, &body); err != nil {
			return err
		}
		slug, err := s.identitySlug(r)
		if err != nil {
			return err
		}
		if err := s.identities.Write(slug, file, body.Content); err != nil {
			return err
		}
		writeJSON(w, http.StatusOK, body)
		return nil
	}
}

func (s *Server) deleteAgent(w http.ResponseWriter, r *http.Request) error {
	agent, err := s.store.Agent(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	threads, err := s.store.ThreadsOfAgent(r.Context(), agent.ID)
	if err != nil {
		return err
	}
	for _, thread := range threads {
		conversation := cmp.Or(thread.ParentID, thread.ID) // The one that runs a subtask.
		s.runner.Stop(conversation)
		err := s.runner.WhileIdle(conversation, func() error {
			s.background.StopThread(thread.ID)
			return s.removeWorktreeIfAny(r.Context(), thread.ID, confirmsDiscard(r))
		})
		if err != nil {
			return err
		}
	}
	if err := s.store.DeleteAgent(r.Context(), agent.ID); err != nil {
		return err
	}
	if err := s.identities.Remove(agent.Slug); err != nil {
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

func listAgentTemplates(w http.ResponseWriter, _ *http.Request) error {
	templates, err := memory.AgentTemplates()
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"templates": templates})
	return nil
}
