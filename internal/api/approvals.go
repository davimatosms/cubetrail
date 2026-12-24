package api

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func (s *Server) registerApprovalRoutes() {
	s.handle("GET /api/approvals", s.listPendingApprovals)
	s.handle("GET /api/threads/{id}/approvals", s.listThreadApprovals)
	s.handle("POST /api/approvals/{id}/decision", s.decideApproval)
}

func (s *Server) listPendingApprovals(w http.ResponseWriter, r *http.Request) error {
	approvals, err := s.store.PendingApprovals(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": approvals})
	return nil
}

func (s *Server) listThreadApprovals(w http.ResponseWriter, r *http.Request) error {
	approvals, err := s.store.ThreadApprovals(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"approvals": approvals})
	return nil
}

func (s *Server) decideApproval(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Decision domain.ApprovalStatus `json:"decision"`
		Always   bool                  `json:"always"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	approval, err := s.runner.Decide(r.Context(), r.PathValue("id"), request.Decision, request.Always)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, approval)
	return nil
}

// decideApprovalCommand is the same decision, sent through the WebSocket.
func (s *Server) decideApprovalCommand(ctx context.Context, command Command) error {
	var payload struct {
		ApprovalID string                `json:"approval_id"`
		Decision   domain.ApprovalStatus `json:"decision"`
		Always     bool                  `json:"always"`
	}
	if err := json.Unmarshal(command.Payload, &payload); err != nil {
		return badRequest("invalid payload")
	}
	_, err := s.runner.Decide(ctx, payload.ApprovalID, payload.Decision, payload.Always)
	return err
}
