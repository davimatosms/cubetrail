package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// useSkill gives an agent the steps of a skill, which the prompt only names.
type useSkill struct{ available []skills.Skill }

// skillTools leaves out the reading for an agent without skills.
func (r *Runner) skillTools(ctx context.Context, scope tools.Scope) ([]tools.Tool, error) {
	available, err := r.Skills.For(ctx, scope.Agent.ID, scope.Dir)
	if err != nil {
		return nil, err
	}
	own := []tools.Tool{saveSkill{r.Skills}}
	if len(available) > 0 {
		own = append(own, useSkill{available})
	}
	return own, nil
}

// Spec implements tools.Tool.
func (useSkill) Spec() tools.Spec {
	return tools.Spec{
		Name: "skill_use", Summary: "Reads the steps of a skill from your list", Core: true,
		Schema: json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`),
	}
}

// Prepare implements tools.Tool.
func (t useSkill) Prepare(_ context.Context, _ tools.Scope, raw json.RawMessage) (tools.Call, error) {
	var arguments struct{ Name string }
	if err := json.Unmarshal(raw, &arguments); err != nil {
		return tools.Call{}, fmt.Errorf("invalid arguments: %w", err)
	}
	for _, skill := range t.available {
		if skill.Name != strings.TrimSpace(arguments.Name) {
			continue
		}
		return tools.Call{Title: "Use the skill " + skill.Name, Risk: tools.RiskNone, Run: func(context.Context) (string, error) {
			if skill.Origin == "" {
				return skill.Steps, nil
			}
			return fmt.Sprintf("Files it mentions are in %s/%s, from the root of the repository.\n\n%s", skill.Origin, skill.Name, skill.Steps), nil
		}}, nil
	}
	return tools.Call{}, fmt.Errorf("there is no skill named %q", arguments.Name)
}
