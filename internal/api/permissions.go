package api

import (
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

type permissionRuleResponse struct {
	ID        string            `json:"id"`
	ProjectID string            `json:"project_id"` // Empty for every project.
	AgentID   string            `json:"agent_id"`
	App       string            `json:"app"`
	Kind      domain.RuleKind   `json:"kind"`
	Pattern   string            `json:"pattern"`
	Effect    domain.RuleEffect `json:"effect"`
	CreatedAt time.Time         `json:"created_at"`
}

func (s *Server) registerPermissionRoutes() {
	s.handle("GET /api/permission-rules", s.listPermissionRules)
	s.handle("POST /api/permission-rules", s.createPermissionRule)
	s.handle("DELETE /api/permission-rules/{id}", s.deletePermissionRule)
}

func (s *Server) listPermissionRules(w http.ResponseWriter, r *http.Request) error {
	rules, err := s.store.PermissionRules(r.Context())
	if err != nil {
		return err
	}
	connections, err := s.store.Connections(r.Context())
	if err != nil {
		return err
	}
	names := map[string]string{}
	for _, connection := range connections {
		names[connection.ID] = connection.Name
	}
	writeJSON(w, http.StatusOK, map[string]any{"rules": mapSlice(rules, func(rule domain.PermissionRule) permissionRuleResponse {
		return permissionRuleResponse{ID: rule.ID, ProjectID: rule.ProjectID, AgentID: rule.AgentID, App: names[rule.ConnectionID], Kind: rule.Kind, Pattern: rule.Pattern, Effect: rule.Effect, CreatedAt: rule.CreatedAt}
	})})
	return nil
}

func (s *Server) createPermissionRule(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		AgentID string            `json:"agent_id"`
		Kind    domain.RuleKind   `json:"kind"`
		Pattern string            `json:"pattern"`
		Effect  domain.RuleEffect `json:"effect"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	newRule := domain.NewCommandRule
	switch request.Kind {
	case "":
	case domain.RuleSite:
		newRule = domain.NewSiteRule
	default:
		return &domain.ValidationError{Field: "kind", Message: "choose a command or a site"}
	}
	rule, err := newRule(request.AgentID, request.Pattern, request.Effect, time.Now().UTC())
	if err != nil {
		return err
	}
	if rule.AgentID != "" {
		if _, err := s.store.Agent(r.Context(), rule.AgentID); err != nil {
			return err
		}
	}
	if rule.Effect == domain.RuleAllow { // What the user forbids is forbidden everywhere.
		project, err := s.store.CurrentProject(r.Context())
		if err != nil {
			return err
		}
		rule.ProjectID = project.ID
	}
	if err := s.store.CreatePermissionRule(r.Context(), rule); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *Server) deletePermissionRule(w http.ResponseWriter, r *http.Request) error {
	if err := s.store.DeletePermissionRule(r.Context(), r.PathValue("id")); err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
