package orchestrator

import (
	"context"
	"errors"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
)

var errTooManyHandoffs = errors.New("os agentes passaram a tarefa entre si vezes demais, diga como quer continuar")

// runTurn makes each agent answer in order, following the tasks they pass to each other.
func (r *Runner) runTurn(ctx context.Context, thread domain.Thread, queue []domain.Agent) {
	for handoffCount := 0; len(queue) > 0; {
		agent := queue[0]
		queue = queue[1:]
		reply, err := r.answer(ctx, thread, agent)
		if errors.Is(context.Cause(ctx), errStopped) {
			return
		}
		if err == nil {
			var next []domain.Agent
			next, err = r.announceHandoffs(ctx, thread, agent, reply)
			queue = append(queue, next...)
			handoffCount += len(next)
		}
		if err == nil && handoffCount > maxHandoffs {
			err = errTooManyHandoffs
		}
		if err != nil {
			r.reportFailure(ctx, thread, agent, err)
			return
		}
	}
}

// announceHandoffs records in the conversation who received the next tasks.
func (r *Runner) announceHandoffs(ctx context.Context, thread domain.Thread, author domain.Agent, reply string) ([]domain.Agent, error) {
	team, err := r.store.Agents(ctx)
	if err != nil {
		return nil, err
	}
	targets := handoffs(reply, team, author)
	for _, target := range targets {
		err := r.appendMessage(ctx, domain.Message{
			ThreadID: thread.ID, Role: domain.RoleEvent, AgentID: author.ID, Status: domain.StatusComplete,
			Content: fmt.Sprintf("%s passou uma tarefa para %s", author.Name, target.Name),
		})
		if err != nil {
			return nil, err
		}
	}
	return targets, nil
}

// answer runs the model once and returns the text it wrote.
func (r *Runner) answer(ctx context.Context, thread domain.Thread, agent domain.Agent) (string, error) {
	selection, err := r.models.Resolve(ctx, agent)
	if err != nil {
		return "", err
	}
	prompt, err := r.preparePrompt(ctx, thread.ID, agent, selection)
	if err != nil {
		return "", err
	}

	message := domain.Message{
		ID: domain.NewID(), ThreadID: thread.ID, Role: domain.RoleAgent, AgentID: agent.ID,
		Provider: selection.ProviderName, Model: selection.Model,
	}
	r.publish(events.MessageStart, thread.ID, events.MessageStartPayload{MessageID: message.ID, AgentID: agent.ID, AgentSlug: agent.Slug})
	request := llm.Request{Model: selection.Model, Messages: prompt}
	response, streamErr := selection.Provider.Stream(ctx, request, func(chunk string) {
		r.publish(events.MessageDelta, thread.ID, events.MessageDeltaPayload{MessageID: message.ID, Chunk: chunk})
	})

	message.Content, message.Usage = response.Text, response.Usage
	message.Status = statusOf(ctx, streamErr)
	// What was produced is saved even when the turn was interrupted.
	saveErr := r.appendMessage(context.WithoutCancel(ctx), message)
	r.publish(events.MessageEnd, thread.ID, events.MessageEndPayload{
		MessageID: message.ID, Status: message.Status,
		TokensIn: message.Usage.TokensIn, TokensOut: message.Usage.TokensOut, CachedTokens: message.Usage.CachedTokens,
	})
	r.logger.Info("resposta do modelo", "thread_id", thread.ID, "agent", agent.Slug, "model", selection.Model, "status", message.Status,
		"tokens_in", message.Usage.TokensIn, "tokens_out", message.Usage.TokensOut, "cached_tokens", message.Usage.CachedTokens)
	return response.Text, errors.Join(streamErr, saveErr)
}

func (r *Runner) preparePrompt(ctx context.Context, threadID string, agent domain.Agent, selection models.Selection) ([]llm.Message, error) {
	soul, err := r.identities.Read(agent.Slug, memory.SoulFile)
	if err != nil {
		return nil, err
	}
	learned, err := r.identities.Read(agent.Slug, memory.MemoryFile)
	if err != nil {
		return nil, err
	}
	team, err := r.store.Agents(ctx)
	if err != nil {
		return nil, err
	}
	summary, history, err := r.loadHistory(ctx, threadID, selection)
	if err != nil {
		return nil, err
	}
	return buildPrompt(promptInput{Agent: agent, Team: team, Soul: soul, Memory: learned, Summary: summary, History: history}), nil
}

func statusOf(ctx context.Context, err error) domain.MessageStatus {
	switch {
	case err == nil:
		return domain.StatusComplete
	case errors.Is(context.Cause(ctx), errStopped):
		return domain.StatusStopped
	default:
		return domain.StatusFailed
	}
}

// reportFailure tells the user, live and in the history, why the agent could not finish.
func (r *Runner) reportFailure(ctx context.Context, thread domain.Thread, agent domain.Agent, cause error) {
	r.logger.Error("turno falhou", "thread_id", thread.ID, "agent", agent.Slug, "error", cause)
	r.publish(events.AgentError, thread.ID, events.AgentErrorPayload{AgentID: agent.ID, Reason: cause.Error()})
	notice := domain.Message{
		ThreadID: thread.ID, Role: domain.RoleEvent, AgentID: agent.ID, Status: domain.StatusFailed,
		Content: fmt.Sprintf("%s não conseguiu terminar: %v", agent.Name, cause),
	}
	if err := r.appendMessage(context.WithoutCancel(ctx), notice); err != nil {
		r.logger.Error("falha ao registrar o erro na conversa", "thread_id", thread.ID, "error", err)
	}
}

func (r *Runner) publish(eventType events.Type, threadID string, payload any) {
	r.hub.Publish(events.Event{Type: eventType, ThreadID: threadID, Payload: payload})
}
