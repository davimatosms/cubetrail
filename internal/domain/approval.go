package domain

import (
	"encoding/json"
	"time"
)

// ApprovalStatus is the state of a request for the user's permission.
type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
	ApprovalExpired  ApprovalStatus = "expired" // Nobody answered before the turn ended.
)

// Approval asks the user whether an agent may do something.
type Approval struct {
	ID         string          `json:"id"`
	ThreadID   string          `json:"thread_id"`
	AgentID    string          `json:"agent_id"`
	ToolCallID string          `json:"tool_call_id"`
	ToolName   string          `json:"tool_name"`
	Title      string          `json:"title"`
	Details    json.RawMessage `json:"details"`
	Status     ApprovalStatus  `json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
	// CanAlwaysAllow means that Rule can become a rule, so the user is not asked again.
	CanAlwaysAllow bool        `json:"can_always_allow"`
	Rule           RuleSubject `json:"-"`
}
