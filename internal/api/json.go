package api

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"

	"github.com/davimatosms/cubetrail/internal/apps"
	"github.com/davimatosms/cubetrail/internal/chatgpt"
	"github.com/davimatosms/cubetrail/internal/claudecode"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/oauth"
	"github.com/davimatosms/cubetrail/internal/ollama"
	"github.com/davimatosms/cubetrail/internal/worktree"
)

const maxBodyBytes = 1 << 20

// apiError is an error the interface can show. Any other error becomes a generic 500.
type apiError struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Field   string `json:"field,omitempty"`
}

func (e *apiError) Error() string { return e.Message }

type errorEnvelope struct {
	Error *apiError `json:"error"`
}

func badRequest(message string) error {
	return &apiError{Status: http.StatusBadRequest, Code: "invalid_request", Message: message}
}

// toAPIError translates domain errors. It returns nil for errors the user should not see.
func toAPIError(err error) *apiError {
	var known *apiError
	var validation *domain.ValidationError
	switch {
	case errors.As(err, &known):
		return known
	case errors.As(err, &validation):
		return &apiError{Status: http.StatusBadRequest, Code: "invalid_field", Message: validation.Message, Field: validation.Field}
	case errors.Is(err, domain.ErrNotFound):
		return &apiError{Status: http.StatusNotFound, Code: "not_found", Message: err.Error()}
	case errors.Is(err, claudecode.ErrNotInstalled), errors.Is(err, claudecode.ErrLoginInProgress):
		return &apiError{Status: http.StatusConflict, Code: "claude_code_unavailable", Message: err.Error()}
	case errors.Is(err, chatgpt.ErrSignedOut), errors.Is(err, chatgpt.ErrPlanDisabled):
		return &apiError{Status: http.StatusConflict, Code: "chatgpt_unavailable", Message: err.Error()}
	case errors.Is(err, oauth.ErrLoginInProgress):
		return &apiError{Status: http.StatusConflict, Code: "login_in_progress", Message: err.Error()}
	case errors.Is(err, worktree.ErrUnsavedWork):
		return &apiError{Status: http.StatusConflict, Code: "unsaved_work", Message: err.Error()}
	case errors.Is(err, apps.ErrUnavailable):
		return &apiError{Status: http.StatusBadGateway, Code: "app_unavailable", Message: err.Error()}
	case errors.Is(err, ollama.ErrUnavailable):
		return &apiError{Status: http.StatusServiceUnavailable, Code: "ollama_unavailable", Message: ollama.ErrUnavailable.Error()}
	case errors.Is(err, domain.ErrConflict):
		return &apiError{Status: http.StatusConflict, Code: "conflict", Message: err.Error()}
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body) // The client is gone; there is no one left to tell.
}

// readJSON decodes exactly one JSON object and refuses unknown fields.
func readJSON(w http.ResponseWriter, r *http.Request, target any) error {
	return readJSONUpTo(w, r, target, maxBodyBytes)
}

func readJSONUpTo(w http.ResponseWriter, r *http.Request, target any, limit int64) error {
	if mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mediaType != "application/json" {
		return &apiError{Status: http.StatusUnsupportedMediaType, Code: "unsupported_media_type", Message: "send the body as application/json"}
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return &apiError{Status: http.StatusRequestEntityTooLarge, Code: "too_large", Message: "content too large"}
		}
		return badRequest("invalid JSON: " + err.Error())
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return badRequest("send a single JSON object")
	}
	return nil
}
