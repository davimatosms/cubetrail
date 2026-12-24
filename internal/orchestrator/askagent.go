package orchestrator

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const questionInstructions = "%s, a colleague of your team, asks you something in the middle of a task and keeps the task. You see only this message and can only read. Answer directly and completely, because nobody replies to your answer."

// askAgent gets the answer of a colleague, who works in a conversation apart. It counts as
// a subtask, so a colleague cannot ask others.
type askAgent struct{ splitWork }

// Spec implements tools.Tool.
func (askAgent) Spec() tools.Spec {
	return tools.Spec{
		Name:        "agent_ask",
		Summary:     "Asks a colleague of the team a question and waits for the answer, without passing the task on",
		Description: "Asks a colleague of the team a question and waits for the answer, without passing the task on. The colleague sees nothing of this conversation and can only read the project",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"agent":{"type":"string","description":"The @name of the colleague"},
			"question":{"type":"string","description":"The question with everything needed to answer it"}},"required":["agent","question"]}`),
	}
}

// Prepare implements tools.Tool.
func (t askAgent) Prepare(ctx context.Context, scope tools.Scope, raw json.RawMessage) (tools.Call, error) {
	var arguments struct{ Agent, Question string }
	if err := json.Unmarshal(raw, &arguments); err != nil {
		return tools.Call{}, fmt.Errorf("invalid arguments: %w", err)
	}
	if strings.TrimSpace(arguments.Question) == "" {
		return tools.Call{}, errors.New("the question is empty")
	}
	team, err := t.runner.Store.Agents(ctx)
	if err != nil {
		return tools.Call{}, err
	}
	slug := strings.ToLower(strings.TrimPrefix(strings.TrimSpace(arguments.Agent), "@"))
	for _, colleague := range team {
		if colleague.Slug != slug || colleague.ID == scope.Agent.ID {
			continue
		}
		question := subtaskRequest{
			Title: "Question to " + colleague.Name, Prompt: arguments.Question, agent: colleague,
			instructions: fmt.Sprintf(questionInstructions, scope.Agent.Name),
		}
		return tools.Call{Title: "Ask " + colleague.Name, Risk: tools.RiskNone, Run: func(ctx context.Context) (string, error) {
			if err := t.limits.beforeSubtasks(1); err != nil {
				return "", err
			}
			return t.run(ctx, scope, []subtaskRequest{question})
		}}, nil
	}
	return tools.Call{}, fmt.Errorf("there is no colleague named %q", arguments.Agent)
}

// consultedDir respects a colleague that must not see the project.
func consultedDir(colleague domain.Agent, dir, projectDir string) string {
	if colleague.WorkspaceMode == domain.WorkspaceNone {
		return ""
	}
	return cmp.Or(dir, projectDir)
}
