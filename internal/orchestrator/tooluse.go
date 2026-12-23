package orchestrator

import (
	"context"
	"errors"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const toolPreviewLimit = 300

var errApprovalUnavailable = errors.New("esta ação precisa da aprovação do usuário")

// useTool runs one call and saves its result. Failures go back to the model, which can
// correct itself; only a cancellation or a storage problem ends the turn.
func (r *Runner) useTool(ctx context.Context, scope tools.Scope, toolbox *tools.Toolbox, request domain.ToolCall, outputLimit int) error {
	r.publish(events.ToolCall, scope.ThreadID, events.ToolCallPayload{
		ToolCallID: request.ID, AgentID: scope.Agent.ID, ToolName: request.Name, Arguments: request.Arguments,
	})
	output, err := r.executeTool(ctx, scope, toolbox, request)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	status := domain.StatusComplete
	if err != nil {
		status = domain.StatusFailed
		output = fmt.Sprintf("Erro: %v\n%s", err, output)
	}
	output = tools.Truncate(output, outputLimit)
	r.Logger.Info("ferramenta usada", "thread_id", scope.ThreadID, "agent", scope.Agent.Slug, "tool", request.Name, "status", status)
	r.publish(events.ToolResult, scope.ThreadID, events.ToolResultPayload{
		ToolCallID: request.ID, Status: status, Preview: tools.Truncate(output, toolPreviewLimit),
	})
	return r.appendMessage(ctx, domain.Message{
		ThreadID: scope.ThreadID, Role: domain.RoleTool, AgentID: scope.Agent.ID, ToolCallID: request.ID, Content: output, Status: status,
	})
}

func (r *Runner) executeTool(ctx context.Context, scope tools.Scope, toolbox *tools.Toolbox, request domain.ToolCall) (string, error) {
	call, err := toolbox.Prepare(ctx, scope, request.Name, request.Arguments)
	if err != nil {
		return "", err
	}
	if call.NeedsApproval(scope.Agent) {
		return "", errApprovalUnavailable
	}
	return call.Run(ctx)
}
