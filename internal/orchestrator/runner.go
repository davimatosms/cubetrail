// Package orchestrator runs the agents: it turns user messages into agent answers.
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
)

// ErrThreadBusy means an agent is still working in the thread.
var ErrThreadBusy = fmt.Errorf("um agente ainda está trabalhando nesta conversa: %w", domain.ErrConflict)

// errStopped is the cause of a cancellation asked by the user or by the shutdown.
var errStopped = errors.New("interrompido")

// ModelResolver finds the model that answers for an agent.
type ModelResolver interface {
	Resolve(ctx context.Context, agent domain.Agent) (models.Selection, error)
}

// Runner runs at most one turn per thread. Different threads run at the same time.
type Runner struct {
	store      *memory.Store
	identities *memory.IdentityStore
	hub        *events.Hub
	models     ModelResolver
	logger     *slog.Logger

	mu     sync.Mutex
	active map[string]*activeTurn // By thread ID.
	closed bool
	turns  sync.WaitGroup
}

type activeTurn struct {
	cancel context.CancelCauseFunc
	done   chan struct{}
}

// NewRunner returns a runner ready to receive messages.
func NewRunner(store *memory.Store, identities *memory.IdentityStore, hub *events.Hub, models ModelResolver, logger *slog.Logger) *Runner {
	return &Runner{store: store, identities: identities, hub: hub, models: models, logger: logger, active: map[string]*activeTurn{}}
}

// Send saves the user's message and starts the turn that answers it. The answer arrives as events.
func (r *Runner) Send(ctx context.Context, threadID, text string) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return &domain.ValidationError{Field: "content", Message: "escreva uma mensagem"}
	}
	thread, err := r.store.Thread(ctx, threadID)
	if err != nil {
		return err
	}
	owner, err := r.store.Agent(ctx, thread.AgentID)
	if err != nil {
		return err
	}

	team, err := r.store.Agents(ctx)
	if err != nil {
		return err
	}

	// Reserving the thread first keeps the message out of a turn already in progress.
	turnCtx, finish, err := r.reserve(threadID)
	if err != nil {
		return err
	}
	message := domain.Message{ThreadID: threadID, Role: domain.RoleUser, Content: text, Status: domain.StatusComplete}
	if err := r.appendMessage(ctx, message); err != nil {
		finish()
		return err
	}
	go func() {
		defer finish()
		r.runTurn(turnCtx, thread, recipients(text, team, owner))
	}()
	return nil
}

// Stop interrupts the turn of a thread and waits for it to end. It does nothing when idle.
func (r *Runner) Stop(threadID string) {
	r.mu.Lock()
	turn := r.active[threadID]
	r.mu.Unlock()
	if turn != nil {
		turn.cancel(errStopped)
		<-turn.done
	}
}

// Close interrupts every turn, waits for them and refuses new ones.
func (r *Runner) Close() {
	r.mu.Lock()
	r.closed = true
	for _, turn := range r.active {
		turn.cancel(errStopped)
	}
	r.mu.Unlock()
	r.turns.Wait()
}

// reserve marks the thread as busy until finish is called.
func (r *Runner) reserve(threadID string) (ctx context.Context, finish func(), err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, nil, errStopped
	}
	if r.active[threadID] != nil {
		return nil, nil, ErrThreadBusy
	}
	// The turn outlives the request that started it, so it has its own context.
	ctx, cancel := context.WithCancelCause(context.Background())
	turn := &activeTurn{cancel: cancel, done: make(chan struct{})}
	r.active[threadID] = turn
	r.turns.Add(1)
	return ctx, func() {
		cancel(nil)
		r.mu.Lock()
		delete(r.active, threadID)
		r.mu.Unlock()
		close(turn.done)
		r.turns.Done()
	}, nil
}

// appendMessage completes, saves and announces a message.
func (r *Runner) appendMessage(ctx context.Context, message domain.Message) error {
	if message.ID == "" {
		message.ID = domain.NewID()
	}
	message.CreatedAt = time.Now().UTC()
	saved, err := r.store.AppendMessage(ctx, message)
	if err != nil {
		return err
	}
	r.hub.Publish(events.Event{Type: events.MessageCreated, ThreadID: saved.ThreadID, Payload: events.NewMessagePayload(saved)})
	return nil
}
