package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
)

// arrangeAgent changes only the list of the user, never what the agent can do.
func (s *Server) arrangeAgent(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Pinned *bool `json:"pinned"`
		Hidden *bool `json:"hidden"`
		Unread *bool `json:"unread"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	var seenAt *time.Time
	if request.Unread != nil {
		at := time.Now()
		if *request.Unread {
			at = time.UnixMilli(0)
		}
		seenAt = &at
	}
	id := r.PathValue("id")
	if err := s.store.ArrangeAgent(r.Context(), id, request.Pinned, request.Hidden, seenAt); err != nil {
		return err
	}
	return s.getAgent(w, r)
}

// duplicateAgent copies the instructions and the access, but not the full access, which the user
// gives to one agent at a time. Memory and conversations stay with the original.
func (s *Server) duplicateAgent(w http.ResponseWriter, r *http.Request) error {
	source, err := s.store.Agent(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	team, err := s.store.Agents(r.Context())
	if err != nil {
		return err
	}
	instructions, err := s.identities.Read(source.Slug, memory.SoulFile)
	if err != nil {
		return err
	}
	draft := source
	draft.Name, draft.Pinned, draft.Hidden, draft.FullAccess = freeName(source.Name, team), false, false, false
	agent, err := domain.NewAgent(draft, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := s.store.CreateAgent(r.Context(), agent); err != nil {
		return err
	}
	if err := errors.Join(s.identities.Write(agent.Slug, memory.SoulFile, instructions), s.store.CopyAccess(r.Context(), source.ID, agent.ID)); err != nil {
		// A copy without the limits of the original must not stay.
		ctx := context.WithoutCancel(r.Context())
		return errors.Join(err, s.identities.Remove(agent.Slug), s.store.DeleteAgent(ctx, agent.ID))
	}
	writeJSON(w, http.StatusCreated, newAgentResponse(agent))
	return nil
}
