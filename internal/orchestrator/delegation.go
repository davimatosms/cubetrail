package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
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
	returns  map[string]int // How many times the end of each background command made an agent go on.
}

// guard makes every conversation of the chain spend from the same budget.
func (c *chain) guard(tokenBudget int, continues bool) *guard {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.limits == nil {
		c.limits = newGuard(tokenBudget, continues)
	}
	return c.limits.fork()
}

// isExhausted tells whether the next answer would only repeat that the token limit was reached.
func (c *chain) isExhausted(next domain.Agent) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.limits == nil {
		return false
	}
	_, err := c.limits.budgetReached(next)
	return err != nil
}

// canReturn tells whether the end of this command may make an agent go on once more.
func (c *chain) canReturn(command string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.returns[command] < maxCommandReturns
}

func (c *chain) countReturn(command string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.returns == nil {
		c.returns = map[string]int{}
	}
	c.returns[command]++
}

func (c *chain) countHandoffs(added int) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.handoffs += added; c.handoffs > maxHandoffs {
		return errTooManyHandoffs
	}
	return nil
}

// delegate runs the tasks in order, each in the conversation of the colleague, because one may
// need what the previous did. The conversation they came from must be idle already, because a
// colleague may hand the work back. The last result makes who asked go on with the work.
func (r *Runner) delegate(ctx context.Context, from domain.Thread, author domain.Agent, reply string, tasks []handoff, restricted turnLimits) error {
	for index, task := range tasks {
		if err := r.runTask(ctx, from, author, reply, task, index == len(tasks)-1, restricted); err != nil {
			return err
		}
	}
	return nil
}

// runTask waits for the colleague and takes the result back.
func (r *Runner) runTask(ctx context.Context, from domain.Thread, author domain.Agent, reply string, task handoff, isLast bool, restricted turnLimits) error {
	started, err := r.startTask(ctx, from, author, reply, task, restricted)
	if errors.Is(err, ErrStopped) {
		return err // The program is closing.
	}
	if err != nil {
		return r.reportFailure(ctx, from, task.target, err)
	}
	failure := <-started.outcome
	if started.isReturn {
		return failure // The two conversations already have it.
	}
	// A task that failed stays pending, because the user may continue it there.
	take := r.Store.TakePendingTask
	if failure != nil {
		take = r.Store.PendingTask
	}
	pending, err := take(ctx, started.threadID)
	if errors.Is(err, domain.ErrNotFound) {
		return failure // The colleague handed the work back.
	}
	if err != nil {
		return errors.Join(failure, err)
	}
	result, err := r.taskResult(ctx, pending, started.position, task.target, failure)
	if err != nil {
		return errors.Join(failure, err)
	}
	if errors.Is(failure, ErrStopped) || (failure == nil && !isLast) || restricted.chain.isExhausted(author) {
		return errors.Join(failure, r.deliverResult(ctx, from.ID, result))
	}
	return errors.Join(failure, r.resume(ctx, from.ID, author, result, restricted))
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
	started := startedTask{threadID: to.ID}
	if started.isReturn, err = r.linkTask(ctx, from.ID, to.ID, author.ID); err != nil {
		return startedTask{}, err
	}
	restricted.isAwaited = true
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

// linkTask records who waits for the result, and tells whether this hands the work back to the
// one who was waiting.
func (r *Runner) linkTask(ctx context.Context, from, to, authorID string) (isReturn bool, err error) {
	owed, err := r.Store.PendingTask(ctx, from)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return false, err
	}
	if err == nil && owed.FromThreadID == to {
		_, err := r.Store.TakePendingTask(ctx, from)
		return true, err
	}
	return false, r.Store.SavePendingTask(ctx, memory.PendingTask{ThreadID: to, FromThreadID: from, AuthorID: authorID})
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
	thread.ProjectID = from.ProjectID
	return thread, r.Store.CreateThread(ctx, thread)
}

func taskTitle(task string) string {
	line, _, _ := strings.Cut(strings.TrimSpace(task), "\n")
	title := []rune(line)
	return strings.TrimSpace(string(title[:min(len(title), maxTaskTitle)]))
}

// taskResult returns the messages that tell who asked how the task ended: a notice and, when it
// went well, the last answer of the colleague after the position.
func (r *Runner) taskResult(ctx context.Context, task memory.PendingTask, position int64, colleague domain.Agent, failure error) ([]domain.Message, error) {
	notice := domain.Message{ThreadID: task.FromThreadID, Role: domain.RoleEvent, AgentID: colleague.ID, Status: domain.StatusComplete, Content: colleague.Name + " finished the task", LinkedThreadID: task.ThreadID}
	if failure != nil {
		notice.Status, notice.Content = domain.StatusFailed, colleague.Name+" did not finish the task"
		return []domain.Message{notice}, nil
	}
	messages, err := r.Store.MessagesAfter(ctx, task.ThreadID, position)
	if err != nil {
		return nil, err
	}
	for index := len(messages) - 1; index >= 0; index-- {
		if message := messages[index]; message.Role == domain.RoleAgent && message.AgentID == colleague.ID && message.Content != "" {
			return []domain.Message{notice, {ThreadID: task.FromThreadID, Role: domain.RoleAgent, AgentID: colleague.ID, Status: domain.StatusComplete, Content: message.Content}}, nil
		}
	}
	return []domain.Message{notice}, nil
}

// deliverResult only leaves the result in the conversation.
func (r *Runner) deliverResult(ctx context.Context, threadID string, result []domain.Message) error {
	return r.whenIdle(threadID, func() error {
		return r.WhileIdle(threadID, func() error { return r.appendAll(ctx, result) })
	})
}

// resume leaves the result in the conversation and makes who asked for it go on with the work.
func (r *Runner) resume(ctx context.Context, threadID string, author domain.Agent, result []domain.Message, restricted turnLimits) error {
	restricted.resumes = &author
	var outcome <-chan error
	err := r.whenIdle(threadID, func() (err error) {
		outcome, err = r.begin(ctx, threadID, restricted, func() (domain.Message, error) {
			last := len(result) - 1
			if err := r.appendAll(ctx, result[:last]); err != nil {
				return domain.Message{}, err
			}
			message := result[last]
			message.ID, message.CreatedAt = domain.NewID(), time.Now().UTC()
			return r.Store.AppendMessage(ctx, message)
		})
		return err
	})
	if err != nil {
		return err
	}
	return <-outcome
}

func (r *Runner) appendAll(ctx context.Context, messages []domain.Message) error {
	for _, message := range messages {
		if err := r.appendMessage(ctx, message); err != nil {
			return err
		}
	}
	return nil
}

// whenIdle repeats work, which reserves the thread, until no other turn is in the way.
func (r *Runner) whenIdle(threadID string, work func() error) error {
	for {
		err := work()
		if !errors.Is(err, ErrThreadBusy) {
			return err
		}
		r.mu.Lock()
		turn := r.active[threadID]
		r.mu.Unlock()
		if turn != nil {
			<-turn.done
		}
	}
}

// returnPending takes back the result of a task that had stopped or failed, or that was under
// way when the program closed, once the user made the colleague finish it.
func (r *Runner) returnPending(ctx context.Context, thread domain.Thread, colleague domain.Agent, position int64, restricted turnLimits) error {
	pending, err := r.Store.PendingTask(ctx, thread.ID)
	if errors.Is(err, domain.ErrNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	result, err := r.taskResult(ctx, pending, position, colleague, nil)
	if err != nil || len(result) == 1 { // Without an answer of the colleague, it still owes the task.
		return err
	}
	author, err := r.Store.Agent(ctx, pending.AuthorID)
	if err != nil {
		return err
	}
	if _, err := r.Store.TakePendingTask(ctx, thread.ID); errors.Is(err, domain.ErrNotFound) {
		return nil
	} else if err != nil {
		return err
	}
	return r.resume(ctx, pending.FromThreadID, author, result, restricted)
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
