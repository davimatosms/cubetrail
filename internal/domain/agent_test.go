package domain

import (
	"errors"
	"testing"
	"time"
)

func validDraft() Agent {
	return Agent{Name: "Pesquisador", Role: "Pesquisa", Color: "lime", Accessory: "gradcap"}
}

func TestSlugifyIsSafeForMentionsAndFolders(t *testing.T) {
	cases := map[string]string{
		"Revisão de Código": "revisao-de-codigo",
		"  Coder 2! ":       "coder-2",
		"../../etc":         "etc",
		"日本":                "",
	}
	for name, want := range cases {
		if got := Slugify(name); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestNewAgentAsksBeforeChangingAnything(t *testing.T) {
	draft := validDraft()
	draft.Permissions = Permissions{ActionReadFiles: PolicyAsk}
	agent, err := NewAgent(draft, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []Action{ActionReadFiles, ActionWriteFiles, ActionRunCommands, "unknown"} {
		if got := agent.Permissions.PolicyFor(action); got != PolicyAsk {
			t.Errorf("%s: got %q, want ask", action, got)
		}
	}
	if agent.MaxSteps != DefaultMaxSteps || agent.WorkspaceMode != WorkspaceShared {
		t.Errorf("defaults not applied: %+v", agent)
	}
}

func TestNewAgentRejectsInvalidFields(t *testing.T) {
	cases := map[string]struct {
		change func(*Agent)
		field  string
	}{
		"blank name":         {func(a *Agent) { a.Name = "  " }, "name"},
		"name without slug":  {func(a *Agent) { a.Name = "!!!" }, "name"},
		"model w/o provider": {func(a *Agent) { a.Model = "qwen3:8b" }, "model"},
		"negative steps":     {func(a *Agent) { a.MaxSteps = -1 }, "max_steps"},
		"unknown color":      {func(a *Agent) { a.Color = "black" }, "color"},
		"unknown accessory":  {func(a *Agent) { a.Accessory = "crown" }, "accessory"},
		"unknown piece": {func(a *Agent) {
			a.Look = &Look{Head: "antlers", Face: "none", Neck: "none", Outfit: "none", Hand: "mug"}
		}, "look"},
		"missing piece": {func(a *Agent) { a.Look = &Look{Head: "cap"} }, "look"},
		"unknown tint": {func(a *Agent) {
			a.Look = &Look{Head: "cap", Face: "none", Neck: "none", Outfit: "none", Hand: "mug", Tints: map[string]string{"head": "url(x)"}}
		}, "look"},
		"unknown workspace": {func(a *Agent) { a.WorkspaceMode = "cloud" }, "workspace_mode"},
		"unknown action":    {func(a *Agent) { a.Permissions = Permissions{"fly": PolicyAllow} }, "permissions"},
		"unknown policy":    {func(a *Agent) { a.Permissions = Permissions{ActionReadFiles: "maybe"} }, "permissions"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			draft := validDraft()
			tc.change(&draft)
			_, err := NewAgent(draft, time.Now())
			var validation *ValidationError
			if !errors.As(err, &validation) || validation.Field != tc.field {
				t.Fatalf("got %v, want an error on %q", err, tc.field)
			}
		})
	}
}
