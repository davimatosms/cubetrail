package notify

import (
	"context"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
)

// shownFor publishes one of each event and returns what the user saw.
func shownFor(t *testing.T, preferences domain.NotificationSettings) []string {
	t.Helper()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if _, err := store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.Notifications = preferences
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	task := domain.ScheduledTask{ID: "tarefa", Title: "segredo", Prompt: "segredo", Cron: "0 9 * * *", Timezone: "UTC", Enabled: true}
	if err := task.Plan(time.Now()); err != nil {
		t.Fatal(err)
	}
	thread, _ := domain.NewThread("revisor", "segredo", time.Now())
	if err := store.CreateScheduledTask(t.Context(), task, thread); err != nil {
		t.Fatal(err)
	}

	texts := make(chan string, 20)
	hub := events.NewHub()
	notifier := Start(store, hub, func(_ context.Context, _, text string) error { texts <- text; return nil }, slog.New(slog.DiscardHandler))
	hub.Publish(events.Event{Type: events.MessageDelta, ThreadID: "1", Payload: events.MessageDeltaPayload{Chunk: "agent.error"}})
	hub.Publish(events.Event{Type: events.ApprovalRequired, ThreadID: "1", Payload: domain.Approval{AgentID: "coder", Title: "segredo", Details: []byte(`{"command":"segredo"}`)}})
	hub.Publish(events.Event{Type: events.AgentError, ThreadID: thread.ID, Payload: events.AgentErrorPayload{AgentID: "coder", Reason: "segredo"}})
	for _, status := range []domain.RunStatus{domain.RunRunning, domain.RunFailed, domain.RunInterrupted, domain.RunDone} {
		hub.Publish(events.Event{Type: events.ScheduleRun, ThreadID: thread.ID, Payload: events.ScheduleRunPayload{TaskID: task.ID, Status: status}})
	}
	hub.Close() // Ends the channel after the events already published.
	notifier.working.Wait()
	close(texts)
	var shown []string
	for text := range texts {
		shown = append(shown, text)
	}
	slices.Sort(shown)
	return shown
}

func TestOnlyChosenEventsNotifyWithoutContent(t *testing.T) {
	for _, test := range []struct {
		preferences domain.NotificationSettings
		want        []string
	}{
		{domain.NotificationSettings{}, nil},
		{domain.NotificationSettings{NeedsApproval: true}, []string{"Coder espera sua aprovação."}},
		{domain.NotificationSettings{Failure: true}, []string{"Coder não conseguiu terminar."}},
		{domain.NotificationSettings{ScheduleDone: true}, []string{"Revisor terminou uma tarefa agendada."}},
	} {
		shown := shownFor(t, test.preferences)
		if !slices.Equal(shown, test.want) || strings.Contains(strings.Join(shown, ""), "segredo") {
			t.Errorf("%+v: got %q, want %q", test.preferences, shown, test.want)
		}
	}
}
