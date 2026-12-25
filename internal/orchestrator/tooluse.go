package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	output, err := r.executeTool(ctx, scope, toolbox, request)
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

func (r *Runner) executeTool(ctx context.Context, scope tools.Scope, toolbox *tools.Toolbox, request domain.ToolCall) (string, error) {
	call, err := toolbox.Prepare(ctx, scope, request.Name, request.Arguments)
	if err != nil {
		return "", err
	}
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
		return "", fmt.Errorf("a rule of the user never allows %q. Do not look for another way to do it", rule.Pattern)
	}
	isAllowedByRule := effect == domain.RuleAllow && call.Risk != tools.RiskAlwaysAsk
	if call.NeedsApproval(scope.Agent) && !isAllowedByRule {
		answer, err := r.approvals.ask(ctx, scope, request, call)
		if err != nil {
			return "", err
		}
		if call.IsQuestion {
			return "The user answered: " + answer.Comment, nil
		}
		if len(answer.Edits) > 0 {
			return runEdited(ctx, call, answer.Edits)
		}
	}
	return call.Run(ctx)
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
