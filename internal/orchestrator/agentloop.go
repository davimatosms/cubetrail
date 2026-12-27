package orchestrator

import (
	"context"
	"errors"
	"sync"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// errSteered ends a loop so that it starts again with the new directions of the user.
var errSteered = errors.New("the user changed the direction of the work")

// errBudgetReached ends a loop so that it starts again with a new token count and, when the
// history is long, a summary of it.
var errBudgetReached = errors.New("the token budget was reached")

// runAgentLoop repeats the loop of the provider each time the user steers it or the token
// budget is reached.
func (r *Runner) runAgentLoop(ctx context.Context, loop llm.AgentLoop, scope tools.Scope, selection models.Selection, toolbox *tools.Toolbox, settings domain.Settings, limits *guard) (string, error) {
	steps := 0
	for {
		reply, taken, err := r.runLoopOnce(ctx, loop, scope, selection, toolbox, settings, limits, steps)
		if errors.Is(err, errBudgetReached) {
			steps += taken // Continuing by itself does not give the agent more steps.
			continue
		}
		steps = 0
		if errors.Is(err, errSteered) {
			continue
		}
		if err != nil {
			return "", err
		}
		if steered, err := r.deliverSteered(ctx, scope.ThreadID); err != nil || !steered {
			return reply, err
		}
	}
}

// runLoopOnce answers with a provider that repeats the calls to the model by itself. The
// messages, tools and limits are the same as in our own loop. It also returns how many steps it
// took, besides the stepsTaken before it.
func (r *Runner) runLoopOnce(ctx context.Context, loop llm.AgentLoop, scope tools.Scope, selection models.Selection, toolbox *tools.Toolbox, settings domain.Settings, limits *guard, stepsTaken int) (reply string, steps int, err error) {
	if err := limits.beforeModelCall(scope.Agent, stepsTaken); err != nil {
		return "", 0, err
	}
	// The loop loads the schemas on its own, so there is no catalog to show.
	prompt, err := r.preparePrompt(ctx, scope, selection, "", toolbox.Specs())
	if err != nil {
		return "", 0, err
	}
	recorder := &loopRecorder{runner: r, ctx: ctx, scope: scope, selection: selection, toolbox: toolbox, outputLimit: settings.ToolOutputLimit, limits: limits}
	request := llm.Request{Model: selection.Model, Messages: prompt, Tools: toolbox.AllSpecs()}
	err = loop.RunLoop(ctx, request, stepLimit(scope.Agent)-stepsTaken, recorder)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if recorder.current != nil { // Interrupted in the middle of an answer.
		err = errors.Join(err, r.finishMessage(ctx, *recorder.current, llm.Response{Text: recorder.partial}, errors.Join(err, llm.ErrIncompleteResponse)))
	}
	if errors.Is(err, llm.ErrStepLimit) {
		return "", recorder.steps, limits.beforeModelCall(scope.Agent, stepLimit(scope.Agent))
	}
	return recorder.lastText, recorder.steps, err
}

// loopRecorder implements llm.LoopHandler.
type loopRecorder struct {
	runner      *Runner
	ctx         context.Context
	scope       tools.Scope
	selection   models.Selection
	toolbox     *tools.Toolbox
	outputLimit int

	steps    int
	current  *domain.Message // The answer being received, or nil between answers.
	partial  string
	lastText string

	mu           sync.Mutex // One tool at a time, which also protects the fields below and the toolbox.
	limits       *guard
	pendingTools int  // Tools of the last answer that did not run yet.
	reached      bool // The last answer reached the budget, even if another agent renewed the count since.
}

func (l *loopRecorder) start() {
	if l.current == nil {
		message := l.runner.startMessage(l.scope, l.selection)
		l.current, l.partial = &message, ""
	}
}

func (l *loopRecorder) OnText(chunk string) {
	l.start()
	l.partial += chunk
	l.runner.publish(events.MessageDelta, l.scope.ThreadID, events.MessageDeltaPayload{MessageID: l.current.ID, Chunk: chunk})
}

func (l *loopRecorder) OnAnswer(response llm.Response) error {
	l.start()
	message := *l.current
	l.current, l.lastText = nil, response.Text
	if err := l.runner.finishMessage(l.ctx, message, response, nil); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.steps++
	l.limits.recordUsage(response.Usage)
	if len(response.ToolCalls) == 0 {
		return nil
	}
	l.pendingTools = len(response.ToolCalls)
	// A new count waits for the results of these tools, or they would be lost.
	reached, err := l.limits.budgetReached(l.scope.Agent)
	l.reached = reached
	return err
}

func (l *loopRecorder) UseTool(ctx context.Context, call domain.ToolCall) (llm.ToolOutput, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.limits.beforeToolCall(l.scope.Agent, call); err != nil {
		return llm.ToolOutput{}, err
	}
	output, err := l.runner.useTool(ctx, l.scope, l.toolbox, call, l.outputLimit)
	l.pendingTools--
	if err != nil || l.pendingTools > 0 {
		return output, err
	}
	// Every tool has its result saved, so the loop can restart without losing anything.
	steered, err := l.runner.deliverSteered(ctx, l.scope.ThreadID)
	if err != nil {
		return output, err
	}
	if steered {
		return output, errSteered
	}
	reached, err := l.limits.budgetReached(l.scope.Agent)
	if err == nil && (reached || l.reached) {
		err = errBudgetReached
	}
	return output, err
}
