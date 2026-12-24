package orchestrator

import (
	"context"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/skills"
)

func TestSkillIsSavedOnlyAfterTheUserReviewsIt(t *testing.T) {
	step := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return askTool("c1", "skill_save", `{"name":"Bad Name","description":"d","steps":"s"}`), nil
		case 2:
			return askTool("c2", "skill_save", `{"name":"notes","description":"Writes notes","steps":"too short"}`), nil
		case 3:
			return askTool("c3", "skill_save", `{"name":"notes","description":"Writes notes","steps":"1. List"}`), nil
		}
		return llm.Response{Text: "ok"}, nil
	}))
	if err := f.runner.Skills.Create(skills.Skill{Name: "notes", Description: "old", Steps: "old"}); err != nil {
		t.Fatal(err)
	}
	f.send(t, "save this as a skill")

	for _, answer := range []domain.ApprovalAnswer{{Decision: domain.ApprovalRejected, Comment: "more steps"}, {Decision: domain.ApprovalApproved}} {
		request := f.waitFor(t, events.ApprovalRequired)
		if saved, err := f.runner.Skills.All(t.Context(), ""); err != nil || saved[0].Steps != "old" || !strings.HasPrefix(request["title"].(string), "Replace") {
			t.Fatalf("saved before the review: %+v, %v, %v", saved, request["title"], err)
		}
		if _, err := f.runner.Decide(t.Context(), request["id"].(string), answer); err != nil {
			t.Fatal(err)
		}
	}
	f.waitUntilIdle(t)
	if saved, err := f.runner.Skills.All(t.Context(), ""); err != nil || len(saved) != 1 || saved[0].Steps != "1. List" {
		t.Fatalf("got %+v, %v", saved, err)
	}
}
