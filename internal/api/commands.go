package api

import (
	"context"
	"encoding/json"
)

func (s *Server) sendUserMessage(ctx context.Context, command Command) error {
	var payload struct {
		Content       string   `json:"content"`
		AttachmentIDs []string `json:"attachment_ids"`
	}
	if err := json.Unmarshal(command.Payload, &payload); err != nil {
		return badRequest("invalid payload")
	}
	return s.runner.Send(ctx, command.ThreadID, payload.Content, payload.AttachmentIDs...)
}

func (s *Server) stopThread(_ context.Context, command Command) error {
	s.runner.Stop(command.ThreadID)
	return nil
}
