package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const toolPreviewLimit = 300

var errReadOnly = errors.New("you can only read now. Describe the change in your answer")

var errPlanMode = errors.New("the conversation is in plan mode, so nothing can change yet. Only read, and present the plan to the user")

// useTool runs one call and saves its result. Failures go back to the model, which can
// correct itself; only a cancellation or a storage problem ends the turn.
func (r *Runner) useTool(ctx context.Context, scope tools.Scope, toolbox *tools.Toolbox, request domain.ToolCall, outputLimit int) (llm.ToolOutput, error) {
	r.publish(events.ToolCall, scope.ThreadID, events.ToolCallPayload{
		ToolCallID: request.ID, AgentID: scope.Agent.ID, ToolName: request.Name, Arguments: request.Arguments,
	})
	var attachmentIDs []string
	scope.Attach = func(ctx context.Context, name string, content []byte) error {
		attachment, err := domain.NewAttachment(scope.ThreadID, name, content, time.Now().UTC())
		if err != nil {
			return err
		}
		if err := r.Store.SaveAttachment(ctx, attachment, content); err != nil {
			return err
		}
		attachmentIDs = append(attachmentIDs, attachment.ID)
		return nil
	}
	scope.KeepBackup = func(ctx context.Context, backup domain.FileBackup) error {
		return r.Store.SaveFileBackup(ctx, scope.ThreadID, backup)
	}
	record := domain.ActionRecord{AgentID: scope.Agent.ID, AgentName: scope.Agent.Name, ThreadID: scope.Conversation(), Tool: request.Name, Outcome: domain.ActionNotRun}
	output, err := r.executeTool(ctx, scope, toolbox, request, &record)
	if logErr := r.recordAction(ctx, record); logErr != nil {
		return llm.ToolOutput{}, logErr // Without a log, the agent stops.
	}
	if ctx.Err() != nil {
		return llm.ToolOutput{}, ctx.Err()
	}
	status := domain.StatusComplete
	if err != nil {
		status = domain.StatusFailed
		output = fmt.Sprintf("Error: %v\n%s", err, output)
	}
	output = tools.Truncate(output, outputLimit)
	r.Logger.Info("tool used", "thread_id", scope.ThreadID, "agent", scope.Agent.Slug, "tool", request.Name, "status", status)
	r.publish(events.ToolResult, scope.ThreadID, events.ToolResultPayload{
		ToolCallID: request.ID, Status: status, Preview: tools.Truncate(output, toolPreviewLimit),
	})
	return llm.ToolOutput{Text: output, Failed: err != nil}, r.appendMessage(ctx, domain.Message{
		ThreadID: scope.ThreadID, Role: domain.RoleTool, AgentID: scope.Agent.ID, ToolCallID: request.ID, Content: output, Status: status,
	}, attachmentIDs...)
}

func (r *Runner) executeTool(ctx context.Context, scope tools.Scope, toolbox *tools.Toolbox, request domain.ToolCall, record *domain.ActionRecord) (string, error) {
	call, err := toolbox.Prepare(ctx, scope, request.Name, request.Arguments)
	if err != nil {
		return "", err
	}
	record.Title, record.Target, record.Decision = call.Title, call.Subject.Text, domain.DecidedByMode
	thread, err := r.Store.Thread(ctx, scope.Conversation()) // The user may change the mode at any time.
	if err != nil {
		return "", err
	}
	if thread.PlanMode && !call.ChangesNothing() {
		return "", errPlanMode
	}
	if scope.ReadOnly && !call.ChangesNothing() {
		return "", errReadOnly
	}
	rules, err := r.Store.PermissionRulesIn(ctx, scope.Project.ID)
	if err != nil {
		return "", err
	}
	effect, rule := domain.DecideByRules(rules, scope.Agent.ID, call.Subject)
	if effect == domain.RuleDeny {
		record.Decision, record.Rule = domain.DecidedByRule, rule.Pattern
		return "", fmt.Errorf("a rule of the user never allows %q. Do not look for another way to do it", rule.Pattern)
	}
	current, err := r.Store.Agent(ctx, scope.Agent.ID) // Turning full access off must stop a turn that already started.
	if err != nil {
		return "", err
	}
	hasFullAccess := call.FreedByFullAccess(current)
	if hasFullAccess && call.IsQuestion {
		record.Decision, record.Outcome = domain.DecidedByFull, domain.ActionDone
		return decideAlone, nil
	}
	isAllowedByRule := effect == domain.RuleAllow && call.Risk != tools.RiskAlwaysAsk
	concern := ""
	if !isAllowedByRule && !hasFullAccess && canBeReviewed(call) {
		opinion, err := r.review(ctx, scope, call)
		if err != nil {
			return "", err
		}
		if opinion.isSafe {
			record.Decision = domain.DecidedByReview
			return r.finishAction(ctx, scope, record, request.Arguments, call.Run)
		}
		concern = opinion.concern
	}
	switch {
	case !call.NeedsApproval(scope.Agent) && call.Risk == tools.RiskNone:
		record.Decision = domain.DecidedByNobody
	case hasFullAccess && !isAllowedByRule:
		record.Decision = domain.DecidedByFull
	case !call.NeedsApproval(scope.Agent) && concern == "":
		record.Decision = domain.DecidedByPolicy
	case isAllowedByRule:
		record.Decision, record.Rule = domain.DecidedByRule, rule.Pattern
	default:
		record.Decision = domain.DecidedByUser
		answer, err := r.approvals.ask(ctx, scope, request, call, concern)
		if answer.Decision == "" || answer.Decision == domain.ApprovalExpired {
			record.Decision = domain.DecidedByTime
		}
		if err != nil {
			return "", err
		}
		if call.IsQuestion {
			record.Outcome = domain.ActionDone
			return "The user answered: " + answer.Comment, nil
		}
		if len(answer.Edits) > 0 {
			arguments, err := withEdits(request.Arguments, answer.Edits)
			if err != nil {
				return "", err
			}
			return r.finishAction(ctx, scope, record, arguments, func(ctx context.Context) (string, error) { return runEdited(ctx, call, answer.Edits) })
		}
	}
	return r.finishAction(ctx, scope, record, request.Arguments, call.Run)
}

// decideAlone is the result of every question of an agent with full access. It is not an error,
// because models tend to give up after one.
const decideAlone = "With full access, the decision is yours. Choose the best option now and carry on with the remaining steps in this same turn. If only the user can do it, such as signing in, do everything else and say at the end what is missing."

// internalTools organize the work of the agent and do nothing outside of it.
var internalTools = []string{"load_tool", "todo_write"}

// recordAction ignores the requests that were not valid, because there was no action.
func (r *Runner) recordAction(ctx context.Context, record domain.ActionRecord) error {
	if record.Title == "" || slices.Contains(internalTools, record.Tool) {
		return nil
	}
	record.At = time.Now().UTC()
	return r.Store.RecordAction(context.WithoutCancel(ctx), record)
}

// finishAction runs an action that was allowed, between the hooks of the user.
func (r *Runner) finishAction(ctx context.Context, scope tools.Scope, record *domain.ActionRecord, arguments json.RawMessage, run func(context.Context) (string, error)) (string, error) {
	if slices.Contains(internalTools, record.Tool) {
		return run(ctx)
	}
	event := hooks.Event{Moment: domain.HookBefore, Agent: scope.Agent.Name, Tool: record.Tool, Title: record.Title, Arguments: arguments, Dir: scope.Dir, ProjectDir: scope.Project.Dir}
	if err := r.Hooks.Run(ctx, event); err != nil {
		if ctx.Err() == nil {
			record.Decision, record.Rule = domain.DecidedByHook, hookName(err)
		}
		return "", fmt.Errorf("the action did not run: %w", err)
	}
	output, err := run(ctx)
	switch {
	case ctx.Err() != nil:
		record.Outcome = domain.ActionInterrupted
		return output, err
	case err != nil:
		record.Outcome = domain.ActionFailed
	default:
		record.Outcome = domain.ActionDone
	}
	event.Moment, event.Outcome = domain.HookAfter, record.Outcome
	if hookErr := r.Hooks.Run(ctx, event); hookErr != nil {
		output += fmt.Sprintf("\n[The action ran. After it, %v]", hookErr)
	}
	return output, err
}

func hookName(err error) string {
	var failed *hooks.FailedError
	if errors.As(err, &failed) {
		return failed.Command
	}
	return hooks.ProjectFile
}

// withEdits gives the hooks the texts that the user left, not the ones of the agent.
func withEdits(arguments json.RawMessage, edits map[string]string) (json.RawMessage, error) {
	var fields map[string]any
	if err := json.Unmarshal(arguments, &fields); err != nil {
		return nil, fmt.Errorf("read the arguments: %w", err)
	}
	for name, text := range edits {
		fields[name] = text
	}
	return json.Marshal(fields)
}

// runEdited tells the agent what was really sent, so that it does not describe its own draft.
func runEdited(ctx context.Context, call tools.Call, edits map[string]string) (string, error) {
	edited, err := editCall(call, edits)
	if err != nil {
		return "", err
	}
	changes, err := json.Marshal(edits)
	if err != nil {
		return "", fmt.Errorf("describe the edits: %w", err)
	}
	output, err := edited.Run(ctx)
	return fmt.Sprintf("The user changed this before approving: %s\n%s", changes, output), err
}
