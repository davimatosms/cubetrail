package domain

import (
	"encoding/json"
	"time"
	"unicode/utf8"
)

// ApprovalStatus is the state of a request for the user's permission.
type ApprovalStatus string

const (
	ApprovalPending  ApprovalStatus = "pending"
	ApprovalApproved ApprovalStatus = "approved"
	ApprovalRejected ApprovalStatus = "rejected"
	ApprovalExpired  ApprovalStatus = "expired" // Nobody answered before the turn ended.
)

// ApprovalAnswer is what the user decided about a request.
type ApprovalAnswer struct {
	Decision ApprovalStatus `json:"decision"`
	Always   bool           `json:"always"`  // Approve the next equal requests too.
	Comment  string         `json:"comment"` // The answer to a question, or what to do instead.
	// Edits are new texts for the data of an app, by name.
	Edits map[string]string `json:"edits"`
	// Details replaces what the request shows, after the edits.
	Details json.RawMessage `json:"-"`
}

const maxApprovalComment = 4000

// Validate checks an answer that came from the user.
func (a ApprovalAnswer) Validate() error {
	switch {
	case a.Decision != ApprovalApproved && a.Decision != ApprovalRejected:
		return invalid("decision", "the decision must be approved or rejected")
	case a.Always && a.Decision != ApprovalApproved:
		return invalid("always", "only an approval can be repeated")
	case len(a.Edits) > 0 && a.Decision != ApprovalApproved:
		return invalid("edits", "only an approval can have edits")
	case utf8.RuneCountInString(a.Comment) > maxApprovalComment:
		return invalid("comment", "use up to 4000 characters")
	}
	return nil
}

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
	// Comment is what the user answered.
	Comment string `json:"comment,omitempty"`
	// CanAlwaysAllow means that Rule can become a rule, so the user is not asked again.
	CanAlwaysAllow bool        `json:"can_always_allow"`
	Rule           RuleSubject `json:"-"`
	// Concern is why the automatic reviewer left the decision to the user.
	Concern string `json:"concern"`
}
