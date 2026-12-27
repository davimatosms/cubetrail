package domain

import (
	"regexp"
	"time"
)

// ActionDecision says who or what decided about an action.
type ActionDecision string

const (
	DecidedByNobody ActionDecision = "automatic"   // The action never asks.
	DecidedByPolicy ActionDecision = "permission"  // The permissions of the agent allow it.
	DecidedByFull   ActionDecision = "full_access" // The user gave the agent full access.
	DecidedByRule   ActionDecision = "rule"        // A rule of the user allowed or blocked it.
	DecidedByUser   ActionDecision = "user"
	DecidedByReview ActionDecision = "reviewer" // The automatic reviewer found it safe.
	DecidedByHook   ActionDecision = "hook"     // A hook blocked it.
	DecidedByMode   ActionDecision = "mode"     // The agent could only read.
	DecidedByTime   ActionDecision = "expired"  // Nobody answered.
)

// ActionOutcome says how an action ended.
type ActionOutcome string

const (
	ActionDone        ActionOutcome = "done"
	ActionFailed      ActionOutcome = "failed"
	ActionInterrupted ActionOutcome = "interrupted" // Stopped in the middle, so part of it may have happened.
	ActionNotRun      ActionOutcome = "not_run"
)

// ActionRecord is one line of the log of actions. It never has the data sent to an app, the
// content of a file or the result.
type ActionRecord struct {
	Position  int64
	At        time.Time
	AgentID   string
	AgentName string
	ThreadID  string
	OwnerID   string // The agent of the conversation. Empty when it was deleted.
	Tool      string
	Title     string
	Target    string // The command, or the site.
	Decision  ActionDecision
	Rule      string
	Outcome   ActionOutcome
}

const hiddenSecret = "[hidden]"

var secretPatterns = []struct {
	pattern *regexp.Regexp
	replace string
}{
	{regexp.MustCompile(`(?s)-----BEGIN [A-Z ]*PRIVATE KEY-----.*?(-----END [A-Z ]*PRIVATE KEY-----|$)`), hiddenSecret},
	{regexp.MustCompile(`(?i)\b(bearer|basic)\s+[^\s"']+`), "$1 " + hiddenSecret},
	// NAME=value, "name": "value", --name value and name: value.
	{regexp.MustCompile(`(?i)([\w-]*(?:password|passwd|secret|token|credential|api[_-]?key|access[_-]?key|private[_-]?key)[\w-]*["']?(?:\s*[=:]\s*|\s+))(?:"[^"]*"|'[^']*'|[^\s"'&;|]+)`), "${1}" + hiddenSecret},
	{regexp.MustCompile(`(://[^/\s:@]*:)[^/\s@]+@`), "${1}" + hiddenSecret + "@"},
	{regexp.MustCompile(`\b(?:sk-|sk_live_|rk_live_|gh[pousr]_|github_pat_|glpat-|xox[abeprs]-|AKIA|AIza|hf_|npm_|eyJ)[\w.-]{12,}`), hiddenSecret},
}

// HideSecrets removes what looks like a credential. It prefers to hide too much.
func HideSecrets(text string) string {
	for _, secret := range secretPatterns {
		text = secret.pattern.ReplaceAllString(text, secret.replace)
	}
	return text
}
