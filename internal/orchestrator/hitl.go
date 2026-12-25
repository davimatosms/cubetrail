package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	waiting map[string]waitingCall // By approval ID.
}

type waitingCall struct {
	call    tools.Call
	decided chan domain.ApprovalAnswer
}

func newApprovalGate(store *memory.Store, hub *events.Hub) *approvalGate {
	return &approvalGate{store: store, hub: hub, timeout: ApprovalTimeout, waiting: map[string]waitingCall{}}
}

// ask returns the answer of the user, and no error only when they approved.
func (g *approvalGate) ask(ctx context.Context, scope tools.Scope, request domain.ToolCall, call tools.Call, concern string) (domain.ApprovalAnswer, error) {
	details, err := json.Marshal(call.Details)
	if err != nil {
		return domain.ApprovalAnswer{}, fmt.Errorf("build approval request: %w", err)
	}
	approval := domain.Approval{
		ID: domain.NewID(), ThreadID: scope.Conversation(), AgentID: scope.Agent.ID, ToolCallID: request.ID, ToolName: request.Name,
		Title: call.Title, Details: details, Status: domain.ApprovalPending, CreatedAt: time.Now().UTC(), Concern: concern,
	}
	if call.CanAlwaysAllow() {
		approval.CanAlwaysAllow, approval.Rule = true, call.Subject
	}
	// Registered before the user can see the request, so that no answer is lost.
	decided := make(chan domain.ApprovalAnswer, 1)
	g.mu.Lock()
	g.waiting[approval.ID] = waitingCall{call, decided}
	g.mu.Unlock()
	defer func() {
		g.mu.Lock()
		delete(g.waiting, approval.ID)
		g.mu.Unlock()
	}()
	if err := g.store.CreateApproval(ctx, approval); err != nil {
		return domain.ApprovalAnswer{}, err
	}
	g.hub.Publish(events.Event{Type: events.ApprovalRequired, ThreadID: approval.ThreadID, Payload: approval})

	timeout := time.NewTimer(g.timeout)
	defer timeout.Stop()
	select {
	case answer := <-decided:
		return answer, decisionError(answer)
	case <-ctx.Done():
	case <-timeout.C:
	}
	// Whoever reaches the database first wins, the user or the expiration.
	_, err = g.resolve(context.WithoutCancel(ctx), approval.ID, domain.ApprovalAnswer{Decision: domain.ApprovalExpired})
	if ctx.Err() != nil {
		return domain.ApprovalAnswer{}, ctx.Err()
	}
	if errors.Is(err, domain.ErrConflict) {
		answer := <-decided
		return answer, decisionError(answer)
	}
	return domain.ApprovalAnswer{}, errors.Join(errApprovalExpired, err)
}

func decisionError(answer domain.ApprovalAnswer) error {
	switch answer.Decision {
	case domain.ApprovalApproved:
		return nil
	case domain.ApprovalRejected:
		if answer.Comment != "" {
			return fmt.Errorf("the user did not approve and answered: %s", answer.Comment)
		}
		return errRejected
	default:
		return errApprovalExpired
	}
}

// resolve records a decision and wakes up the agent.
func (g *approvalGate) resolve(ctx context.Context, id string, answer domain.ApprovalAnswer) (domain.Approval, error) {
	g.mu.Lock()
	waiting := g.waiting[id]
	g.mu.Unlock()
	if len(answer.Edits) > 0 && waiting.decided != nil {
		// Checked before the decision, so the user can correct a refused edit.
		edited, err := editCall(waiting.call, answer.Edits)
		if err != nil {
			return domain.Approval{}, err
		}
		if answer.Details, err = json.Marshal(edited.Details); err != nil {
			return domain.Approval{}, fmt.Errorf("save the edited request: %w", err)
		}
	}
	approval, err := g.store.ResolveApproval(ctx, id, answer)
	if err != nil {
		return domain.Approval{}, err
	}
	if waiting.decided != nil {
		waiting.decided <- answer // Never blocks: only one decision is accepted per request.
	}
	g.hub.Publish(events.Event{Type: events.ApprovalResolved, ThreadID: approval.ThreadID, Payload: approval})
	return approval, nil
}

func editCall(call tools.Call, edits map[string]string) (tools.Call, error) {
	if call.Edit == nil {
		return tools.Call{}, &domain.ValidationError{Field: "edits", Message: "this request cannot be edited"}
	}
	return call.Edit(edits)
}

// Decide applies the user's answer to a pending request. With Always, the approval also
// becomes a rule for the next equal requests of the same agent.
func (r *Runner) Decide(ctx context.Context, approvalID string, answer domain.ApprovalAnswer) (domain.Approval, error) {
	answer.Comment = strings.TrimSpace(answer.Comment)
	if err := answer.Validate(); err != nil {
		return domain.Approval{}, err
	}
	return r.approvals.resolve(ctx, approvalID, answer)
}
