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
	rules, err := r.Store.PermissionRules(ctx)
	if err != nil {
		return "", err
	}
	effect, rule := domain.DecideByRules(rules, scope.Agent.ID, call.Subject)
	if effect == domain.RuleDeny {
		record.Decision, record.Rule = domain.DecidedByRule, rule.Pattern
		return "", fmt.Errorf("a rule of the user never allows %q. Do not look for another way to do it", rule.Pattern)
	}
	isAllowedByRule := effect == domain.RuleAllow && call.Risk != tools.RiskAlwaysAsk
	concern := ""
	if !isAllowedByRule && canBeReviewed(call) {
		opinion, err := r.review(ctx, scope, call)
		if err != nil {
			return "", err
		}
		if opinion.isSafe {
			record.Decision = domain.DecidedByReview
			return finishAction(ctx, record, call.Run)
		}
		concern = opinion.concern
	}
	switch {
	case !call.NeedsApproval(scope.Agent) && call.Risk == tools.RiskNone:
		record.Decision = domain.DecidedByNobody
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
			return finishAction(ctx, record, func(ctx context.Context) (string, error) { return runEdited(ctx, call, answer.Edits) })
		}
	}
	return finishAction(ctx, record, call.Run)
}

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

func finishAction(ctx context.Context, record *domain.ActionRecord, run func(context.Context) (string, error)) (string, error) {
	output, err := run(ctx)
	switch {
	case ctx.Err() != nil:
		record.Outcome = domain.ActionInterrupted
	case err != nil:
		record.Outcome = domain.ActionFailed
	default:
		record.Outcome = domain.ActionDone
	}
	return output, err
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
