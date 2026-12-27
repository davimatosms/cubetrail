package orchestrator

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// maxHandoffs is how many times agents may pass the task along after one user message.
const maxHandoffs = 6

// mentionPattern requires a boundary before "@", so that e-mail addresses do not match.
var mentionPattern = regexp.MustCompile(`(?:^|[\s(,;:])@([a-z0-9]+(?:-[a-z0-9]+)*)`)

// handoffPattern only accepts a mention that opens a line, because agents also cite each
// other in the middle of a sentence without wanting to delegate.
var handoffPattern = regexp.MustCompile(`(?mi)^[ \t*_>-]*@([a-z0-9]+(?:-[a-z0-9]+)*)[*_]*[ \t:,]+\S`)

// recipients returns the agents a user message calls, in order. Without a known mention,
// the message goes to the agent that owns the thread.
func recipients(text string, team []domain.Agent, owner domain.Agent) []domain.Agent {
	if mentioned := matchAgents(mentionPattern, text, team); len(mentioned) > 0 {
		return mentioned
	}
	return []domain.Agent{owner}
}

// handoffs returns the tasks that the author's answer passes on. Each one goes from its
// mention to the next, and two for the same agent become one.
func handoffs(answer string, team []domain.Agent, author domain.Agent) []handoff {
	bySlug := map[string]domain.Agent{}
	for _, agent := range team {
		if agent.ID != author.ID {
			bySlug[agent.Slug] = agent
		}
	}
	var tasks []handoff
	matches := handoffPattern.FindAllStringSubmatchIndex(answer, -1)
	for index, match := range matches {
		target, known := bySlug[strings.ToLower(answer[match[2]:match[3]])]
		if !known {
			continue
		}
		end := len(answer)
		if index+1 < len(matches) {
			end = matches[index+1][0]
		}
		task := strings.TrimSpace(strings.TrimLeft(answer[match[3]:end], "*_ \t:,"))
		if known := slices.IndexFunc(tasks, func(other handoff) bool { return other.target.ID == target.ID }); known >= 0 {
			tasks[known].task += "\n\n" + task
			continue
		}
		tasks = append(tasks, handoff{target: target, task: task})
	}
	return tasks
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
	return "# Your team\n\n" + text.String() +
		"\nTo hand over a task, end your answer with a line that starts with the mention, like \"@name do this\". " +
		"The colleague works in another conversation and sees nothing of this one, so write everything needed. The result comes back here, and then you go on with the work. " +
		"Only hand over tasks that fit the other agent's role and that the user asked for. When the work is finished, do not mention anyone."
}
