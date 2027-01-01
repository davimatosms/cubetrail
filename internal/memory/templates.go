package memory

import (
	"context"
	"fmt"
	"strings"
)

// AgentTemplate is a ready starting point for a new agent. The user can change all of it.
type AgentTemplate struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Role string `json:"role"`
	// Group is the heading the template appears under.
	Group        string `json:"group"`
	Color        string `json:"color"`
	Accessory    string `json:"accessory"`
	Instructions string `json:"instructions"`
}

// AgentTemplates returns the templates that ship with CubeTrail.
func AgentTemplates() ([]AgentTemplate, error) {
	const development, everyday = "Development", "Research and everyday"
	templates := []AgentTemplate{
		{ID: "architect", Name: "Architect", Role: "Plans the solution and splits the work", Group: development, Color: "violet", Accessory: "beret"},
		{ID: "coder", Name: "Coder", Role: "Writes and changes the code", Group: development, Color: "blue", Accessory: "headphones"},
		{ID: "reviewer", Name: "Reviewer", Role: "Looks for mistakes before you approve", Group: development, Color: "teal", Accessory: "glasses"},
		{ID: "devops", Name: "DevOps", Role: "Runs tests, builds and releases", Group: development, Color: "pink", Accessory: "hardhat"},
		{ID: "researcher", Name: "Researcher", Role: "Reads, compares and cites sources", Group: everyday, Color: "lime", Accessory: "gradcap"},
		{ID: "marketing", Name: "Marketing", Role: "Plans campaigns and writes posts", Group: everyday, Color: "red", Accessory: "megaphone"},
		{ID: "analyst", Name: "Data analyst", Role: "Explains the numbers in your data", Group: everyday, Color: "blue", Accessory: "visor"},
		{ID: "personal", Name: "Personal agent", Role: "Helps with your day: notes, plans and questions", Group: everyday, Color: "ice", Accessory: "bowtie"},
	}
	for i := range templates {
		content, err := defaultSouls.ReadFile("souls/" + templates[i].ID + ".md")
		if err != nil {
			return nil, fmt.Errorf("read agent template: %w", err)
		}
		templates[i].Instructions = strings.TrimSpace(string(content))
	}
	return templates, nil
}

// RemoveUnusedInitialTeam deletes the agents that the first migration creates, because new
// users now create their own. Whoever finished the welcome or has a conversation keeps them.
func (s *Store) RemoveUnusedInitialTeam(ctx context.Context) error {
	settings, err := s.Settings(ctx)
	if err != nil || settings.OnboardingDone {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM agents WHERE id IN ('arquiteto', 'coder', 'revisor', 'devops') AND NOT EXISTS (SELECT 1 FROM threads)`); err != nil {
		return fmt.Errorf("remove unused initial team: %w", err)
	}
	return nil
}
