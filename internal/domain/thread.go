package domain

import (
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"
)

const maxTitleLength = 120

// Thread is a conversation that belongs to one agent. Other agents may join it.
type Thread struct {
	ID      string
	AgentID string
	Title   string
	// Summary replaces, in the prompt, every message up to position SummarizedUntil.
	Summary         string
	SummarizedUntil int64
	Todos           []Todo // Steps of the work in progress.
	PlanMode        bool   // Agents only read until the user approves a plan.
	ParentID        string // The conversation that split this work. Empty for the conversations of the user.
	ProjectID       string // Where it works. Empty only before the user chooses the first project.
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// NewThread starts an empty conversation.
func NewThread(agentID, title string, now time.Time) (Thread, error) {
	title, err := ValidateThreadTitle(title)
	return Thread{ID: NewID(), AgentID: agentID, Title: title, CreatedAt: now, UpdatedAt: now}, err
}

// ValidateThreadTitle returns the trimmed title.
func ValidateThreadTitle(title string) (string, error) {
	title = strings.TrimSpace(title)
	if title == "" || utf8.RuneCountInString(title) > maxTitleLength {
		return "", invalid("title", "enter a title with up to 120 characters")
	}
	return title, nil
}

// MessageRole says who produced a message.
type MessageRole string

const (
	RoleUser  MessageRole = "user"
	RoleAgent MessageRole = "agent"
	RoleTool  MessageRole = "tool"  // Result of a tool call.
	RoleEvent MessageRole = "event" // Something that happened, such as a delegation.
)

// MessageStatus says how the production of a message ended.
type MessageStatus string

const (
	StatusComplete MessageStatus = "complete"
	StatusStopped  MessageStatus = "stopped" // Interrupted by the user; the text is partial.
	StatusFailed   MessageStatus = "failed"
)

// ToolCall is a request of the model to run a tool.
type ToolCall struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
}

// Usage counts tokens. CachedTokens is the part of TokensIn served from the provider's cache.
type Usage struct {
	TokensIn     int
	TokensOut    int
	CachedTokens int
}

// Add returns the sum of both usages.
func (u Usage) Add(other Usage) Usage {
	return Usage{u.TokensIn + other.TokensIn, u.TokensOut + other.TokensOut, u.CachedTokens + other.CachedTokens}
}

// Total is what counts against a token budget.
func (u Usage) Total() int { return u.TokensIn + u.TokensOut }

// Message is one entry of a conversation.
type Message struct {
	ID string
	// Position orders messages. The database assigns it.
	Position    int64
	ThreadID    string
	Role        MessageRole
	AgentID     string
	Content     string
	Attachments []Attachment // Only on RoleUser.
	ToolCalls   []ToolCall
	ToolCallID  string // On RoleTool, the call this message answers.
	// LinkedThreadID is the other conversation of a task passed between agents. On RoleAgent,
	// the message is the task itself and the link is where it came from.
	LinkedThreadID string
	Status         MessageStatus
	Provider       string
	Model          string
	Usage          Usage
	// ProviderState is opaque data that only the same provider and model understand.
	ProviderState json.RawMessage
	CreatedAt     time.Time
}

// IsByUser reports whether an event is something the user did, such as undoing changes.
func (m Message) IsByUser() bool { return m.Role == RoleEvent && m.AgentID == "" }

// QueuedMessage is what the user wrote while an agent was working, and no agent read yet.
type QueuedMessage struct {
	ID          string
	ThreadID    string
	Content     string
	Attachments []Attachment
	// Steer makes the message join the work in progress instead of waiting for its end.
	Steer     bool
	CreatedAt time.Time
}

// ValidateMessageText returns the text ready to be saved. Only files need no text.
func ValidateMessageText(text string, attachments int) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" && attachments == 0 {
		return "", invalid("content", "write a message")
	}
	if attachments > MaxAttachments {
		return "", invalid("attachment_ids", "send up to 10 files at a time")
	}
	return text, nil
}

const branchSuffix = " (branch)"

// NewBranch returns an empty conversation that continues from a point of another one.
func NewBranch(from Thread, now time.Time) (Thread, error) {
	title := []rune(strings.TrimSuffix(from.Title, branchSuffix))
	title = title[:min(len(title), maxTitleLength-utf8.RuneCountInString(branchSuffix))]
	branch, err := NewThread(from.AgentID, strings.TrimSpace(string(title))+branchSuffix, now)
	branch.PlanMode, branch.ProjectID = from.PlanMode, from.ProjectID
	return branch, err
}
