package events

import (
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// MessagePayload is a saved message, in the format shared by REST and events.
type MessagePayload struct {
	ID           string               `json:"id"`
	Position     int64                `json:"position"`
	ThreadID     string               `json:"thread_id"`
	Role         domain.MessageRole   `json:"role"`
	AgentID      string               `json:"agent_id,omitempty"`
	Content      string               `json:"content"`
	Attachments  []domain.Attachment  `json:"attachments,omitempty"`
	ToolCalls    []domain.ToolCall    `json:"tool_calls,omitempty"`
	ToolCallID   string               `json:"tool_call_id,omitempty"`
	LinkedThread string               `json:"linked_thread_id,omitempty"`
	Status       domain.MessageStatus `json:"status"`
	Provider     string               `json:"provider,omitempty"`
	Model        string               `json:"model,omitempty"`
	TokensIn     int                  `json:"tokens_in"`
	TokensOut    int                  `json:"tokens_out"`
	CachedTokens int                  `json:"cached_tokens"`
	CreatedAt    time.Time            `json:"created_at"`
}

// NewMessagePayload converts a saved message.
func NewMessagePayload(message domain.Message) MessagePayload {
	return MessagePayload{
		ID: message.ID, Position: message.Position, ThreadID: message.ThreadID, Role: message.Role, AgentID: message.AgentID,
		Content: message.Content, Attachments: message.Attachments, ToolCalls: message.ToolCalls, ToolCallID: message.ToolCallID, Status: message.Status,
		Provider: message.Provider, Model: message.Model, TokensIn: message.Usage.TokensIn, TokensOut: message.Usage.TokensOut,
		CachedTokens: message.Usage.CachedTokens, CreatedAt: message.CreatedAt, LinkedThread: message.LinkedThreadID,
	}
}
