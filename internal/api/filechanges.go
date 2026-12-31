package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/tools"
)

type answerChangesResponse struct {
	MessageID string `json:"message_id"`
	Files     int    `json:"files"`
	Restored  int    `json:"restored"`
	Kept      int    `json:"kept"`
}

type undoFileResponse struct {
	Path   string           `json:"path"`
	Effect tools.UndoEffect `json:"effect"`
}

func (s *Server) registerFileChangeRoutes() {
	s.handle("GET /api/threads/{id}/changes", s.listFileChanges)
	s.handle("GET /api/threads/{id}/changes/{message}", s.previewUndo)
	s.handle("POST /api/threads/{id}/changes/{message}/undo", s.undoAnswer)
}

func (s *Server) listFileChanges(w http.ResponseWriter, r *http.Request) error {
	answers, err := s.store.FileChanges(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	response := make([]answerChangesResponse, 0, len(answers))
	for _, answer := range answers {
		response = append(response, answerChangesResponse{MessageID: answer.AnswerID, Files: answer.Files, Restored: answer.Restored, Kept: answer.Kept})
	}
	writeJSON(w, http.StatusOK, map[string]any{"answers": response})
	return nil
}

func (s *Server) previewUndo(w http.ResponseWriter, r *http.Request) error {
	backups, err := s.store.FileBackups(r.Context(), r.PathValue("id"), r.PathValue("message"))
	if err != nil {
		return err
	}
	files := make([]undoFileResponse, 0, len(backups))
	for _, backup := range backups {
		effect, err := tools.InspectUndo(backup)
		if err != nil {
			effect = tools.UndoChanged // The folder is not there anymore.
		}
		files = append(files, undoFileResponse{Path: backup.Path, Effect: effect})
	}
	writeJSON(w, http.StatusOK, map[string]any{"files": files})
	return nil
}

func (s *Server) undoAnswer(w http.ResponseWriter, r *http.Request) error {
	if err := s.runner.UndoAnswer(r.Context(), r.PathValue("id"), r.PathValue("message")); err != nil {
		return err
	}
	return s.listFileChanges(w, r)
}
