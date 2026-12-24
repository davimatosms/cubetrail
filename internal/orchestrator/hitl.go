package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// ApprovalTimeout is how long an agent waits for the user.
const ApprovalTimeout = 24 * time.Hour

var (
	errRejected        = errors.New("the user rejected this action. Do not try again unless they ask for it")
	errApprovalExpired = errors.New("the approval request expired without an answer")
)

// approvalGate pauses agents until the user decides. The database is the source of truth,
// and the channels only wake up who is waiting.
type approvalGate struct {
	store   *memory.Store
	hub     *events.Hub
	timeout time.Duration

	mu      sync.Mutex
	waiting map[string]chan domain.ApprovalStatus // By approval ID.
}

func newApprovalGate(store *memory.Store, hub *events.Hub) *approvalGate {
	return &approvalGate{store: store, hub: hub, timeout: ApprovalTimeout, waiting: map[string]chan domain.ApprovalStatus{}}
}

// ask returns nil only when the user approved.
func (g *approvalGate) ask(ctx context.Context, scope tools.Scope, request domain.ToolCall, call tools.Call) error {
	details, err := json.Marshal(call.Details)
	if err != nil {
		return fmt.Errorf("build approval request: %w", err)
	}
	approval := domain.Approval{
		ID: domain.NewID(), ThreadID: scope.ThreadID, AgentID: scope.Agent.ID, ToolCallID: request.ID, ToolName: request.Name,
		Title: call.Title, Details: details, Status: domain.ApprovalPending, CreatedAt: time.Now().UTC(),
	}
	if call.CanAlwaysAllow() {
		approval.CanAlwaysAllow, approval.Rule = true, call.Subject
	}
	// Registered before the user can see the request, so that no answer is lost.
	decided := make(chan domain.ApprovalStatus, 1)
	g.mu.Lock()
	g.waiting[approval.ID] = decided
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		delete(g.waiting, approval.ID)
		g.mu.Unlock()
	}()
	if err := g.store.CreateApproval(ctx, approval); err != nil {
		return err
	}
	g.hub.Publish(events.Event{Type: events.ApprovalRequired, ThreadID: approval.ThreadID, Payload: approval})

	timeout := time.NewTimer(g.timeout)
	defer timeout.Stop()
	select {
	case status := <-decided:
		return decisionError(status)
	case <-ctx.Done():
	case <-timeout.C:
	}
	// Whoever reaches the database first wins, the user or the expiration.
	_, err = g.resolve(context.WithoutCancel(ctx), approval.ID, domain.ApprovalExpired, false)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if errors.Is(err, domain.ErrConflict) {
		return decisionError(<-decided)
	}
	return errors.Join(errApprovalExpired, err)
}

func decisionError(status domain.ApprovalStatus) error {
	switch status {
	case domain.ApprovalApproved:
		return nil
	case domain.ApprovalRejected:
		return errRejected
	default:
		return errApprovalExpired
	}
}

// resolve records a decision and wakes up the agent.
func (g *approvalGate) resolve(ctx context.Context, id string, status domain.ApprovalStatus, always bool) (domain.Approval, error) {
	approval, err := g.store.ResolveApproval(ctx, id, status, always)
	if err != nil {
		return domain.Approval{}, err
	}
	g.mu.Lock()
	decided := g.waiting[id]
	g.mu.Unlock()
	if decided != nil {
		decided <- status // Never blocks: only one decision is accepted per request.
	}
	g.hub.Publish(events.Event{Type: events.ApprovalResolved, ThreadID: approval.ThreadID, Payload: approval})
	return approval, nil
}

// Decide applies the user's answer to a pending request. With always, the approval also
// becomes a rule for the next equal requests of the same agent.
func (r *Runner) Decide(ctx context.Context, approvalID string, decision domain.ApprovalStatus, always bool) (domain.Approval, error) {
	if decision != domain.ApprovalApproved && decision != domain.ApprovalRejected {
		return domain.Approval{}, &domain.ValidationError{Field: "decision", Message: "the decision must be approved or rejected"}
	}
	if always && decision != domain.ApprovalApproved {
		return domain.Approval{}, &domain.ValidationError{Field: "always", Message: "only an approval can be repeated"}
	}
	return r.approvals.resolve(ctx, approvalID, decision, always)
}
