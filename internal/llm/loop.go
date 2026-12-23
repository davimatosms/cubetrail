package llm

import (
	"context"
	"errors"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// ErrStepLimit means that a loop used all the steps it was given.
var ErrStepLimit = errors.New("limite de passos atingido")

// AgentLoop is a provider that calls the model again after each tool by itself, such as
// Claude Code. The handler still runs every tool, so approvals and limits stay with us.
type AgentLoop interface {
	Provider
	RunLoop(ctx context.Context, request Request, maxSteps int, handler LoopHandler) error
}

// LoopHandler follows a loop. An error from any method ends the loop with that error.
type LoopHandler interface {
	// OnText receives each piece of the current answer.
	OnText(chunk string)
	// OnAnswer closes the current answer. The tools it asks for run after it returns.
	OnAnswer(response Response) error
	// UseTool may be called by several goroutines, for tools requested in parallel.
	UseTool(ctx context.Context, call domain.ToolCall) (ToolOutput, error)
}

// ToolOutput is what the model reads after using a tool.
type ToolOutput struct {
	Text   string
	Failed bool
}
