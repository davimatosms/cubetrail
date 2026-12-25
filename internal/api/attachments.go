package api

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func (s *Server) registerAttachmentRoutes() {
	s.handle("POST /api/threads/{id}/attachments", s.uploadAttachment)
	s.handle("GET /api/attachments/{id}", s.serveAttachment)
	s.handle("GET /api/files", s.listCreatedFiles)
	s.handle("GET /api/agents/{id}/vision", s.describeVision)
}

// uploadAttachment receives the file as the body, and its name in a header.
func (s *Server) uploadAttachment(w http.ResponseWriter, r *http.Request) error {
	thread, err := s.store.Thread(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	name, err := url.PathUnescape(r.Header.Get("X-File-Name"))
	if err != nil {
		return badRequest("invalid file name")
	}
	// One more byte than the limit is enough to know that it was passed.
	content, err := io.ReadAll(http.MaxBytesReader(w, r.Body, domain.MaxAttachmentBytes+1))
	var tooLarge *http.MaxBytesError
	if err != nil && !errors.As(err, &tooLarge) {
		return badRequest("the file did not arrive complete")
	}
	attachment, err := domain.NewAttachment(thread.ID, name, content, time.Now().UTC())
	if err != nil {
		return err
	}
	if err := s.store.SaveAttachment(r.Context(), attachment, content); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, attachment)
	return nil
}

func (s *Server) serveAttachment(w http.ResponseWriter, r *http.Request) error {
	attachment, content, err := s.store.Attachment(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	disposition, policy := "attachment", "sandbox; default-src 'none'"
	header := w.Header()
	switch {
	case attachment.IsImage():
		disposition = "inline"
	case attachment.MediaType == domain.MediaTypePDF:
		// The PDF viewer of the browser does not open in a sandbox. Only the interface may frame it.
		disposition, policy = "inline", "default-src 'none'; style-src 'unsafe-inline'; object-src 'self'; frame-ancestors 'self'"
		header.Set("X-Frame-Options", "SAMEORIGIN")
	}
	header.Set("Content-Type", attachment.MediaType)
	header.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": attachment.Name}))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", policy)
	header.Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(content) // The client is gone; there is no one left to tell.
	return nil
}

const createdFilesPage = 60

type createdFileResponse struct {
	domain.Attachment
	AgentID   string    `json:"agent_id"`
	OwnerID   string    `json:"owner_id"`
	ThreadID  string    `json:"thread_id"`
	CreatedAt time.Time `json:"created_at"`
}

// listCreatedFiles returns one page of what the agents made, newest first.
func (s *Server) listCreatedFiles(w http.ResponseWriter, r *http.Request) error {
	before, err := queryNumber(r, "before", 0)
	if err != nil {
		return err
	}
	// One more than the page tells whether there is another one.
	files, err := s.store.CreatedFiles(r.Context(), r.URL.Query().Get("agent_id"), before, createdFilesPage+1)
	if err != nil {
		return err
	}
	next := int64(0)
	if len(files) > createdFilesPage {
		files = files[:createdFilesPage]
		next = files[createdFilesPage-1].Position
	}
	writeJSON(w, http.StatusOK, map[string]any{"next_before": next, "files": mapSlice(files, func(file domain.CreatedFile) createdFileResponse {
		return createdFileResponse{file.Attachment, file.AgentID, file.OwnerID, file.ConversationID, file.CreatedAt}
	})})
	return nil
}

// describeVision says what the model of the agent can open, so the user knows before sending.
func (s *Server) describeVision(w http.ResponseWriter, r *http.Request) error {
	agent, err := s.store.Agent(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	selection, err := s.models.ResolveWeakestVision(r.Context(), agent)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, map[string]any{"model": selection.Model, "images": selection.SeesImages, "pdfs": selection.ReadsPDFs})
	return nil
}
