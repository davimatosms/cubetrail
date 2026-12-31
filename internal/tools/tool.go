// Package tools gives agents the ability to act on the project.
package tools

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// Risk says when a call needs the user's approval. The zero value is the strictest, so a
// tool that forgets to classify itself is treated as sensitive.
type Risk int

const (
	RiskAlwaysAsk     Risk = iota // Approval is required whatever the agent's permissions and the rules.
	RiskAskUnlessRule             // Approval is required, unless a rule of the user allows it.
	RiskFollowsPolicy             // The agent's permission for the action decides.
	RiskNone                      // Changes nothing the user cares about.
)

// Scope is where and on behalf of whom a tool runs.
type Scope struct {
	Agent    domain.Agent
	ThreadID string
	// Dir is the folder the agent may touch. Empty when there is none.
	Dir string
	// Project is where the conversation works. Its folder is not always the one of Dir.
	Project domain.Project
	// ParentID is the conversation that split this work. Empty outside a subtask.
	ParentID string
	// ReadOnly is for the main agent, and for the subtasks that share the folder with other work.
	ReadOnly bool
	// Attach puts a file in the result that the user sees. Set for each call.
	Attach func(ctx context.Context, name string, content []byte) error
	// KeepBackup saves how a file was before a change, so that the user can undo it. Optional.
	KeepBackup func(ctx context.Context, backup domain.FileBackup) error
	// CommandEnded is told when a background command ends without being stopped. It may block.
	// Empty when the work is over with the answer, so the agent has to wait for the command.
	CommandEnded func(EndedCommand)
}

// Conversation is the one the user sees, where approvals and modes live.
func (s Scope) Conversation() string { return cmp.Or(s.ParentID, s.ThreadID) }

// Spec describes a tool to the model.
type Spec struct {
	Name    string
	Summary string // One line.
	// Description replaces the summary once the tool is loaded. Optional.
	Description string
	Schema      json.RawMessage
	// Core tools are always sent with their schema. The others are loaded on demand.
	Core bool
}

// Call is a validated request, ready to run. Preparing and running are separate steps so
// that the user approves exactly what will happen.
type Call struct {
	Title      string // What will happen, for the user: "Alterar guard.go".
	Action     domain.Action
	Risk       Risk
	Details    any                // Shown in the approval, such as a diff. Encoded as JSON.
	Subject    domain.RuleSubject // What the rules of the user look at. Optional.
	OnlyReads  bool               // Accepted in plan mode, even when it asks first.
	IsPlan     bool               // Presents a plan. Accepted in plan mode.
	IsQuestion bool               // The result is what the user answers.
	Run        func(ctx context.Context) (string, error)
	// Edit returns the same call with the texts that the user changed. Nil when they cannot.
	Edit func(edits map[string]string) (Call, error)
}

// FreedByFullAccess tells whether the full access of the agent replaces the question to the user.
// It covers every action. A plan still waits, because the user turned the plan mode on to read it.
func (c Call) FreedByFullAccess(agent domain.Agent) bool {
	return agent.FullAccess && c.Risk != RiskNone && !c.IsPlan
}

// NeedsApproval applies the agent's permissions to the call.
func (c Call) NeedsApproval(agent domain.Agent) bool {
	switch c.Risk {
	case RiskNone:
		return false
	case RiskFollowsPolicy:
		return agent.Permissions.PolicyFor(c.Action) != domain.PolicyAllow
	default:
		return true
	}
}

// ChangesNothing says whether the call is accepted in plan mode.
func (c Call) ChangesNothing() bool {
	return c.IsPlan || c.IsQuestion || c.OnlyReads || c.Risk == RiskNone || c.Action == domain.ActionReadFiles
}

// CanAlwaysAllow says whether the user may allow this call and the next equal ones at once.
func (c Call) CanAlwaysAllow() bool {
	return c.Risk != RiskAlwaysAsk && c.Subject.CanAlwaysAllow()
}

// Tool is something an agent can do.
type Tool interface {
	Spec() Spec
	// Prepare validates the arguments without causing any effect.
	Prepare(ctx context.Context, scope Scope, arguments json.RawMessage) (Call, error)
}

// ErrNoProject means the tool needs a folder and the agent has none.
var ErrNoProject = errors.New("no project folder available for this agent")

// decodeArguments is strict, so that the model learns about misspelled fields.
func decodeArguments[T any](raw json.RawMessage) (T, error) {
	var arguments T
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&arguments); err != nil {
		return arguments, fmt.Errorf("invalid arguments: %w", err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return arguments, errors.New("invalid arguments: send a single JSON object")
	}
	return arguments, nil
}

// Truncate keeps the beginning and the end of a long output, where the useful part of
// logs and files usually is, and says how much was left out.
func Truncate(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	head := limit * 2 / 3
	tail := limit - head
	return fmt.Sprintf("%s\n[… %d characters omitted …]\n%s", string(runes[:head]), len(runes)-limit, string(runes[len(runes)-tail:]))
}
