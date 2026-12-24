package domain

import (
	"regexp"
	"strings"
	"time"
)

// RuleKind is what a rule covers. The zero value is a command, or the action of an app.
type RuleKind string

const (
	RuleSite   RuleKind = "site"   // Pages that the agents read. The text is the host.
	RuleSearch RuleKind = "search" // Searching the web.
)

var sitePattern = regexp.MustCompile(`^(\*\.)?([a-z0-9]([a-z0-9-]*[a-z0-9])?\.)+[a-z0-9-]*[a-z0-9]$`)

// NewSiteRule validates a rule such as "docs.example.com" or "*.example.com".
func NewSiteRule(agentID, pattern string, effect RuleEffect, now time.Time) (PermissionRule, error) {
	pattern = strings.ToLower(strings.TrimSpace(pattern))
	if effect != RuleAllow && effect != RuleDeny {
		return PermissionRule{}, invalid("effect", "choose allow or never")
	}
	if len(pattern) > maxRulePattern || !sitePattern.MatchString(pattern) {
		return PermissionRule{}, invalid("pattern", "write only the site, such as docs.example.com or *.example.com")
	}
	return PermissionRule{ID: NewID(), AgentID: agentID, Kind: RuleSite, Pattern: pattern, Effect: effect, CreatedAt: now}, nil
}

// matchesSite compares a host with a pattern. "*.example.com" also covers "example.com".
func matchesSite(pattern, host string) bool {
	base, isWildcard := strings.CutPrefix(pattern, "*.")
	return host == base || isWildcard && strings.HasSuffix(host, "."+base)
}
