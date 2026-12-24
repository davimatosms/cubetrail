package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestAgentAsksAColleagueAndKeepsTheTask(t *testing.T) {
	step := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if last := lastMessage(request); strings.Contains(last.Content, "a colleague of your team, asks you") {
			if !strings.Contains(last.Content, "Coder") || !strings.Contains(last.Content, "is it safe?") || hasTool(request, "agent_ask") {
				t.Errorf("got %q", last.Content)
			}
			return llm.Response{Text: "yes, it is"}, nil
		}
		switch step++; step {
		case 1:
			return askTool("c1", "agent_ask", `{"agent":"@nobody","question":"hi"}`), nil
		case 2:
			return askTool("c2", "agent_ask", `{"agent":"@reviewer","question":"is it safe?"}`), nil
		}
		return llm.Response{Text: "The reviewer said: " + lastMessage(request).Content}, nil
	}))
	f.send(t, "check")
	f.waitUntilIdle(t)
	messages := f.messages(t)
	last := messages[len(messages)-1]
	if last.AgentID != "coder" || !strings.Contains(last.Content, "yes, it is") {
		t.Fatalf("got %+v", last)
	}
	if !strings.Contains(messages[2].Content, `no colleague named "@nobody"`) {
		t.Fatalf("got %q", messages[2].Content)
	}
}

func TestColleagueWithoutWorkspaceDoesNotSeeTheProject(t *testing.T) {
	if got := consultedDir(domain.Agent{WorkspaceMode: domain.WorkspaceNone}, "/a", "/b"); got != "" {
		t.Fatalf("got %q", got)
	}
	if got := consultedDir(domain.Agent{WorkspaceMode: domain.WorkspaceShared}, "", "/b"); got != "/b" {
		t.Fatalf("got %q", got)
	}
}
