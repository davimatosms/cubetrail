package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	maxTaskTitle      = 60
	maxTaskBackground = 4_000
)

// handoff is a task that an agent passes to a colleague.
type handoff struct {
	target domain.Agent
	task   string
}

// chain is everything that follows from one message of the user, in every conversation it reaches.
type chain struct {
	mu       sync.Mutex
	limits   *guard
	handoffs int
	replyTo  map[string]string // The conversation that waits for the result of another.
	returned map[string]bool   // Conversations that already handed the work back.
}

func newChain() *chain { return &chain{replyTo: map[string]string{}, returned: map[string]bool{}} }

// guard makes every conversation of the chain spend from the same budget.
func (c *chain) guard(tokenBudget int, continues bool) *guard {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.limits == nil {
		c.limits = newGuard(tokenBudget, continues)
	}
	return c.limits.fork()
}

func (c *chain) countHandoffs(added int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handoffs += added; c.handoffs > maxHandoffs {
		return errTooManyHandoffs
	}
	return nil
}

// connect records who waits for the result, and tells whether this hands the work back to
// the one who was waiting.
func (c *chain) connect(from, to string) (isReturn bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.replyTo[from] == to {
		c.returned[from] = true
		return true
	}
	c.replyTo[to] = from
	return false
}

// takeReturned tells, once, whether the conversation has already handed the work back.
func (c *chain) takeReturned(threadID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	returned := c.returned[threadID]
	delete(c.returned, threadID)
	return returned
}

// delegate runs the tasks in order, each in the conversation of the colleague, because one may
// need what the previous did. The conversation they came from must be idle already, because a
// colleague may hand the work back.
func (r *Runner) delegate(ctx context.Context, from domain.Thread, author domain.Agent, reply string, tasks []handoff, restricted turnLimits) error {
	for _, task := range tasks {
		if err := r.runTask(ctx, from, author, reply, task, restricted); err != nil {
			return err
		}
	}
	return nil
}

// runTask waits for the colleague and takes the result back.
func (r *Runner) runTask(ctx context.Context, from domain.Thread, author domain.Agent, reply string, task handoff, restricted turnLimits) error {
	started, err := r.startTask(ctx, from, author, reply, task, restricted)
	if errors.Is(err, ErrStopped) {
		return err // The program is closing.
	}
	if err != nil {
		return r.reportFailure(ctx, from, task.target, err)
	}
	failure := <-started.outcome
	if started.isReturn || restricted.chain.takeReturned(started.threadID) {
		return failure // The two conversations already have it.
	}
	if err := r.reportResult(ctx, from.ID, started, task.target, failure); err != nil {
		r.Logger.Error("failed to return the result of a task", "thread_id", from.ID, "error", err)
	}
	return failure
}

type startedTask struct {
	threadID string
	position int64 // Of the task in the conversation.
	isReturn bool
	outcome  <-chan error
}

func (r *Runner) startTask(ctx context.Context, from domain.Thread, author domain.Agent, reply string, task handoff, restricted turnLimits) (startedTask, error) {
	to, err := r.taskThread(ctx, from, author, reply, task)
	if err != nil {
		return startedTask{}, err
	}
	current, err := r.Store.Thread(ctx, from.ID)
	if err != nil {
		return startedTask{}, err
	}
	if current.PlanMode { // Passing the task on is not a way around the plan mode.
		if err := r.SetPlanMode(ctx, to.ID, true); err != nil {
			return startedTask{}, err
		}
	}
	err = r.appendMessage(ctx, domain.Message{
		ThreadID: from.ID, Role: domain.RoleEvent, AgentID: author.ID, Status: domain.StatusComplete,
		Content: fmt.Sprintf("%s handed a task to %s", author.Name, task.target.Name), LinkedThreadID: to.ID,
	})
	if err != nil {
		return startedTask{}, err
	}
	started := startedTask{threadID: to.ID, isReturn: restricted.chain.connect(from.ID, to.ID)}
	started.outcome, err = r.begin(ctx, to.ID, restricted, func() (domain.Message, error) {
		// It is the word of an agent, never a message of the user, who has not approved anything.
		message, err := r.Store.AppendMessage(ctx, domain.Message{
			ID: domain.NewID(), ThreadID: to.ID, Role: domain.RoleAgent, AgentID: author.ID, Content: task.task,
			Status: domain.StatusComplete, LinkedThreadID: from.ID, CreatedAt: time.Now().UTC(),
		})
		started.position = message.Position
		return message, err
	})
	return started, err
}

// taskThread continues the conversation that the two agents already have about this work, or
// starts one.
func (r *Runner) taskThread(ctx context.Context, from domain.Thread, author domain.Agent, reply string, task handoff) (domain.Thread, error) {
	known, err := r.Store.LinkedThread(ctx, from.ID, task.target.ID)
	if err == nil && !r.IsBusy(known.ID) {
		return known, nil
	}
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.Thread{}, err
	}
	request, err := r.lastUserRequest(ctx, from.ID)
	if err != nil {
		return domain.Thread{}, err
	}
	thread, err := domain.NewThread(task.target.ID, taskTitle(task.task), time.Now().UTC())
	if err != nil {
		return domain.Thread{}, err
	}
	thread.Summary = fmt.Sprintf("%s handed you a task from another conversation. The user asked there:\n%s\n\n%s answered:\n%s\n\nDo only your task. End with its result in a few sentences: it goes back to that conversation.",
		author.Name, tools.Truncate(request, maxTaskBackground), author.Name, tools.Truncate(reply, maxTaskBackground))
	return thread, r.Store.CreateThread(ctx, thread)
}

func taskTitle(task string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(task), "\n")
	title := []rune(line)
	return strings.TrimSpace(string(title[:min(len(title), maxTaskTitle)]))
}

// reportResult takes the last answer of the colleague to the conversation that asked for it.
func (r *Runner) reportResult(ctx context.Context, from string, task startedTask, colleague domain.Agent, failure error) error {
	notice := domain.Message{ThreadID: from, Role: domain.RoleEvent, AgentID: colleague.ID, Status: domain.StatusComplete, Content: colleague.Name + " finished the task", LinkedThreadID: task.threadID}
	if failure != nil {
		notice.Status, notice.Content = domain.StatusFailed, colleague.Name+" did not finish the task"
		return r.appendMessage(ctx, notice)
	}
	messages, err := r.Store.MessagesAfter(ctx, task.threadID, task.position)
	if err != nil {
		return err
	}
	if err := r.appendMessage(ctx, notice); err != nil {
		return err
	}
	for index := len(messages) - 1; index >= 0; index-- {
		if message := messages[index]; message.Role == domain.RoleAgent && message.AgentID == colleague.ID && message.Content != "" {
			return r.appendMessage(ctx, domain.Message{ThreadID: from, Role: domain.RoleAgent, AgentID: colleague.ID, Status: domain.StatusComplete, Content: message.Content})
		}
	}
	return nil
}

// firstThread follows a delegated task to the conversation where the work began. Agents with
// an isolated copy share the one of that conversation, so that each sees what the others did.
func (r *Runner) firstThread(ctx context.Context, thread domain.Thread) (domain.Thread, error) {
	seen := map[string]bool{}
	for !seen[thread.ID] {
		seen[thread.ID] = true
		origin, err := r.Store.TaskOrigin(ctx, thread.ID)
		if errors.Is(err, domain.ErrNotFound) {
			break
		}
		if err != nil {
			return domain.Thread{}, err
		}
		thread = origin
	}
	return thread, nil
}
