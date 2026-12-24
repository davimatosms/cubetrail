package tools

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
)

// MemoryStore saves what an agent learned.
type MemoryStore interface {
	AppendMemory(slug, note string) error
}

// SaveMemory lets an agent remember something in future conversations.
type SaveMemory struct{ Store MemoryStore }

// Spec implements Tool.
func (SaveMemory) Spec() Spec {
	return Spec{
		Name:    "memory_save",
		Summary: "Saves a short, lasting fact about the project or the user's preferences to your memory",
		Schema:  json.RawMessage(`{"type":"object","properties":{"note":{"type":"string","description":"One sentence"}},"required":["note"]}`),
		Core:    true,
	}
}

// Prepare implements Tool.
func (t SaveMemory) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Note string `json:"note"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	note := strings.Join(strings.Fields(arguments.Note), " ") // One note per line.
	if note == "" {
		return Call{}, errors.New("the note is empty")
	}
	return Call{Title: "Save to memory", Risk: RiskNone, Details: map[string]string{"note": note}, Run: func(context.Context) (string, error) {
		if err := t.Store.AppendMemory(scope.Agent.Slug, note); err != nil {
			return "", err
		}
		return "Saved.", nil
	}}, nil
}
