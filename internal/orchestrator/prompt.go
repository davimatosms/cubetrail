package orchestrator

import (
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

// buildPrompt converts the saved history into what the model reads.
func buildPrompt(agent domain.Agent, soul string, history []domain.Message) []llm.Message {
	prompt := []llm.Message{{Role: llm.RoleSystem, Content: systemPrompt(agent, soul)}}
	for _, message := range history {
		switch {
		case message.Role == domain.RoleUser:
			prompt = append(prompt, llm.Message{Role: llm.RoleUser, Content: message.Content})
		case message.Role == domain.RoleAgent && message.Content != "":
			prompt = append(prompt, llm.Message{Role: llm.RoleAssistant, Content: message.Content})
		}
	}
	return prompt
}

func systemPrompt(agent domain.Agent, soul string) string {
	return fmt.Sprintf("Você é %s, um agente do CubeTrail. Sua função: %s. Responda no idioma do usuário.\n\n%s", agent.Name, agent.Role, soul)
}
