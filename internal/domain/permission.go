package domain

import (
	"regexp"
	"strings"
	"time"
)

// RuleEffect is what a rule does with the requests it matches.
type RuleEffect string

const (
	RuleAllow RuleEffect = "allow"
	RuleDeny  RuleEffect = "deny"
)

const maxRulePattern = 500

// RuleSubject is what the rules of the user look at. The zero value has no rules.
type RuleSubject struct {
	Kind         RuleKind
	ConnectionID string // Empty for a command.
	Text         string // The command, or the name of the action of the app.
}

// PermissionRule is a decision of the user that is worth for the next requests too.
type PermissionRule struct {
	ID        string
	ProjectID string // Empty for every project.
	AgentID   string // Empty for every agent.
	// ConnectionID ties the rule to one connected app, so another with the same name gets nothing.
	ConnectionID string
	Kind         RuleKind
	Pattern      string
	Effect       RuleEffect
	CreatedAt    time.Time
}

// NewCommandRule validates a rule written by the user.
func NewCommandRule(agentID, pattern string, effect RuleEffect, now time.Time) (PermissionRule, error) {
	pattern = strings.TrimSpace(pattern)
	switch {
	case effect != RuleAllow && effect != RuleDeny:
		return PermissionRule{}, invalid("effect", "choose allow or never")
	case pattern == "":
		return PermissionRule{}, invalid("pattern", "write a command")
	case len(pattern) > maxRulePattern || strings.ContainsAny(pattern, "\n\r"):
		return PermissionRule{}, invalid("pattern", "use one line, with up to 500 characters")
	case effect == RuleAllow && strings.Contains(pattern, "*") && commandSeparators.MatchString(pattern):
		return PermissionRule{}, invalid("pattern", "a rule with * covers one command at a time, without ; & | < > $ or quotes around commands")
	}
	return PermissionRule{ID: NewID(), AgentID: agentID, Pattern: pattern, Effect: effect, CreatedAt: now}, nil
}

// CanAlwaysAllow says whether "always allow" can turn this subject into a rule that covers
// exactly it. A * in the command would become a wildcard.
func (s RuleSubject) CanAlwaysAllow() bool {
	return s.Text != "" && len(s.Text) <= maxRulePattern && (s.ConnectionID != "" || s.Kind != "" || !strings.ContainsAny(s.Text, "*\n\r"))
}

// DecideByRules returns the effect of the rules on a request, or "" when none applies. Deny wins.
func DecideByRules(rules []PermissionRule, agentID string, subject RuleSubject) (RuleEffect, PermissionRule) {
	var allowed PermissionRule
	for _, rule := range rules {
		if subject.Text == "" || rule.Kind != subject.Kind || rule.ConnectionID != subject.ConnectionID || rule.AgentID != "" && rule.AgentID != agentID || !rule.matches(subject) {
			continue
		}
		if rule.Effect == RuleDeny {
			return RuleDeny, rule
		}
		allowed = rule
	}
	return allowed.Effect, allowed
}

// commandSeparators start another command, or make the shell build one.
var commandSeparators = regexp.MustCompile("[;&|<>$`(){}\\n\\r]")

func (r PermissionRule) matches(subject RuleSubject) bool {
	if r.Kind == RuleSite {
		return matchesSite(r.Pattern, subject.Text)
	}
	if r.ConnectionID != "" || r.Kind == RuleSearch {
		return r.Pattern == subject.Text
	}
	if r.Effect == RuleDeny {
		// Any part of a longer command is enough. This catches what an agent writes plainly, not
		// a command hidden on purpose: the sandbox is what holds in that case.
		for _, part := range append(commandSeparators.Split(subject.Text, -1), subject.Text) {
			if matchesPattern(r.Pattern, part) {
				return true
			}
		}
		return false
	}
	if !strings.Contains(r.Pattern, "*") {
		return r.Pattern == strings.TrimSpace(subject.Text)
	}
	// Otherwise "npm run *" would also allow "npm run x; anything".
	return !commandSeparators.MatchString(subject.Text) && matchesPattern(r.Pattern, subject.Text)
}

// matchesPattern compares a command with a pattern where * is any text. "curl *" also matches "curl".
func matchesPattern(pattern, command string) bool {
	pattern, command = strings.Join(strings.Fields(pattern), " "), strings.Join(strings.Fields(command), " ")
	if base, found := strings.CutSuffix(pattern, " *"); found && base == command {
		return true
	}
	expression := strings.ReplaceAll(regexp.QuoteMeta(pattern), `\*`, ".*")
	return regexp.MustCompile("^" + expression + "$").MatchString(command)
}
