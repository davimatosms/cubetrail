// Package notify tells the user, outside of the interface, that something needs attention.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
)

const (
	title     = "CubeTrail"
	showLimit = 10 * time.Second
	// sameFailure joins the two events of a scheduled task that fails: the one of the agent
	// and the one of the task.
	sameFailure = 5 * time.Second
)

// Notifier follows the events and shows the ones the user chose. The text never has
// anything from the conversation, because it may appear on a locked screen.
type Notifier struct {
	store  *memory.Store
	show   func(ctx context.Context, title, text string) error
	logger *slog.Logger

	subscription *events.Subscription
	working      sync.WaitGroup
	failures     map[string]time.Time // Last failure shown, by thread. Used by one goroutine.
}

// Start begins to follow the events.
func Start(store *memory.Store, hub *events.Hub, show func(ctx context.Context, title, text string) error, logger *slog.Logger) *Notifier {
	notifier := &Notifier{store: store, show: show, logger: logger, subscription: hub.Subscribe(), failures: map[string]time.Time{}}
	notifier.working.Go(func() {
		for encoded := range notifier.subscription.Events {
			notifier.handle(encoded)
		}
	})
	return notifier
}

// Close waits for the notifications being shown.
func (n *Notifier) Close() {
	n.subscription.Cancel()
	n.working.Wait()
}

// event has the fields that matter here, from any payload.
type event struct {
	Type     events.Type `json:"type"`
	ThreadID string      `json:"thread_id"`
	Payload  struct {
		AgentID string           `json:"agent_id"`
		TaskID  string           `json:"task_id"`
		Status  domain.RunStatus `json:"status"`
	} `json:"payload"`
}

func (n *Notifier) handle(encoded []byte) {
	// Most events are pieces of text, so decoding all of them would be a waste.
	if !bytes.Contains(encoded, []byte(events.ApprovalRequired)) && !bytes.Contains(encoded, []byte(events.AgentError)) && !bytes.Contains(encoded, []byte(events.ScheduleRun)) {
		return
	}
	var happened event
	if json.Unmarshal(encoded, &happened) != nil {
		return // A payload with other types, which is not one of ours.
	}
	ctx, cancel := context.WithTimeout(context.Background(), showLimit)
	defer cancel()
	text, err := n.describe(ctx, happened)
	if err != nil {
		n.logger.Warn("notificação não foi preparada", "type", happened.Type, "error", err)
		return
	}
	if text == "" {
		return
	}
	// In the background, so that a slow system does not make the hub drop this subscriber.
	n.working.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), showLimit)
		defer cancel()
		if err := n.show(ctx, title, text); err != nil {
			n.logger.Warn("notificação não foi mostrada", "error", err)
		}
	})
}

// describe returns "" when there is nothing to show.
func (n *Notifier) describe(ctx context.Context, happened event) (string, error) {
	failed := happened.Type == events.AgentError || happened.Type == events.ScheduleRun && happened.Payload.Status == domain.RunFailed
	done := happened.Type == events.ScheduleRun && happened.Payload.Status == domain.RunDone
	waiting := happened.Type == events.ApprovalRequired
	if !failed && !done && !waiting {
		return "", nil
	}
	settings, err := n.store.Settings(ctx)
	if err != nil {
		return "", err
	}
	chosen := settings.Notifications
	if waiting && !chosen.NeedsApproval || failed && !chosen.Failure || done && !chosen.ScheduleDone {
		return "", nil
	}
	if failed {
		if time.Since(n.failures[happened.ThreadID]) < sameFailure {
			return "", nil
		}
		n.failures[happened.ThreadID] = time.Now()
	}
	agentID := happened.Payload.AgentID
	if agentID == "" {
		task, err := n.store.ScheduledTask(ctx, happened.Payload.TaskID)
		if err != nil {
			return "", err
		}
		agentID = task.AgentID
	}
	agent, err := n.store.Agent(ctx, agentID)
	if err != nil {
		return "", err
	}
	switch {
	case waiting:
		return fmt.Sprintf("%s espera sua aprovação.", agent.Name), nil
	case failed:
		return fmt.Sprintf("%s não conseguiu terminar.", agent.Name), nil
	default:
		return fmt.Sprintf("%s terminou uma tarefa agendada.", agent.Name), nil
	}
}
