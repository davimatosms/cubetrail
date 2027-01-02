package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/davimatosms/cubetrail/internal/community"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/skills"
)

func (s *Server) exportAgent(w http.ResponseWriter, r *http.Request) error {
	file, slug, err := s.buildAgentFile(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	content, err := json.MarshalIndent(file, "", "  ")
	if err != nil {
		return fmt.Errorf("export agent: %w", err)
	}
	if len(content) > maxBodyBytes {
		return badRequest("the skills of this agent are too large for one file. Turn some of them off for it")
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", slug+".cubetrail.json"))
	_, err = w.Write(content)
	return err
}

func (s *Server) buildAgentFile(ctx context.Context, id string) (file community.File, slug string, err error) {
	agent, err := s.store.Agent(ctx, id)
	if err != nil {
		return file, "", err
	}
	instructions, err := s.identities.Read(agent.Slug, memory.SoulFile)
	if err != nil {
		return file, "", err
	}
	usable, err := s.skills.For(ctx, agent.ID, "") // The ones of a project stay with the project.
	if err != nil {
		return file, "", err
	}
	return community.NewFile(community.File{
		Name: agent.Name, Role: agent.Role, Color: agent.Color, Accessory: agent.Accessory, Look: agent.Look, MaxSteps: agent.MaxSteps, Instructions: instructions,
		Skills: mapSlice(usable, func(skill skills.Skill) community.Skill {
			return community.Skill{Name: skill.Name, Description: skill.Description, Steps: skill.Steps}
		}),
	}), agent.Slug, nil
}

// importAgent creates the agent with the permissions of any new one. A skill that the user
// already has is kept as it is.
func (s *Server) importAgent(w http.ResponseWriter, r *http.Request) error {
	var file community.File
	if err := readJSON(w, r, &file); err != nil {
		return err
	}
	if !file.IsReadable() {
		return badRequest("this is not an agent file that this version of CubeTrail can read")
	}
	team, err := s.store.Agents(r.Context())
	if err != nil {
		return err
	}
	agent, err := domain.NewAgent(domain.Agent{Name: freeName(file.Name, team), Role: file.Role, Color: file.Color, Accessory: file.Accessory, Look: file.Look, MaxSteps: file.MaxSteps}, time.Now().UTC())
	if err != nil {
		return err
	}
	existing, err := s.allSkills(r.Context())
	if err != nil {
		return err
	}
	var added []skills.Skill
	for _, entry := range file.Skills {
		skill := skills.Skill{Name: entry.Name, Description: entry.Description, Steps: entry.Steps}
		if err := skill.Validate(); err != nil {
			return err
		}
		if !slices.ContainsFunc(slices.Concat(existing, added), func(other skills.Skill) bool { return other.Name == skill.Name }) {
			added = append(added, skill)
		}
	}
	if err := s.addImported(r.Context(), agent, team, file.Instructions, added); err != nil {
		return err
	}
	writeJSON(w, http.StatusCreated, newAgentResponse(agent))
	return nil
}

// freeName turns "Coder" into "Coder 2" when the team already has a Coder.
func freeName(name string, team []domain.Agent) string {
	free := name
	for number := 2; slices.ContainsFunc(team, func(agent domain.Agent) bool { return agent.Slug == domain.Slugify(free) }); number++ {
		free = fmt.Sprintf("%s %d", name, number)
	}
	return free
}

// addImported leaves nothing behind when a step fails.
func (s *Server) addImported(ctx context.Context, agent domain.Agent, team []domain.Agent, instructions string, added []skills.Skill) (err error) {
	if err := s.store.CreateAgent(ctx, agent); err != nil {
		return err
	}
	var undo []func(context.Context) error
	undo = append(undo, func(ctx context.Context) error {
		return errors.Join(s.identities.Remove(agent.Slug), s.store.DeleteAgent(ctx, agent.ID))
	})
	defer func() {
		if err == nil {
			return
		}
		for _, step := range undo {
			err = errors.Join(err, step(context.WithoutCancel(ctx)))
		}
	}()
	if err := s.identities.Write(agent.Slug, memory.SoulFile, instructions); err != nil {
		return err
	}
	others := mapSlice(team, func(other domain.Agent) string { return other.ID })
	for _, skill := range added {
		// Turned off for the others first, so that they never see a skill that came for this agent.
		if err := s.store.DisableSkill(ctx, skill.Name, others); err != nil {
			return err
		}
		undo = append(undo, func(ctx context.Context) error { return s.store.DisableSkill(ctx, skill.Name, nil) })
		if err := s.skills.Create(skill); err != nil {
			return err
		}
		undo = append(undo, func(ctx context.Context) error { return s.skills.Delete(ctx, skill.Name) })
	}
	return nil
}
