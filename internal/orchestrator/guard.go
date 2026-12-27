package orchestrator

import (
	"fmt"
	"math"
	"sync"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// maxIdenticalCalls is how many times in a row an agent may repeat the same tool call.
const maxIdenticalCalls = 3

// maxContinuations is how many times a task starts a new token count by itself before it asks
// the user.
const maxContinuations = 10

// guard stops a turn that spends too much or goes nowhere. One guard covers the whole
// turn, including every agent that receives part of the task.
type guard struct {
	tokenBudget int
	continues   bool // Starts a new count at the budget instead of stopping.
	spent       *spending
	lastCall    string
	repetitions int
}

// spending is shared by the agents that work on the turn at the same time.
type spending struct {
	mu            sync.Mutex
	used          domain.Usage // Since the last continuation.
	continuations int
	subtasks      int
}

func newGuard(tokenBudget int, continues bool) *guard {
	return &guard{tokenBudget: tokenBudget, continues: continues, spent: &spending{}}
}

// fork watches other work that spends from the same budget.
func (g *guard) fork() *guard {
	return &guard{tokenBudget: g.tokenBudget, continues: g.continues, spent: g.spent}
}

// beforeSubtasks refuses to split the turn in too many pieces.
func (g *guard) beforeSubtasks(count int) error {
	g.spent.mu.Lock()
	defer g.spent.mu.Unlock()
	if g.spent.subtasks+count > maxSubtasksPerTurn {
		return fmt.Errorf("this task can have up to %d subtasks and already had %d", maxSubtasksPerTurn, g.spent.subtasks)
	}
	g.spent.subtasks += count
	return nil
}

// stepLimit is how many steps the agent may take in one turn. Full access has no limit.
func stepLimit(agent domain.Agent) int {
	if agent.FullAccess {
		return math.MaxInt32
	}
	return agent.MaxSteps
}

// budgetReached tells whether the next call needs a new count. The error means that the task
// cannot have another one.
func (g *guard) budgetReached(agent domain.Agent) (bool, error) {
	g.spent.mu.Lock()
	defer g.spent.mu.Unlock()
	return g.checkBudget(agent)
}

// checkBudget needs the lock of spent. With full access, a task has as many counts as it needs.
func (g *guard) checkBudget(agent domain.Agent) (bool, error) {
	switch {
	case g.spent.used.Total() < g.tokenBudget:
		return false, nil
	case !g.continues:
		return true, fmt.Errorf("the limit of %d tokens for this task was reached, say whether to continue", g.tokenBudget)
	case g.spent.continuations >= maxContinuations && !agent.FullAccess:
		return true, fmt.Errorf("this task reached the limit of %d tokens again after continuing by itself %d times, say whether to continue", g.tokenBudget, maxContinuations)
	}
	return true, nil
}

// beforeModelCall refuses a new call to the model when a limit was reached. At the token
// budget, it first tries to start a new count.
func (g *guard) beforeModelCall(agent domain.Agent, stepsTaken int) error {
	if stepsTaken >= stepLimit(agent) {
		return fmt.Errorf("%s reached the limit of %d steps, say whether to continue", agent.Name, agent.MaxSteps)
	}
	// Checked and renewed under one lock, so that agents working together use one continuation.
	g.spent.mu.Lock()
	defer g.spent.mu.Unlock()
	reached, err := g.checkBudget(agent)
	if err != nil {
		return err
	}
	if reached {
		g.spent.continuations++
		g.spent.used = domain.Usage{}
	}
	return nil
}

func (g *guard) recordUsage(usage domain.Usage) {
	g.spent.mu.Lock()
	defer g.spent.mu.Unlock()
	g.spent.used = g.spent.used.Add(usage)
}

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
