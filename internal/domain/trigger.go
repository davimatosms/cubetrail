package domain

import (
	"encoding/json"
	"strings"
)

// MaxTriggeredRuns bounds, per hour, how often a trigger starts a task.
const MaxTriggeredRuns = 3

const maxTriggerArguments = 4_000

// TriggerKind is what a task watches.
type TriggerKind string

// Kinds of trigger. The zero value starts the task at its times.
const (
	TriggerProject TriggerKind = "project" // Files or commits of the project.
	TriggerApp     TriggerKind = "app"     // The answer of a tool that only reads.
)

// Trigger makes a task start when something changed since the last check. The times of the
// task become the times of the checks.
type Trigger struct {
	Kind         TriggerKind     `json:"kind"`
	ConnectionID string          `json:"connection_id,omitempty"`
	Tool         string          `json:"tool,omitempty"`
	Arguments    json.RawMessage `json:"arguments,omitempty"`
}

func (t *Trigger) validate() error {
	switch t.Kind {
	case "", TriggerProject:
		*t = Trigger{Kind: t.Kind}
		return nil
	case TriggerApp:
	default:
		return invalid("trigger", "unknown trigger")
	}
	if t.ConnectionID == "" || strings.TrimSpace(t.Tool) == "" {
		return invalid("trigger", "choose the app and what to check in it")
	}
	if len(t.Arguments) == 0 {
		t.Arguments = json.RawMessage("{}")
	}
	var object map[string]json.RawMessage
	if len(t.Arguments) > maxTriggerArguments || json.Unmarshal(t.Arguments, &object) != nil || object == nil {
		return invalid("trigger", "the options of the check must be a JSON object")
	}
	return nil
}
