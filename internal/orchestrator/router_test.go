package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
)

var testTeam = []domain.Agent{{ID: "1", Slug: "architect"}, {ID: "2", Slug: "coder"}, {ID: "3", Slug: "coder-2"}}

func slugs(agents []domain.Agent) string {
	var names []string
	for _, agent := range agents {
		names = append(names, agent.Slug)
	}
	return strings.Join(names, " ")
}

func TestRecipientsFollowMentions(t *testing.T) {
	cases := map[string]string{
		"faça um plano":                  "architect",
		"@coder corrija":                 "coder",
		"peça ao @Coder-2, por favor":    "coder-2",
		"(@coder) e @architect e @coder": "coder architect",
		"escreva para eu@coder.com":      "architect",
		"@ninguem está aí?":              "architect",
	}
	for text, want := range cases {
		if got := slugs(recipients(text, testTeam, testTeam[0])); got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestHandoffNeedsALineOfItsOwn(t *testing.T) {
	cases := map[string]string{
		"Plano pronto.\n\n@coder altere o guard.go":       "coder: altere o guard.go|",
		"@Coder faça A\nem dois passos\n@coder-2: faça É": "coder: faça A\nem dois passos|coder-2: faça É|",
		"@coder faça A\n@coder faça B":                    "coder: faça A\n\nfaça B|",
		"**@coder** altere o guard.go":                    "coder: altere o guard.go|",
		"O @coder já fez isso.":                           "",
		"@coder":                                          "",
		"@architect falo comigo mesmo":                    "",
	}
	for text, want := range cases {
		var got string
		for _, task := range handoffs(text, testTeam, testTeam[0]) {
			got += task.target.Slug + ": " + task.task + "|"
		}
		if got != want {
			t.Errorf("%q: got %q, want %q", text, got, want)
		}
	}
}

func TestDelegationRunsTheOtherAgentAndIsRecorded(t *testing.T) {
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if strings.HasPrefix(request.Messages[0].Content, "You are Architect") {
			return llm.Response{Text: "Plano feito.\n@coder execute"}, nil
		}
		return llm.Response{Text: "Feito."}, nil
	}))
	f.send(t, "@architect planeje")
	f.waitUntilIdle(t)
	var got []string
	for _, message := range f.messages(t) {
		got = append(got, string(message.Role)+" "+message.AgentID)
	}
	if want := "user |agent arquiteto|event arquiteto|agent coder"; strings.Join(got, "|") != want {
		t.Fatalf("got %q, want %q", strings.Join(got, "|"), want)
	}
}

func TestCircularDelegationStops(t *testing.T) {
	answers := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		answers++
		if strings.HasPrefix(request.Messages[0].Content, "You are Coder") {
			return llm.Response{Text: "@reviewer revise"}, nil
		}
		return llm.Response{Text: "@coder corrija"}, nil
	}))
	f.send(t, "comece")
	f.waitFor(t, events.AgentError)
	f.waitUntilIdle(t)
	if answers != maxHandoffs+1 {
		t.Fatalf("got %d answers, want %d", answers, maxHandoffs+1)
	}
}
