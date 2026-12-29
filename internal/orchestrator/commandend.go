package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// maxCommandReturns is how many times the same command, started again and again, makes an agent
// go on after one message of the user.
const maxCommandReturns = 10

// returnCommand gives the agent the result of a background command, once no turn is in the way,
// and makes it go on with the work. The new turn spends from the budget of the one that started
// the command.
func (r *Runner) returnCommand(threadID, agentID string, ended tools.EndedCommand, restricted turnLimits) {
	ctx := context.Background() // The command outlives the turn that started it.
	err := r.whenIdle(threadID, func() error {
		if ended.IsKnown() {
			return nil // The agent looked at it during its turn.
		}
		agent, err := r.Store.Agent(ctx, agentID)
		if err != nil {
			return err
		}
		settings, err := r.Store.Settings(ctx)
		if err != nil {
			return err
		}
		r.mu.Lock()
		isBusy, halted := r.active[threadID] != nil, r.halted[threadID]
		r.mu.Unlock()
		if isBusy {
			return ErrThreadBusy // How this turn ends decides what happens.
		}
		// After a stop, a failure or a limit, the user decides whether the work goes on.
		isLooping := !restricted.chain.canReturn(ended.Command())
		if halted || isLooping || restricted.chain.isExhausted(agent) {
			return r.WhileIdle(threadID, func() error {
				result := commandResult(threadID, agent, ended, settings.ToolOutputLimit)
				if isLooping {
					result = append(result, domain.Message{
						ThreadID: threadID, Role: domain.RoleEvent, AgentID: agent.ID, Status: domain.StatusFailed,
						Content: fmt.Sprintf("%s ran the same background command more than %d times for one request, say whether to continue", agent.Name, maxCommandReturns),
					})
				}
				return r.appendAll(ctx, result)
			})
		}
		next := restricted
		next.resumes = &agent
		_, err = r.begin(ctx, threadID, next, func() (domain.Message, error) {
			result := commandResult(threadID, agent, ended, settings.ToolOutputLimit)
			if err := r.appendMessage(ctx, result[0]); err != nil {
				return domain.Message{}, err
			}
			restricted.chain.countReturn(ended.Command())
			last := result[1]
			last.ID, last.CreatedAt = domain.NewID(), time.Now().UTC()
			return r.Store.AppendMessage(ctx, last)
		})
		return err
	})
	if err != nil && !errors.Is(err, ErrStopped) && !errors.Is(err, domain.ErrNotFound) {
		r.Logger.Error("failed to return the result of a background command", "thread_id", threadID, "error", err)
	}
}

// commandResult is what the conversation would have if the agent had looked at the command. The
// output stays the result of a tool, so that nothing in it reads as a request of the user.
func commandResult(threadID string, agent domain.Agent, ended tools.EndedCommand, outputLimit int) []domain.Message {
	call, output := ended.Read()
	return []domain.Message{
		{ThreadID: threadID, Role: domain.RoleAgent, AgentID: agent.ID, Status: domain.StatusComplete, ToolCalls: []domain.ToolCall{call}},
		{ThreadID: threadID, Role: domain.RoleTool, AgentID: agent.ID, Status: domain.StatusComplete, ToolCallID: call.ID, Content: tools.Truncate(output, outputLimit)},
	}
}
