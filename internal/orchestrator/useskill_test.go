package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/skills"
)

func TestOnlyTheNameOfASkillIsInThePromptUntilItIsUsed(t *testing.T) {
	step := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if step++; step == 1 {
			prompt := request.Messages[0].Content
			if !strings.Contains(prompt, "- notes: Writes the notes") || strings.Contains(prompt, "LIST THE COMMITS") || !hasTool(request, "skill_use") {
				t.Errorf("got %q", prompt)
			}
			return askTool("c1", "skill_use", `{"name":"notes"}`), nil
		}
		return llm.Response{Text: lastMessage(request).Content}, nil
	}))
	if err := f.runner.Skills.Create(skills.Skill{Name: "notes", Description: "Writes the notes", Steps: "LIST THE COMMITS"}); err != nil {
		t.Fatal(err)
	}
	f.send(t, "write them")
	f.waitUntilIdle(t)
	messages := f.messages(t)
	if last := messages[len(messages)-1]; !strings.Contains(last.Content, "LIST THE COMMITS") {
		t.Fatalf("got %q", last.Content)
	}
}

func TestAgentWithoutSkillsHasNoToolForThem(t *testing.T) {
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if hasTool(request, "skill_use") || strings.Contains(request.Messages[0].Content, "# Skills") {
			t.Error("the agent pays for skills it does not have")
		}
		return llm.Response{Text: "ok"}, nil
	}))
	f.send(t, "hi")
	f.waitUntilIdle(t)
}
