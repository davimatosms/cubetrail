package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/desktop"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// scheduleDraft is what the user reviews. The ID lets the interface test the task later.
type scheduleDraft struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Prompt   string `json:"prompt"`
	Cron     string `json:"cron"`
	Timezone string `json:"timezone"`
}

// createSchedule turns a request such as "do this every morning" into a scheduled task.
type createSchedule struct{ runner *Runner }

// Spec implements tools.Tool.
func (createSchedule) Spec() tools.Spec {
	return tools.Spec{
		Name:    "schedule_create",
		Summary: "Schedules a request that you do again at certain times, when the user asks for something every day or week. The user reviews it first. Each run sees nothing of this conversation",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"title":{"type":"string","description":"A few words, in the user's language"},
			"prompt":{"type":"string","description":"The request in plain words, not a command, with everything needed to do it"},
			"cron":{"type":"string","description":"minute hour day month weekday, such as 0 9 * * 1-5"}},"required":["title","prompt","cron"]}`),
		// Small models know what to do but never load it from the list.
		Core: true,
	}
}

// Prepare implements tools.Tool.
func (t createSchedule) Prepare(_ context.Context, scope tools.Scope, raw json.RawMessage) (tools.Call, error) {
	var draft scheduleDraft
	if err := json.Unmarshal(raw, &draft); err != nil {
		return tools.Call{}, fmt.Errorf("invalid arguments: %w", err)
	}
	// Never from the model, which invents one.
	timezone, err := desktop.TimeZone()
	if err != nil {
		return tools.Call{}, fmt.Errorf("%w, so ask the user to create the task in Scheduled", err)
	}
	task := domain.ScheduledTask{ID: domain.NewID(), Title: draft.Title, Prompt: draft.Prompt, Cron: draft.Cron, Timezone: timezone, Enabled: true}
	if err := task.Plan(time.Now()); err != nil {
		return tools.Call{}, err
	}
	draft = scheduleDraft{ID: task.ID, Title: task.Title, Prompt: task.Prompt, Cron: task.Cron, Timezone: task.Timezone}
	return tools.Call{Title: "Schedule this task", Risk: tools.RiskAlwaysAsk, Details: map[string]scheduleDraft{"schedule": draft}, Run: func(ctx context.Context) (string, error) {
		now := time.Now().UTC()
		task.CreatedAt = now
		if err := task.Plan(now); err != nil { // The answer may have taken hours.
			return "", err
		}
		thread, err := domain.NewThread(scope.Agent.ID, task.Title, now)
		if err != nil {
			return "", err
		}
		thread.ProjectID = scope.Project.ID
		if err := t.runner.Store.CreateScheduledTask(ctx, task, thread); err != nil {
			return "", err
		}
		t.runner.publish(events.ScheduleCreated, thread.ID, struct{}{})
		return "Scheduled. The user can test it now with the button above, or change it in Scheduled.", nil
	}}, nil
}
