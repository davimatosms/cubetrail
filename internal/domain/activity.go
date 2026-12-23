package domain

import "time"

// ActivityKind says what an entry of the history is about.
type ActivityKind string

const (
	ActivityAnswer   ActivityKind = "answer"   // The last text of an agent in a turn.
	ActivityEvent    ActivityKind = "event"    // A delegation, a failure, a summary.
	ActivityApproval ActivityKind = "approval" // A request that is no longer pending.
	ActivitySchedule ActivityKind = "schedule" // An execution of a scheduled task.
)

// Activity is one entry of the history of the agents.
type Activity struct {
	ID       string
	Kind     ActivityKind
	AgentID  string
	ThreadID string
	Text     string // The beginning of the answer, or the title of the request or task.
	Status   string // Of the message, of the approval or of the execution.
	At       time.Time
}

// Period limits a search. A zero limit is open. Until is not included.
type Period struct{ Since, Until time.Time }

// AgentUsage is what one agent spent on one model.
type AgentUsage struct {
	AgentID  string
	Provider string
	Model    string
	Usage    Usage
}
