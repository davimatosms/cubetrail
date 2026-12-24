package domain

import (
	"testing"
	"time"
)

func rule(effect RuleEffect, agentID, pattern string) PermissionRule {
	return PermissionRule{AgentID: agentID, Pattern: pattern, Effect: effect}
}

func TestRulesDecideCommands(t *testing.T) {
	rules := []PermissionRule{
		rule(RuleAllow, "coder", "npm test"), rule(RuleAllow, "coder", "npm run *"), rule(RuleAllow, "", "a && b"),
		rule(RuleDeny, "", "curl *"), rule(RuleAllow, "", "curl *"), rule(RuleDeny, "coder", "npm run deploy"),
		{ConnectionID: "github", Pattern: "create_issue", Effect: RuleAllow},
	}
	for command, want := range map[string]RuleEffect{
		"npm test": RuleAllow, " npm test ": RuleAllow, "npm tests": "", "npm test; ls": "", "npm run build": RuleAllow, "npm run": RuleAllow,
		"npm run x; rm a": "", "npm run x && ls": "", "npm run $(ls)": "", "npm run `ls`": "", "npm run x > y": "", "npm run x\nls": "", "xnpm run a": "",
		"a && b": RuleAllow, "a && c": "", "create_issue": "",
		"curl x": RuleDeny, "curl": RuleDeny, "cd x && curl  y": RuleDeny, "echo $(curl y)": RuleDeny, "curly": "", "npm  run deploy": RuleDeny,
	} {
		if got, _ := DecideByRules(rules, "coder", RuleSubject{Text: command}); got != want {
			t.Errorf("%q: got %q, want %q", command, got, want)
		}
	}
	for subject, want := range map[RuleSubject]RuleEffect{
		{ConnectionID: "github", Text: "create_issue"}: RuleAllow, {ConnectionID: "github", Text: "delete_repo"}: "", {ConnectionID: "other", Text: "create_issue"}: "", {}: "",
	} {
		if got, _ := DecideByRules(rules, "coder", subject); got != want {
			t.Errorf("%+v: got %q, want %q", subject, got, want)
		}
	}
	if got, _ := DecideByRules(rules, "reviewer", RuleSubject{Text: "npm test"}); got != "" {
		t.Errorf("a rule of another agent was used: %q", got)
	}
}

func TestCommandRuleIsValidated(t *testing.T) {
	for pattern, valid := range map[string]bool{"npm run *": true, "a && b": true, "": false, "a\nb": false, "npm run * && x": false} {
		if _, err := NewCommandRule("", pattern, RuleAllow, time.Now()); (err == nil) != valid {
			t.Errorf("%q: %v", pattern, err)
		}
	}
	if (RuleSubject{Text: "ls *.txt"}).CanAlwaysAllow() || !(RuleSubject{Text: "ls"}).CanAlwaysAllow() {
		t.Error("only a command without * can be always allowed")
	}
}
