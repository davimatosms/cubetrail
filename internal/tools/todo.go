package tools

import (
	"context"
	"encoding/json"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// WriteTodos shows the user the steps of a long work.
type WriteTodos struct {
	Save func(ctx context.Context, threadID string, todos []domain.Todo) error
}

// Spec implements Tool.
func (WriteTodos) Spec() Spec {
	return Spec{
		Name:    "todo_write",
		Summary: "Shows the user the steps of the work. Use it for work with three or more steps: send the whole list at the start and again whenever a step starts or ends, with one step in progress at a time. An empty list removes it",
		Schema: json.RawMessage(`{"type":"object","properties":{"todos":{"type":"array","items":{"type":"object","properties":{
			"text":{"type":"string","description":"Short, in the user's language"},
			"status":{"type":"string","enum":["pending","in_progress","done"]}},"required":["text","status"]}}},"required":["todos"]}`),
		Core: true,
	}
}

// Prepare implements Tool.
func (t WriteTodos) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Todos []domain.Todo `json:"todos"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	todos, err := domain.ValidateTodos(arguments.Todos)
	if err != nil {
		return Call{}, err
	}
	return Call{Title: "Update the steps", Risk: RiskNone, Run: func(ctx context.Context) (string, error) {
		return "Updated.", t.Save(ctx, scope.ThreadID, todos)
	}}, nil
}
