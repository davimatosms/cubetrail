// Package llm talks to language models through one interface, whatever the provider.
package llm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// Role says who a prompt message comes from.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// Message is one entry of the prompt.
type Message struct {
	Role       Role
	Content    string
	Files      []File            // Images and PDFs, only on RoleUser.
	ToolCalls  []domain.ToolCall // Only on RoleAssistant.
	ToolCallID string            // Only on RoleTool.
	// ProviderState is the Response.ProviderState of the same provider and model, if any.
	ProviderState json.RawMessage
}

// File is an image or a PDF for the model to open.
type File struct {
	Name      string
	MediaType string
	Data      []byte
}

// dataURL is how the APIs in the style of OpenAI receive a file.
func (f File) dataURL() string {
	return "data:" + f.MediaType + ";base64," + base64.StdEncoding.EncodeToString(f.Data)
}

// ToolSpec describes a tool the model may call. Schema is a JSON Schema object.
type ToolSpec struct {
	Name        string
	Description string
	Schema      json.RawMessage
	OnDemand    bool // An AgentLoop may show only the name until the model needs it.
}

// Request is one call to a model.
type Request struct {
	Model    string
	Messages []Message
	Tools    []ToolSpec
	// SearchesWeb lets the provider search by itself. Only OpenAIResponses supports it.
	SearchesWeb bool
}

// Response is everything the model produced in one call.
type Response struct {
	Text      string
	ToolCalls []domain.ToolCall
	Usage     domain.Usage
	// Model is the exact one that answered, when the provider tells it.
	Model string
	// ProviderState is opaque data to send back with this answer, such as signed reasoning.
	ProviderState json.RawMessage
}

// Provider runs models.
type Provider interface {
	// Stream calls onText for each piece of text and returns the full response.
	// On error or cancellation, the response still carries what arrived before it.
	Stream(ctx context.Context, request Request, onText func(chunk string)) (Response, error)
}

// APIError is a refusal that came from the provider.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	switch e.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return "the provider refused access, check the key: " + e.Message
	case http.StatusTooManyRequests:
		return "provider usage limit reached: " + e.Message
	case http.StatusNotFound:
		return "this model is not available. Choose another one in the agent's settings or in Settings, Default models: " + e.Message
	default:
		return fmt.Sprintf("provider error %d: %s", e.StatusCode, e.Message)
	}
}

// normalizeToolCall guarantees an ID and valid JSON arguments. Broken JSON is kept as a
// JSON string, so the tool refuses it with a clear message the model can act on.
func normalizeToolCall(id, name, arguments string) domain.ToolCall {
	if id == "" {
		id = "call_" + domain.NewID()
	}
	raw := json.RawMessage(strings.TrimSpace(arguments))
	switch {
	case len(raw) == 0:
		raw = json.RawMessage("{}")
	case !json.Valid(raw):
		raw, _ = json.Marshal(arguments) // Encoding a string never fails.
	}
	return domain.ToolCall{ID: id, Name: name, Arguments: raw}
}
