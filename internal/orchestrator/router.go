package orchestrator

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// maxHandoffs is how many times agents may pass the task along after one user message.
const maxHandoffs = 6

// mentionPattern requires a boundary before "@", so that e-mail addresses do not match.
var mentionPattern = regexp.MustCompile(`(?:^|[\s(,;:])@([a-z0-9]+(?:-[a-z0-9]+)*)`)

// handoffPattern only accepts a mention that opens a line, because agents also cite each
// other in the middle of a sentence without wanting to delegate.
var handoffPattern = regexp.MustCompile(`(?m)^[ \t*_>-]*@([a-z0-9]+(?:-[a-z0-9]+)*)[*_]*[ \t:,]+\S`)

// recipients returns the agents a user message calls, in order. Without a known mention,
// the message goes to the agent that owns the thread.
func recipients(text string, team []domain.Agent, owner domain.Agent) []domain.Agent {
	if mentioned := matchAgents(mentionPattern, text, team); len(mentioned) > 0 {
		return mentioned
	}
	return []domain.Agent{owner}
}

// handoffs returns the agents to which the author's answer passes work.
func handoffs(answer string, team []domain.Agent, author domain.Agent) []domain.Agent {
	var targets []domain.Agent
	for _, agent := range matchAgents(handoffPattern, answer, team) {
		if agent.ID != author.ID {
			targets = append(targets, agent)
		}
	}
	return targets
}

func matchAgents(pattern *regexp.Regexp, text string, team []domain.Agent) []domain.Agent {
	bySlug := map[string]domain.Agent{}
	for _, agent := range team {
		bySlug[agent.Slug] = agent
	}
	var found []domain.Agent
	for _, match := range pattern.FindAllStringSubmatch(strings.ToLower(text), -1) {
		if agent, known := bySlug[match[1]]; known {
			found = append(found, agent)
			delete(bySlug, match[1]) // Each agent is called once per message.
		}
	}
	return found
}

// teamPrompt teaches an agent who its colleagues are and how to pass work to them.
func teamPrompt(self domain.Agent, team []domain.Agent) string {
	var text strings.Builder
	for _, agent := range team {
		if agent.ID != self.ID {
			fmt.Fprintf(&text, "- @%s: %s\n", agent.Slug, agent.Role)
		}
	}
	if text.Len() == 0 {
		return ""
	}
	return "# Sua equipe\n\n" + text.String() +
		"\nPara passar uma tarefa, termine a resposta com uma linha que comece com a menção, como \"@nome faça tal coisa\". " +
		"Só passe tarefas que são da função do outro agente e que o usuário pediu. Quando o trabalho terminar, não mencione ninguém."
}
