package api

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/worktree"
)

type worktreeResponse struct {
	ThreadID    string    `json:"thread_id"`
	ProjectDir  string    `json:"project_dir"`
	Path        string    `json:"path"`
	Branch      string    `json:"branch"`
	UnsavedWork bool      `json:"unsaved_work"`
	CreatedAt   time.Time `json:"created_at"`
}

func newWorktreeResponse(status worktree.Status) worktreeResponse {
	return worktreeResponse{ThreadID: status.ThreadID, ProjectDir: status.ProjectDir, Path: status.Path, Branch: status.Branch, UnsavedWork: status.UnsavedWork, CreatedAt: status.CreatedAt}
}

func (s *Server) registerWorktreeRoutes() {
	s.handle("GET /api/worktrees", s.listWorktrees)
	s.handle("DELETE /api/threads/{id}/worktree", s.deleteWorktree)
}

func (s *Server) listWorktrees(w http.ResponseWriter, r *http.Request) error {
	list, err := s.worktrees.List(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"worktrees": mapSlice(list, newWorktreeResponse)})
	return nil
}

func (s *Server) deleteWorktree(w http.ResponseWriter, r *http.Request) error {
	threadID := r.PathValue("id")
	err := s.runner.WhileIdle(threadID, func() error {
		return s.worktrees.Remove(r.Context(), threadID, confirmsDiscard(r))
	})
	if err != nil {
		return err
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

// confirmsDiscard reports whether the user accepted losing changes that are not in a commit.
func confirmsDiscard(r *http.Request) bool { return r.URL.Query().Get("discard_work") == "true" }

// removeWorktreeIfAny prepares a thread to be deleted.
func (s *Server) removeWorktreeIfAny(ctx context.Context, threadID string, discard bool) error {
	err := s.worktrees.Remove(ctx, threadID, discard)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	return err
}
