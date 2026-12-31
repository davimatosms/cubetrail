package api

import (
	"errors"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/orchestrator"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	handoffFile = "HANDOFF.md"
	// maxHandoffBody fits a document of 1 MB even when JSON writes each byte with six.
	maxHandoffBody = 7 << 20
)

func (s *Server) registerHandoffRoutes() {
	s.handle("POST /api/threads/{id}/handoff", s.writeHandoff)
	s.handle("PUT /api/project/handoff", s.saveHandoff)
}

// writeHandoff returns the context of a conversation for the user to review. It saves no file.
func (s *Server) writeHandoff(w http.ResponseWriter, r *http.Request) error {
	handoff, err := s.runner.WriteHandoff(r.Context(), r.PathValue("id"), s.updates.Current)
	switch {
	case r.Context().Err() != nil:
		return nil // The user gave up, so nobody reads the answer.
	case errors.Is(err, orchestrator.ErrNothingToExport):
		return &apiError{Status: http.StatusConflict, Code: "nothing_to_export", Message: err.Error()}
	case err != nil:
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"content": handoff.Content, "hidden_keys": handoff.HiddenKeys})
	return nil
}

// saveHandoff writes the reviewed text in the project of the user, even when the conversation
// works in an isolated copy.
func (s *Server) saveHandoff(w http.ResponseWriter, r *http.Request) error {
	var input struct {
		ThreadID string `json:"thread_id"`
		Content  string `json:"content"`
		Replace  bool   `json:"replace"`
	}
	if err := readJSONUpTo(w, r, &input, maxHandoffBody); err != nil {
		return err
	}
	thread, err := s.store.Thread(r.Context(), input.ThreadID)
	if err != nil {
		return err
	}
	project, err := s.store.ProjectOf(r.Context(), thread)
	if err != nil {
		return err
	}
	err = tools.SaveDocument(project.Dir, handoffFile, input.Content, input.Replace)
	switch {
	case errors.Is(err, tools.ErrDocumentExists):
		return &apiError{Status: http.StatusConflict, Code: "file_exists", Message: err.Error()}
	case errors.Is(err, tools.ErrNoProject):
		return &apiError{Status: http.StatusConflict, Code: "no_project", Message: "choose a project folder first"}
	case errors.Is(err, tools.ErrInvalidDocument):
		return &apiError{Status: http.StatusBadRequest, Code: "invalid_field", Message: err.Error(), Field: "content"}
	case err != nil:
		s.logger.Error("could not save the handoff", "error", err)
		return &apiError{Status: http.StatusInternalServerError, Code: "internal", Message: "could not save " + handoffFile + " in the project"}
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
