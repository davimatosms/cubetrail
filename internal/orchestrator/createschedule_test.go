package orchestrator

import (
	"context"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestScheduleIsCreatedOnlyAfterTheUserConfirms(t *testing.T) {
	t.Setenv("TZ", "America/Sao_Paulo")
	step := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return askTool("c1", "schedule_create", `{"title":"Review","prompt":"Review it","cron":"every morning"}`), nil
		case 2, 3:
			return askTool("c", "schedule_create", `{"title":"Review","prompt":"Review it","cron":"0 9 * * *","timezone":"America/New_York"}`), nil
		}
		return llm.Response{Text: "ok"}, nil
	}))
	f.send(t, "do this every morning")

	var details map[string]any
	for _, decision := range []domain.ApprovalStatus{domain.ApprovalRejected, domain.ApprovalApproved} {
		request := f.waitFor(t, events.ApprovalRequired)
		if tasks, err := f.store.ScheduledTasks(t.Context()); err != nil || len(tasks) != 0 {
			t.Fatalf("scheduled before the answer: %+v, %v", tasks, err)
		}
		details = request["details"].(map[string]any)["schedule"].(map[string]any)
		if _, err := f.runner.Decide(t.Context(), request["id"].(string), domain.ApprovalAnswer{Decision: decision}); err != nil {
			t.Fatal(err)
		}
	}
	f.waitUntilIdle(t)
	tasks, err := f.store.ScheduledTasks(t.Context())
	if err != nil || len(tasks) != 1 {
		t.Fatalf("got %+v, %v", tasks, err)
	}
	if task := tasks[0]; task.ID != details["id"] || task.AgentID != "coder" || task.ThreadID == f.thread.ID || task.NextRunAt.IsZero() || task.Timezone != "America/Sao_Paulo" {
		t.Fatalf("got %+v", task)
	}
}
