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
	disposition := "attachment"
	if attachment.IsImage() {
		disposition = "inline"
	}
	header := w.Header()
	header.Set("Content-Type", attachment.MediaType)
	header.Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{"filename": attachment.Name}))
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("Content-Security-Policy", "sandbox; default-src 'none'")
	header.Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(content) // The client is gone; there is no one left to tell.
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
