package tools

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

const maxQuestionOptions = 4

// QuestionDetails is what the user reads and chooses from.
type QuestionDetails struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
}

// AskUser waits for a choice of the user in the middle of the work.
type AskUser struct{}

// Spec implements Tool.
func (AskUser) Spec() Spec {
	return Spec{
		Name:    "ask_user",
		Summary: "Asks the user to choose between 2 to 4 options and waits. Use it when the answer changes the work and nothing in the project tells it. The user can also write another answer",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"question":{"type":"string","description":"In the user's language"},
			"options":{"type":"array","minItems":2,"maxItems":4,"items":{"type":"string"},"description":"Short answers, the recommended one first"}},"required":["question","options"]}`),
		Core: true,
	}
}

// Prepare implements Tool.
func (AskUser) Prepare(_ context.Context, _ Scope, raw json.RawMessage) (Call, error) {
	details, err := decodeArguments[QuestionDetails](raw)
	if err != nil {
		return Call{}, err
	}
	details.Question = strings.TrimSpace(details.Question)
	for index, option := range details.Options {
		details.Options[index] = strings.TrimSpace(option)
	}
	switch {
	case details.Question == "":
		return Call{}, errors.New("the question is empty")
	case len(details.Options) < 2 || len(details.Options) > maxQuestionOptions:
		return Call{}, errors.New("send from 2 to 4 options")
	case slices.Contains(details.Options, ""):
		return Call{}, errors.New("an option is empty")
	case hasRepeated(details.Options):
		return Call{}, errors.New("the options must be different")
	}
	return Call{Title: "Ask a question", Risk: RiskAlwaysAsk, IsQuestion: true, Details: details}, nil
}

func hasRepeated(options []string) bool {
	sorted := slices.Sorted(slices.Values(options))
	return len(slices.Compact(sorted)) < len(options)
}
