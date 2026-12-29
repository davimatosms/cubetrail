// Package orchestrator runs the agents: it turns user messages into agent answers.
package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// ErrThreadBusy means an agent is still working in the thread.
var ErrThreadBusy = fmt.Errorf("an agent is still working in this conversation: %w", domain.ErrConflict)

// ErrStopped means that the user or the shutdown interrupted the turn.
var ErrStopped = errors.New("interrupted")

// ModelResolver finds the model that answers for an agent.
type ModelResolver interface {
	Resolve(ctx context.Context, agent domain.Agent, complexity models.Complexity) (models.Selection, error)
}

// WorktreeProvider keeps the isolated copies of the project that belong to the threads.
type WorktreeProvider interface {
	Dir(ctx context.Context, thread domain.Thread, projectDir string) (string, error)
	DirFrom(ctx context.Context, thread domain.Thread, projectDir, start string) (string, error)
	Remove(ctx context.Context, threadID string, discard bool) error
}

// AppProvider finds the tools of the connected apps that an agent may use.
type AppProvider interface {
	ToolsFor(ctx context.Context, agentID string) ([]tools.Tool, error)
}

// Runner runs at most one turn per thread. Different threads run at the same time.
type Runner struct {
	Options
	approvals *approvalGate

	mu       sync.Mutex
	active   map[string]*activeTurn             // By thread ID.
	subtasks map[string][]events.SubtaskPayload // In progress, by thread ID.
	halted   map[string]bool                    // The last turn of the thread was stopped or failed.
	closed   bool
	turns    sync.WaitGroup
}

// Options are the parts the runner depends on.
type Options struct {
	Store      *memory.Store
	Identities *memory.IdentityStore
	Hub        *events.Hub
	Models     ModelResolver
	Tools      []tools.Tool
	Worktrees  WorktreeProvider
	Apps       AppProvider
	Skills     *skills.Library
	Hooks      *hooks.Runner
	Logger     *slog.Logger
}

type activeTurn struct {
	cancel context.CancelCauseFunc
	done   chan struct{}
}

// NewRunner returns a runner ready to receive messages.
func NewRunner(options Options) *Runner {
	return &Runner{Options: options, approvals: newApprovalGate(options.Store, options.Hub), active: map[string]*activeTurn{}, halted: map[string]bool{}, subtasks: map[string][]events.SubtaskPayload{}}
}

// Send delivers the user's message. When an agent is working, the message waits in the queue.
// The answer arrives as events.
func (r *Runner) Send(ctx context.Context, threadID, text string, attachmentIDs ...string) error {
	_, err := r.start(ctx, threadID, text, attachmentIDs, turnLimits{})
	if errors.Is(err, ErrThreadBusy) {
		return r.enqueue(ctx, threadID, text, attachmentIDs)
	}
	return err
}

// Start is Send for who needs to know how the turn ended, and never queues. The channel gives
// nil, ErrStopped or the failure, once.
func (r *Runner) Start(ctx context.Context, threadID, text string) (<-chan error, error) {
	return r.start(ctx, threadID, text, nil, turnLimits{isAwaited: true})
}

// Suggest is Start for work that nobody asked for now: the agents can only read, and spend up
// to the smaller of this budget and the one in the settings.
func (r *Runner) Suggest(ctx context.Context, threadID, text string, tokenBudget int) (<-chan error, error) {
	return r.start(ctx, threadID, text, nil, turnLimits{readOnly: true, tokenBudget: tokenBudget, isAwaited: true})
}

// turnLimits restrict one turn. The zero value adds nothing to the settings.
type turnLimits struct {
	readOnly    bool
	tokenBudget int
	isAwaited   bool          // Someone takes the end of the turn as the end of the work, as in a task or a schedule.
	chain       *chain        // Empty when the turn answers the user.
	resumes     *domain.Agent // Goes on with its work, now that it has the result of a colleague.
}

func (r *Runner) start(ctx context.Context, threadID, text string, attachmentIDs []string, restricted turnLimits) (<-chan error, error) {
	text, err := domain.ValidateMessageText(text, len(attachmentIDs))
	if err != nil {
		return nil, err
	}
	return r.begin(ctx, threadID, restricted, func() (domain.Message, error) {
		return r.Store.AppendMessage(ctx, domain.Message{
			ID: domain.NewID(), ThreadID: threadID, Role: domain.RoleUser, Content: text, Status: domain.StatusComplete, CreatedAt: time.Now().UTC(),
		}, attachmentIDs...)
	})
}

// begin runs the turn that answers the message given by save.
func (r *Runner) begin(ctx context.Context, threadID string, restricted turnLimits, save func() (domain.Message, error)) (<-chan error, error) {
	thread, err := r.Store.Thread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	owner, err := r.Store.Agent(ctx, thread.AgentID)
	if err != nil {
		return nil, err
	}
	team, err := r.Store.Agents(ctx)
	if err != nil {
		return nil, err
	}

	if thread.ParentID != "" {
		return nil, fmt.Errorf("a subtask only receives messages from the agent that created it: %w", domain.ErrConflict)
	}

	// Reserving the thread first keeps the message out of a turn already in progress.
	turnCtx, finish, err := r.reserve(threadID)
	if err != nil {
		return nil, err
	}
	r.publish(events.ThreadStatus, threadID, events.ThreadStatusPayload{Busy: true})
	finish = r.announceEnd(threadID, finish)
	message, err := save()
	if err != nil {
		finish()
		return nil, err
	}
	r.publish(events.MessageCreated, threadID, events.NewMessagePayload(message))
	queue, complexity := recipients(message.Content, team, owner), models.ClassifyRequest(message.Content)
	answersUser := restricted.chain == nil
	if answersUser {
		restricted.chain = &chain{}
	} else {
		queue, complexity = []domain.Agent{owner}, models.Complex // The names in a task are not for whom it is.
	}
	if restricted.resumes != nil {
		queue = []domain.Agent{*restricted.resumes}
		restricted.resumes = nil
	}
	outcome := make(chan error, 1)
	r.turns.Add(1) // Close also waits for the check of the queue. The reservation keeps the count above zero.
	go func() {
		defer r.turns.Done()
		tasks, err := r.runTurn(turnCtx, thread, queue, complexity, restricted)
		r.mu.Lock()
		r.halted[threadID] = err != nil
		r.mu.Unlock()
		finish()
		if err == nil { // After a stop or a failure, the user decides what to do with the queue.
			r.startNextQueued(threadID)
		}
		for _, runTasks := range tasks { // The result of the turn includes the ones it passed on.
			err = errors.Join(err, runTasks(context.WithoutCancel(turnCtx)))
		}
		if err == nil && answersUser {
			err = r.returnPending(context.WithoutCancel(turnCtx), thread, owner, message.Position, restricted)
		}
		outcome <- err
	}()
	return outcome, nil
}

// announceEnd makes finish also tell the interface, once the thread can receive messages again.
func (r *Runner) announceEnd(threadID string, finish func()) func() {
	return func() {
		finish()
		r.publish(events.ThreadStatus, threadID, events.ThreadStatusPayload{Busy: false})
	}
}

// IsBusy tells whether agents are working on the thread.
func (r *Runner) IsBusy(threadID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active[threadID] != nil
}

// IsAnyBusy tells whether agents are working on any thread.
func (r *Runner) IsAnyBusy() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.active) > 0
}

// Stop interrupts the turn of a thread and waits for it to end. It does nothing when idle.
func (r *Runner) Stop(threadID string) {
	r.mu.Lock()
	turn := r.active[threadID]
	r.mu.Unlock()
	if turn != nil {
		turn.cancel(ErrStopped)
		<-turn.done
	}
}

// WhileIdle runs work with the guarantee that no agent is using the thread.
func (r *Runner) WhileIdle(threadID string, work func() error) error {
	_, finish, err := r.reserve(threadID)
	if err != nil {
		return err
	}
	defer finish()
	return work()
}

// Close interrupts every turn, waits for them and refuses new ones.
func (r *Runner) Close() {
	r.mu.Lock()
	r.closed = true
	for _, turn := range r.active {
		turn.cancel(ErrStopped)
	}
	r.mu.Unlock()
	r.turns.Wait()
}

// reserve marks the thread as busy until finish is called.
func (r *Runner) reserve(threadID string) (ctx context.Context, finish func(), err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil, nil, ErrStopped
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
func (r *Runner) appendMessage(ctx context.Context, message domain.Message, attachmentIDs ...string) error {
	if message.ID == "" {
		message.ID = domain.NewID()
	}
	message.CreatedAt = time.Now().UTC()
	saved, err := r.Store.AppendMessage(ctx, message, attachmentIDs...)
	if err != nil {
		return err
	}
	r.Hub.Publish(events.Event{Type: events.MessageCreated, ThreadID: saved.ThreadID, Payload: events.NewMessagePayload(saved)})
	return nil
}
