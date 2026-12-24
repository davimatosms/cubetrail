package orchestrator

import (
	"context"
	"errors"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
)

func (r *Runner) enqueue(ctx context.Context, threadID, text string, attachmentIDs []string) error {
	text, err := domain.ValidateMessageText(text, len(attachmentIDs))
	if err != nil {
		return err
	}
	message := domain.QueuedMessage{ID: domain.NewID(), ThreadID: threadID, Content: text, CreatedAt: time.Now().UTC()}
	if err := r.Store.QueueMessage(ctx, message, attachmentIDs); err != nil {
		return err
	}
	r.announceQueue(ctx, threadID)
	r.startNextQueued(threadID) // The turn may have ended just before the message was saved.
	return nil
}

// EditQueued changes the text of a message that no agent read yet.
func (r *Runner) EditQueued(ctx context.Context, threadID, id, text string) error {
	text, err := domain.ValidateMessageText(text, 0)
	if err != nil {
		return err
	}
	if err := r.Store.EditQueuedMessage(ctx, threadID, id, text); err != nil {
		return err
	}
	r.announceQueue(ctx, threadID)
	return nil
}

// DropQueued removes a message that no agent read yet.
func (r *Runner) DropQueued(ctx context.Context, threadID, id string) error {
	if err := r.Store.DeleteQueuedMessage(ctx, threadID, id); err != nil {
		return err
	}
	r.announceQueue(ctx, threadID)
	return nil
}

// SendQueuedNow starts a turn with the message or, when an agent is working, makes it read the
// message after the current step.
func (r *Runner) SendQueuedNow(ctx context.Context, threadID, id string) error {
	err := r.startQueued(ctx, threadID, id)
	if !errors.Is(err, ErrThreadBusy) {
		return err
	}
	if err := r.Store.SteerQueuedMessage(ctx, threadID, id); err != nil {
		return err
	}
	r.announceQueue(ctx, threadID)
	r.startNextQueued(threadID) // The turn may have ended just before the message was marked.
	return nil
}

func (r *Runner) startQueued(ctx context.Context, threadID, id string) error {
	_, err := r.begin(ctx, threadID, turnLimits{}, func() (domain.Message, error) {
		return r.Store.DeliverQueuedMessage(ctx, threadID, id, time.Now().UTC())
	})
	if err == nil {
		r.announceQueue(ctx, threadID)
	}
	return err
}

// startNextQueued answers the first message of the queue, unless an agent is working.
func (r *Runner) startNextQueued(threadID string) {
	ctx := context.Background() // The message outlives the request that queued it.
	queued, err := r.Store.QueuedMessages(ctx, threadID)
	if err == nil && len(queued) > 0 {
		err = r.startQueued(ctx, threadID, queued[0].ID)
	}
	// Someone else may have started, dropped or delivered it first, and then there is nothing to do.
	if err != nil && !errors.Is(err, ErrThreadBusy) && !errors.Is(err, ErrStopped) && !errors.Is(err, domain.ErrNotFound) {
		r.Logger.Error("failed to start the next queued message", "thread_id", threadID, "error", err)
	}
}

// deliverSteered moves to the conversation the messages that must join the work in progress.
func (r *Runner) deliverSteered(ctx context.Context, threadID string) (bool, error) {
	queued, err := r.Store.QueuedMessages(ctx, threadID)
	if err != nil {
		return false, err
	}
	delivered := false
	for _, waiting := range queued {
		if !waiting.Steer {
			break // The ones to deliver come first.
		}
		message, err := r.Store.DeliverQueuedMessage(ctx, threadID, waiting.ID, time.Now().UTC())
		if errors.Is(err, domain.ErrNotFound) {
			continue // Dropped meanwhile.
		}
		if err != nil {
			return delivered, err
		}
		delivered = true
		r.publish(events.MessageCreated, threadID, events.NewMessagePayload(message))
	}
	if delivered {
		r.announceQueue(ctx, threadID)
	}
	return delivered, nil
}

func (r *Runner) announceQueue(ctx context.Context, threadID string) {
	queued, err := r.Store.QueuedMessages(ctx, threadID)
	if err != nil {
		r.Logger.Error("failed to read the queue", "thread_id", threadID, "error", err)
		return
	}
	r.publish(events.QueueUpdated, threadID, events.NewQueueUpdatedPayload(queued))
}
