package orchestrator

import (
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// maxIdenticalCalls is how many times in a row an agent may repeat the same tool call.
const maxIdenticalCalls = 3

// guard stops a turn that spends too much or goes nowhere. One guard covers the whole
// turn, including every agent that receives part of the task.
type guard struct {
	tokenBudget int
	used        domain.Usage
	lastCall    string
	repetitions int
}

// beforeModelCall refuses a new call to the model when a limit was reached.
func (g *guard) beforeModelCall(agent domain.Agent, stepsTaken int) error {
	if stepsTaken >= agent.MaxSteps {
		return fmt.Errorf("%s reached the limit of %d steps, say whether to continue", agent.Name, agent.MaxSteps)
	}
	if g.used.Total() >= g.tokenBudget {
		return fmt.Errorf("the limit of %d tokens for this task was reached, say whether to continue", g.tokenBudget)
	}
	return nil
}

func (g *guard) recordUsage(usage domain.Usage) { g.used = g.used.Add(usage) }

// beforeToolCall refuses the same call repeated in a row. Repeating it after something
// else is fine: running the tests again after a fix is expected.
func (g *guard) beforeToolCall(agent domain.Agent, call domain.ToolCall) error {
	signature := agent.ID + "\x00" + call.Name + "\x00" + string(call.Arguments)
	if signature != g.lastCall {
		g.lastCall, g.repetitions = signature, 0
	}
	g.repetitions++
	if g.repetitions >= maxIdenticalCalls {
		return fmt.Errorf("%s repeated the same action %d times without progress and was stopped", agent.Name, g.repetitions)
	}
	return nil
}
