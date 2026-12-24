package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// PlanDetails is the plan the user reads before approving.
type PlanDetails struct {
	Plan string `json:"plan"`
}

// SubmitPlan asks the user to approve a plan, which ends the plan mode of the conversation.
type SubmitPlan struct {
	Leave func(ctx context.Context, threadID string) error
}

// Spec implements Tool.
func (SubmitPlan) Spec() Spec {
	return Spec{
		Name:    "plan_submit",
		Summary: "This conversation is in plan mode: you can only read, and every action that changes something is refused. Study what the task needs, then send here the complete plan, in Markdown and in the user's language: what changes, in which files, and how to check it. The user approves it or answers with what to change. Once approved, carry it out",
		Schema:  json.RawMessage(`{"type":"object","properties":{"plan":{"type":"string"}},"required":["plan"]}`),
		Core:    true,
	}
}

// Prepare implements Tool.
func (t SubmitPlan) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[PlanDetails](raw)
	if err != nil {
		return Call{}, err
	}
	if strings.TrimSpace(arguments.Plan) == "" {
		return Call{}, errors.New("the plan is empty")
	}
	return Call{Title: "Follow this plan", Risk: RiskAlwaysAsk, IsPlan: true, Details: arguments, Run: func(ctx context.Context) (string, error) {
		return "The user approved the plan. Carry it out now.", t.Leave(ctx, scope.ThreadID)
	}}, nil
}
