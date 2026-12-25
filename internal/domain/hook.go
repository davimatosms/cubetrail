package domain

import (
	"path"
	"strings"
	"time"
)

// HookMoment says when a hook runs.
type HookMoment string

const (
	HookBefore HookMoment = "before" // It can block the action.
	HookAfter  HookMoment = "after"
)

const (
	maxHookCommand = 2000
	maxHookTool    = 100
)

// Hook is a program that runs around the actions of the agents.
type Hook struct {
	ID        string
	Moment    HookMoment
	Tool      string // Name of the tool, where * is any text.
	Command   string
	CreatedAt time.Time
}

// NewHook checks the data of a hook.
func NewHook(moment HookMoment, tool, command string, now time.Time) (Hook, error) {
	tool, command = strings.TrimSpace(tool), strings.TrimSpace(command)
	if moment != HookBefore && moment != HookAfter {
		return Hook{}, &ValidationError{Field: "moment", Message: "choose before or after"}
	}
	if _, err := path.Match(tool, ""); err != nil || tool == "" || len(tool) > maxHookTool {
		return Hook{}, &ValidationError{Field: "tool", Message: "enter the name of a tool, or * for all"}
	}
	if command == "" || len(command) > maxHookCommand {
		return Hook{}, &ValidationError{Field: "command", Message: "enter a command of up to 2000 characters"}
	}
	return Hook{ID: NewID(), Moment: moment, Tool: tool, Command: command, CreatedAt: now}, nil
}

// Covers says whether the hook runs for this tool at this moment.
func (h Hook) Covers(moment HookMoment, tool string) bool {
	matches, err := path.Match(h.Tool, tool)
	return h.Moment == moment && matches && err == nil
}
