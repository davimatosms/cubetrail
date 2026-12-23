package api

import (
	"context"
	"encoding/json"
)

func (s *Server) sendUserMessage(ctx context.Context, command Command) error {
	var payload struct {
		Content string `json:"content"`
	}
	if err := json.Unmarshal(command.Payload, &payload); err != nil {
		return badRequest("payload inválido")
	}
	return s.runner.Send(ctx, command.ThreadID, payload.Content)
}

func (s *Server) stopThread(_ context.Context, command Command) error {
	s.runner.Stop(command.ThreadID)
	return nil
}
