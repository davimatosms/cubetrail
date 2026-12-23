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
		Summary: "Guarda um fato curto e duradouro sobre o projeto ou as preferências do usuário na sua memória",
		Schema:  json.RawMessage(`{"type":"object","properties":{"note":{"type":"string","description":"Uma frase"}},"required":["note"]}`),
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
		return Call{}, errors.New("a nota está vazia")
	}
	return Call{Title: "Guardar na memória", Risk: RiskNone, Details: map[string]string{"note": note}, Run: func(context.Context) (string, error) {
		if err := t.Store.AppendMemory(scope.Agent.Slug, note); err != nil {
			return "", err
		}
		return "Guardado.", nil
	}}, nil
}
