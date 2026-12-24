package domain

import (
	"testing"
	"time"
)

func TestSiteRules(t *testing.T) {
	for _, pattern := range []string{"", "*", "https://example.com", "example.com/docs", "*.*.com", "a b.com"} {
		if _, err := NewSiteRule("", pattern, RuleAllow, time.Now()); err == nil {
			t.Errorf("accepted %q", pattern)
		}
	}
	allow, err := NewSiteRule("", "*.Example.com", RuleAllow, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	deny, err := NewSiteRule("", "private.example.com", RuleDeny, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	command := PermissionRule{Pattern: "*", Effect: RuleAllow}
	for host, want := range map[string]RuleEffect{
		"example.com": RuleAllow, "docs.example.com": RuleAllow, "private.example.com": RuleDeny,
		"badexample.com": "", "example.com.evil.net": "",
	} {
		if got, _ := DecideByRules([]PermissionRule{command, allow, deny}, "coder", RuleSubject{Kind: RuleSite, Text: host}); got != want {
			t.Errorf("%s: got %q, want %q", host, got, want)
		}
	}
	if got, _ := DecideByRules([]PermissionRule{allow}, "coder", RuleSubject{Text: "example.com"}); got != "" {
		t.Errorf("a site rule covered a command: %q", got)
	}
}
