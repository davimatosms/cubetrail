// Package llm talks to language models through one interface, whatever the provider.
package llm

import (
	"context"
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
	ToolCalls  []domain.ToolCall // Only on RoleAssistant.
	ToolCallID string            // Only on RoleTool.
	// ProviderState is the Response.ProviderState of the same provider and model, if any.
	ProviderState json.RawMessage
}

// ToolSpec describes a tool the model may call. Schema is a JSON Schema object.
type ToolSpec struct {
	Name        string
	Description string
	Schema      json.RawMessage
}

// Request is one call to a model.
type Request struct {
	Model    string
	Messages []Message
	Tools    []ToolSpec
}

// Response is everything the model produced in one call.
type Response struct {
	Text      string
	ToolCalls []domain.ToolCall
	Usage     domain.Usage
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
		return "o provedor recusou o acesso, confira a chave: " + e.Message
	case http.StatusTooManyRequests:
		return "limite de uso do provedor atingido: " + e.Message
	case http.StatusNotFound:
		return "modelo ou endereço não encontrado no provedor: " + e.Message
	default:
		return fmt.Sprintf("erro %d do provedor: %s", e.StatusCode, e.Message)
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
