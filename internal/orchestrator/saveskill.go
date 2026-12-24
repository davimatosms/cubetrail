package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/skills"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// skillDraft is what the user reviews before it is saved.
type skillDraft struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Steps       string `json:"steps"`
}

// saveSkill turns what an agent just did into a skill of the user.
type saveSkill struct{ library *skills.Library }

// Spec implements tools.Tool.
func (saveSkill) Spec() tools.Spec {
	return tools.Spec{
		Name:        "skill_save",
		Summary:     "Saves a way of working as a skill, when the user asks",
		Description: "Saves a way of working as a skill, when the user asks. The user reviews the draft first. The name of an existing skill replaces it",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"name":{"type":"string","description":"Lowercase words with hyphens, such as release-notes"},
			"description":{"type":"string","description":"One sentence that tells what it does and when to use it"},
			"steps":{"type":"string","description":"Markdown with general steps, the commands that worked and how to check the result. Never passwords or keys"}},"required":["name","description","steps"]}`),
	}
}

// Prepare implements tools.Tool.
func (t saveSkill) Prepare(ctx context.Context, scope tools.Scope, raw json.RawMessage) (tools.Call, error) {
	var draft skillDraft
	if err := json.Unmarshal(raw, &draft); err != nil {
		return tools.Call{}, fmt.Errorf("invalid arguments: %w", err)
	}
	skill := skills.Skill{Name: draft.Name, Description: draft.Description, Steps: draft.Steps}
	if err := skill.Validate(); err != nil {
		return tools.Call{}, err
	}
	existing, err := t.library.All(ctx, scope.Dir)
	if err != nil {
		return tools.Call{}, err
	}
	title := "Save the skill " + skill.Name
	for _, other := range existing {
		switch {
		case other.Name != skill.Name:
		case other.Origin != "":
			return tools.Call{}, fmt.Errorf("the project already has a skill named %q, use another name", skill.Name)
		default:
			title = "Replace the skill " + skill.Name
		}
	}
	return tools.Call{Title: title, Risk: tools.RiskAlwaysAsk, Details: map[string]skillDraft{"skill": draft}, Run: func(context.Context) (string, error) {
		err := t.library.Create(skill)
		if errors.Is(err, domain.ErrConflict) {
			err = t.library.Update(skill)
		}
		if err != nil {
			return "", err
		}
		return "Saved. The user can change it in Plugins, Skills.", nil
	}}, nil
}
