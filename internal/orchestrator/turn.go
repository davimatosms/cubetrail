package orchestrator

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/tools"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

var errTooManyHandoffs = errors.New("the agents handed the task to each other too many times, say how you want to continue")

// runTurn makes each agent answer in order. The tasks they pass to colleagues only start
// when the returned functions run, after the turn.
func (r *Runner) runTurn(ctx context.Context, thread domain.Thread, queue []domain.Agent, complexity models.Complexity, restricted turnLimits) (delegated []func(context.Context) error, err error) {
	settings, err := r.Store.Settings(ctx)
	if err != nil {
		return nil, r.reportFailure(ctx, thread, queue[0], err)
	}
	if restricted.tokenBudget > 0 {
		settings.TurnTokenBudget = min(settings.TurnTokenBudget, restricted.tokenBudget)
	}
	// A budget of its own is for work that nobody is watching, so it is final.
	limits := restricted.chain.guard(settings.TurnTokenBudget, restricted.tokenBudget == 0)
	for len(queue) > 0 {
		agent := queue[0]
		queue = queue[1:]
		reply, err := r.answer(ctx, thread, agent, complexity, settings, limits, restricted)
		if err != nil {
			return nil, r.reportFailure(ctx, thread, agent, err)
		}
		team, err := r.Store.Agents(ctx)
		if err != nil {
			return nil, r.reportFailure(ctx, thread, agent, err)
		}
		tasks := handoffs(reply, team, agent)
		if err := restricted.chain.countHandoffs(len(tasks)); err != nil {
			return nil, r.reportFailure(ctx, thread, agent, err)
		}
		var elsewhere []handoff
		for _, task := range tasks {
			if task.target.ID != thread.AgentID {
				elsewhere = append(elsewhere, task)
				continue
			}
			// A guest gives the work back to the owner of this conversation.
			if err := r.announceHandoff(ctx, thread, agent, task.target); err != nil {
				return nil, r.reportFailure(ctx, thread, agent, err)
			}
			queue, complexity = append(queue, task.target), models.Complex // A task worth delegating is not simple.
		}
		if len(elsewhere) > 0 {
			delegated = append(delegated, func(ctx context.Context) error { return r.delegate(ctx, thread, agent, reply, elsewhere, restricted) })
		}
	}
	return delegated, nil
}

func (r *Runner) announceHandoff(ctx context.Context, thread domain.Thread, author, target domain.Agent) error {
	return r.appendMessage(ctx, domain.Message{
		ThreadID: thread.ID, Role: domain.RoleEvent, AgentID: author.ID, Status: domain.StatusComplete,
		Content: fmt.Sprintf("%s handed a task to %s", author.Name, target.Name),
	})
}

// answer runs the model until it stops asking for tools, and returns its last text.
func (r *Runner) answer(ctx context.Context, thread domain.Thread, agent domain.Agent, complexity models.Complexity, settings domain.Settings, limits *guard, restricted turnLimits) (string, error) {
	selection, err := r.Models.Resolve(ctx, agent, complexity)
	if err != nil {
		return "", err
	}
	project, err := r.Store.ProjectOf(ctx, thread)
	if err != nil {
		return "", err
	}
	settings.ProjectDir = project.Dir // The user may be looking at another project.
	dir, err := r.workingDir(ctx, thread, agent, settings)
	if err != nil {
		return "", err
	}
	scope := tools.Scope{Agent: agent, ThreadID: thread.ID, Dir: dir, Project: project, ReadOnly: restricted.readOnly}
	if !restricted.isAwaited {
		scope.CommandEnded = func(ended tools.EndedCommand) { r.returnCommand(thread.ID, agent.ID, ended, restricted) }
	}
	appTools, err := r.Apps.ToolsFor(ctx, agent.ID)
	if err != nil {
		return "", err
	}
	own := append([]tools.Tool{tools.WriteTodos{Save: r.saveTodos}, tools.AskUser{}, createSchedule{r}, tools.SavePage{Store: r.Store, Changed: r.pagesChanged}, tools.ReadPages{Store: r.Store}}, r.subtaskTools(complexity, settings, limits)...)
	if current, err := r.Store.Thread(ctx, thread.ID); err != nil {
		return "", err
	} else if current.PlanMode {
		own = append(own, tools.SubmitPlan{Leave: func(ctx context.Context, threadID string) error { return r.SetPlanMode(ctx, threadID, false) }})
	}
	skillTools, err := r.skillTools(ctx, scope)
	if err != nil {
		return "", err
	}
	return r.work(ctx, scope, selection, tools.NewToolbox(slices.Concat(r.Tools, own, skillTools, appTools)), settings, limits)
}

var errEmptyAnswer = errors.New("the model ended without an answer. Send the message again or choose another model")

// work repeats the calls to the model until it has nothing else to do.
func (r *Runner) work(ctx context.Context, scope tools.Scope, selection models.Selection, toolbox *tools.Toolbox, settings domain.Settings, limits *guard) (string, error) {
	agent := scope.Agent
	if loop, ok := selection.Provider.(llm.AgentLoop); ok {
		return r.runAgentLoop(ctx, loop, scope, selection, toolbox, settings, limits)
	}

	var reply string
	var isFinal, wasEmpty bool
	for step := 0; ; step++ {
		if step > 0 {
			steered, err := r.deliverSteered(ctx, scope.ThreadID)
			if err != nil {
				return "", err
			}
			if steered {
				step = 0 // The user gave new directions, so the agent gets all its steps again.
			} else if isFinal {
				return reply, nil
			}
		}
		if err := limits.beforeModelCall(agent, step); err != nil {
			return "", err
		}
		response, err := r.callModel(ctx, scope, selection, toolbox)
		if err != nil {
			return "", err
		}
		limits.recordUsage(response.Usage)
		reply, isFinal = response.Text, len(response.ToolCalls) == 0
		if isFinal && strings.TrimSpace(reply) == "" {
			// Small models sometimes only think. A second try usually answers.
			if wasEmpty {
				return "", errEmptyAnswer
			}
			isFinal = false
			wasEmpty = true
		} else {
			wasEmpty = false
		}
		for _, call := range response.ToolCalls {
			if err := limits.beforeToolCall(agent, call); err != nil {
				return "", err
			}
			if _, err := r.useTool(ctx, scope, toolbox, call, settings.ToolOutputLimit); err != nil {
				return "", err
			}
		}
	}
}

// workingDir returns the folder the agent may touch, or "" when there is none.
func (r *Runner) workingDir(ctx context.Context, thread domain.Thread, agent domain.Agent, settings domain.Settings) (string, error) {
	switch {
	case agent.WorkspaceMode == domain.WorkspaceNone || settings.ProjectDir == "":
		return "", nil
	case !workspace.IsFolder(settings.ProjectDir):
		return "", fmt.Errorf("the project folder %s was moved or deleted, find it to continue", filepath.Base(settings.ProjectDir))
	case agent.WorkspaceMode == domain.WorkspaceWorktree:
		first, err := r.firstThread(ctx, thread)
		if err != nil {
			return "", err
		}
		return r.Worktrees.Dir(ctx, first, settings.ProjectDir)
	default:
		return settings.ProjectDir, nil
	}
}

// callModel streams one response and saves it.
func (r *Runner) callModel(ctx context.Context, scope tools.Scope, selection models.Selection, toolbox *tools.Toolbox) (llm.Response, error) {
	threadID := scope.ThreadID
	prompt, err := r.preparePrompt(ctx, scope, selection, toolbox.Catalog(), toolbox.Specs())
	if err != nil {
		return llm.Response{}, err
	}
	message := r.startMessage(scope, selection)
	request := llm.Request{Model: selection.Model, Messages: prompt, Tools: toolbox.Specs()}
	response, streamErr := selection.Provider.Stream(ctx, request, func(chunk string) {
		r.publish(events.MessageDelta, threadID, events.MessageDeltaPayload{MessageID: message.ID, Chunk: chunk})
	})
	return response, errors.Join(streamErr, r.finishMessage(ctx, message, response, streamErr))
}

// startMessage announces an answer that is about to arrive.
func (r *Runner) startMessage(scope tools.Scope, selection models.Selection) domain.Message {
	message := domain.Message{
		ID: domain.NewID(), ThreadID: scope.ThreadID, Role: domain.RoleAgent, AgentID: scope.Agent.ID,
		Provider: selection.ProviderName, Model: selection.Model,
	}
	r.publish(events.MessageStart, scope.ThreadID, events.MessageStartPayload{MessageID: message.ID, AgentID: scope.Agent.ID, AgentSlug: scope.Agent.Slug})
	return message
}

// finishMessage saves what was produced, even when the answer was interrupted by streamErr.
func (r *Runner) finishMessage(ctx context.Context, message domain.Message, response llm.Response, streamErr error) error {
	message.Content, message.ToolCalls, message.Usage = response.Text, response.ToolCalls, response.Usage
	message.ProviderState = response.ProviderState
	if response.Model != "" { // The name of a family becomes the version that answered.
		message.Model = response.Model
	}
	message.Status = statusOf(ctx, streamErr)
	err := r.appendMessage(context.WithoutCancel(ctx), message)
	r.publish(events.MessageEnd, message.ThreadID, events.MessageEndPayload{
		MessageID: message.ID, Status: message.Status,
		TokensIn: message.Usage.TokensIn, TokensOut: message.Usage.TokensOut, CachedTokens: message.Usage.CachedTokens,
	})
	r.Logger.Info("model answer", "thread_id", message.ThreadID, "agent_id", message.AgentID, "model", message.Model, "status", message.Status,
		"tokens_in", message.Usage.TokensIn, "tokens_out", message.Usage.TokensOut, "cached_tokens", message.Usage.CachedTokens)
	return err
}

func (r *Runner) preparePrompt(ctx context.Context, scope tools.Scope, selection models.Selection, catalog string, specs []llm.ToolSpec) ([]llm.Message, error) {
	agent := scope.Agent
	soul, err := r.Identities.Read(agent.Slug, memory.SoulFile)
	if err != nil {
		return nil, err
	}
	learned, err := r.Identities.Read(agent.Slug, memory.MemoryFile)
	if err != nil {
		return nil, err
	}
	shared, err := r.Identities.Read(cmp.Or(scope.Project.Memory, memory.SharedSlug), memory.MemoryFile)
	if err != nil {
		return nil, err
	}
	team, err := r.Store.Agents(ctx)
	if err != nil {
		return nil, err
	}
	var rules []workspace.RulesFile
	if scope.Dir != "" {
		if rules, err = workspace.ProjectRules(ctx, scope.Dir); err != nil {
			return nil, err
		}
	}
	available, err := r.Skills.For(ctx, agent.ID, scope.Dir)
	if err != nil {
		return nil, err
	}
	input := promptInput{Agent: agent, Provider: selection.ProviderName, Model: selection.Model, Team: team, Soul: soul, Tools: catalog, Skills: available, Rules: rules, Memory: learned, Shared: shared}
	limit, err := r.historyLimit(ctx, selection, buildPrompt(input), specs)
	if err != nil {
		return nil, err
	}
	input.Summary, input.History, err = r.loadHistory(ctx, scope.ThreadID, agent, selection, limit)
	if err != nil {
		return nil, err
	}
	input.Attached, err = r.loadAttachments(ctx, input.History, selection, limit)
	if err != nil {
		return nil, err
	}
	return buildPrompt(input), nil
}

func statusOf(ctx context.Context, err error) domain.MessageStatus {
	switch {
	case err == nil:
		return domain.StatusComplete
	case errors.Is(context.Cause(ctx), ErrStopped):
		return domain.StatusStopped
	default:
		return domain.StatusFailed
	}
}

// reportFailure tells the user, live and in the history, why the agent could not finish.
// A turn the user stopped needs no explanation.
func (r *Runner) reportFailure(ctx context.Context, thread domain.Thread, agent domain.Agent, cause error) error {
	if errors.Is(context.Cause(ctx), ErrStopped) {
		return ErrStopped
	}
	r.Logger.Error("turn failed", "thread_id", thread.ID, "agent", agent.Slug, "error", cause)
	r.publish(events.AgentError, thread.ID, events.AgentErrorPayload{AgentID: agent.ID, Reason: cause.Error()})
	notice := domain.Message{
		ThreadID: thread.ID, Role: domain.RoleEvent, AgentID: agent.ID, Status: domain.StatusFailed,
		Content: fmt.Sprintf("%s could not finish: %v", agent.Name, cause),
	}
	if err := r.appendMessage(context.WithoutCancel(ctx), notice); err != nil {
		r.Logger.Error("failed to record the error in the conversation", "thread_id", thread.ID, "error", err)
	}
	return cause
}

// SetPlanMode changes, even in the middle of a turn, whether the agents can only read.
func (r *Runner) SetPlanMode(ctx context.Context, threadID string, on bool) error {
	if err := r.Store.SetPlanMode(ctx, threadID, on); err != nil {
		return err
	}
	r.publish(events.PlanModeChanged, threadID, events.PlanModePayload{PlanMode: on})
	return nil
}

func (r *Runner) pagesChanged() { r.publish(events.PagesUpdated, "", struct{}{}) }

// DismissTodos removes the steps that a stopped agent left. They come back if it writes them again.
func (r *Runner) DismissTodos(ctx context.Context, threadID string) error {
	return r.WhileIdle(threadID, func() error { return r.saveTodos(ctx, threadID, []domain.Todo{}) })
}

func (r *Runner) saveTodos(ctx context.Context, threadID string, todos []domain.Todo) error {
	if err := r.Store.SaveTodos(ctx, threadID, todos); err != nil {
		return err
	}
	r.publish(events.TodosUpdated, threadID, events.TodosUpdatedPayload{Todos: todos})
	return nil
}

func (r *Runner) publish(eventType events.Type, threadID string, payload any) {
	r.Hub.Publish(events.Event{Type: eventType, ThreadID: threadID, Payload: payload})
}
