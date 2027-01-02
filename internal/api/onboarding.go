package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/desktop"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

// What the first use may still need.
const (
	missingProject = "project" // No folder was chosen, or it is gone.
	missingAI      = "ai"      // No provider is ready.
	missingModel   = "model"   // A provider is ready, but the user has to choose a model of it.
)

type projectResponse struct {
	Dir    string `json:"dir"`
	Valid  bool   `json:"valid"`
	Reason string `json:"reason,omitempty"` // Why the folder is not valid.
	Git    bool   `json:"git"`
	Branch string `json:"branch,omitempty"`
	// RulesFiles are the ones agents follow, such as AGENTS.md.
	RulesFiles []string `json:"rules_files,omitempty"`
}

func (s *Server) registerOnboardingRoutes() {
	s.handle("GET /api/onboarding", s.getOnboarding)
	s.handle("POST /api/onboarding/project", s.inspectProject)
	s.handle("POST /api/onboarding/choose-folder", s.chooseFolder)
	s.handle("POST /api/onboarding/complete", s.changesTeam(s.completeOnboarding))
}

// getOnboarding says what is still missing. The details of each provider are in its own route.
func (s *Server) getOnboarding(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	project, err := s.describeProject(r.Context(), settings.ProjectDir)
	if err != nil {
		return err
	}
	ready, err := s.readyProviders(r.Context())
	if err != nil {
		return err
	}
	missing := onboardingGaps(settings, project.Valid, ready)
	writeJSON(w, http.StatusOK, map[string]any{"done": settings.OnboardingDone, "project": project, "ready_providers": ready, "missing": missing})
	return nil
}

// inspectProject checks a folder without choosing it.
func (s *Server) inspectProject(w http.ResponseWriter, r *http.Request) error {
	var request struct {
		Dir string `json:"dir"`
	}
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	project, err := s.describeProject(r.Context(), request.Dir)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, project)
	return nil
}

// chooseFolder opens the chooser of the system, because a browser never tells the path of a
// folder. The project is empty when the user gives up.
func (s *Server) chooseFolder(w http.ResponseWriter, r *http.Request) error {
	if !s.choosingFolder.TryLock() {
		return &apiError{Status: http.StatusConflict, Code: "conflict", Message: "the folder picker is already open"}
	}
	defer s.choosingFolder.Unlock()
	dir, err := desktop.ChooseFolder(r.Context())
	if errors.Is(err, desktop.ErrNoFolderChooser) {
		return &apiError{Status: http.StatusConflict, Code: "conflict", Message: err.Error()}
	}
	if err != nil {
		return err
	}
	project, err := s.describeProject(r.Context(), dir)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, project)
	return nil
}

func (s *Server) describeProject(ctx context.Context, dir string) (projectResponse, error) {
	if dir == "" {
		return projectResponse{}, nil
	}
	resolved, err := workspace.ResolveProject(dir, s.dataDir)
	var refusal *domain.ValidationError
	if errors.As(err, &refusal) {
		return projectResponse{Dir: dir, Reason: refusal.Message}, nil
	}
	if err != nil {
		return projectResponse{}, err
	}
	project := projectResponse{Dir: resolved, Valid: true}
	// Asking git also finds a project that is a folder inside a repository.
	if inside, err := git.Run(ctx, resolved, "rev-parse", "--is-inside-work-tree"); err == nil && strings.TrimSpace(inside) == "true" {
		project.Git = true
		project.Branch, _ = git.CurrentBranch(ctx, resolved) // Empty outside of a branch.
	}
	rules, err := workspace.ProjectRules(ctx, resolved)
	if err != nil {
		return projectResponse{}, err
	}
	for _, file := range rules {
		project.RulesFiles = append(project.RulesFiles, file.Name)
	}
	return project, nil
}

// readyProviders returns the providers that can answer now, in the order the agents prefer them. A provider
// that cannot be checked is not ready, which is what the user needs to know here.
func (s *Server) readyProviders(ctx context.Context) ([]string, error) {
	var local, claude, chatGPT bool
	var checks sync.WaitGroup
	checks.Go(func() {
		installed, err := s.ollama.Models(ctx)
		local = err == nil && len(installed) > 0
	})
	checks.Go(func() {
		status, err := s.claudeCode.Status(ctx)
		claude = err == nil && status.SignedIn
	})
	checks.Go(func() {
		status, err := s.chatGPT.Status()
		chatGPT = err == nil && status.SignedIn && status.PlanAllowed
	})
	checks.Wait()
	ready := []string{}
	for _, provider := range []struct {
		id    string
		ready bool
	}{{models.ProviderClaudeCode, claude}, {models.ProviderChatGPT, chatGPT}, {models.ProviderOllama, local}} {
		if provider.ready {
			ready = append(ready, provider.id)
		}
	}
	withKey, err := s.models.KeyProviders()
	if err != nil {
		return nil, err
	}
	for _, provider := range withKey {
		if provider.Connected {
			ready = append(ready, provider.ID)
		}
	}
	return ready, nil
}

// onboardingGaps lists what prevents the first conversation.
func onboardingGaps(settings domain.Settings, validProject bool, ready []string) []string {
	missing := []string{}
	if !validProject {
		missing = append(missing, missingProject)
	}
	if len(ready) == 0 {
		return append(missing, missingAI)
	}
	if _, found := firstModel(settings, ready); !found {
		missing = append(missing, missingModel)
	}
	return missing
}

// firstModel returns the choice that lets agents answer. It is zero when none is needed,
// because without a choice the agents use a connected account or Ollama.
func firstModel(settings domain.Settings, ready []string) (choice domain.ModelChoice, found bool) {
	isReady := func(provider string) bool { return slices.Contains(ready, provider) }
	if !settings.ComplexModel.IsZero() || !settings.SimpleModel.IsZero() {
		for _, chosen := range []domain.ModelChoice{settings.ComplexModel, settings.SimpleModel} {
			if !chosen.IsZero() && !isReady(chosen.Provider) {
				return domain.ModelChoice{}, false
			}
		}
		return settings.ComplexModel, true
	}
	return domain.ModelChoice{}, isReady(models.ProviderClaudeCode) || isReady(models.ProviderChatGPT) || isReady(models.ProviderOllama)
}

type completeOnboardingRequest struct {
	Templates []string `json:"templates"` // The chosen team. The first conversation is with the first one.
}

type completeOnboardingResponse struct {
	domain.Settings
	AgentIDs []string `json:"agent_ids"`
}

// completeOnboarding creates the chosen team and ends the first use, or changes nothing if something is still missing.
func (s *Server) completeOnboarding(w http.ResponseWriter, r *http.Request) error {
	var request completeOnboardingRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	team, err := chosenTemplates(request.Templates)
	if err != nil {
		return err
	}
	ready, err := s.readyProviders(r.Context())
	if err != nil {
		return err
	}
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	if err := s.checkOnboarding(settings, ready); err != nil {
		return err
	}
	ids := make([]string, 0, len(team))
	for _, template := range team {
		id, err := s.ensureAgent(r.Context(), template, settings.MaxSteps)
		if err != nil {
			return err
		}
		ids = append(ids, id)
	}
	settings, err = s.store.UpdateSettings(r.Context(), func(settings *domain.Settings) error {
		if err := s.checkOnboarding(*settings, ready); err != nil {
			return err
		}
		settings.ComplexModel, _ = firstModel(*settings, ready)
		settings.OnboardingDone = true
		return nil
	})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, completeOnboardingResponse{Settings: settings, AgentIDs: ids})
	return nil
}

func (s *Server) checkOnboarding(settings domain.Settings, ready []string) error {
	_, err := workspace.ResolveProject(settings.ProjectDir, s.dataDir)
	if missing := onboardingGaps(settings, err == nil, ready); len(missing) > 0 {
		return &apiError{Status: http.StatusConflict, Code: "onboarding_incomplete", Message: "still missing: " + strings.Join(missing, ", ")}
	}
	return nil
}

func chosenTemplates(ids []string) ([]memory.AgentTemplate, error) {
	templates, err := memory.AgentTemplates()
	if err != nil {
		return nil, err
	}
	chosen := slices.DeleteFunc(templates, func(template memory.AgentTemplate) bool { return !slices.Contains(ids, template.ID) })
	if len(chosen) == 0 || len(chosen) != len(ids) {
		return nil, badRequest("choose at least one agent, each one once, from the templates")
	}
	return chosen, nil
}

// ensureAgent finds the agent that an attempt before this one created, or creates it.
func (s *Server) ensureAgent(ctx context.Context, template memory.AgentTemplate, maxSteps int) (string, error) {
	agents, err := s.store.Agents(ctx)
	if err != nil {
		return "", err
	}
	agent, err := domain.NewAgent(domain.Agent{Name: template.Name, Role: template.Role, Color: template.Color, Accessory: template.Accessory, MaxSteps: maxSteps}, time.Now().UTC())
	if err != nil {
		return "", err
	}
	if i := slices.IndexFunc(agents, func(existing domain.Agent) bool { return existing.Slug == agent.Slug }); i >= 0 {
		return agents[i].ID, nil
	}
	// The instructions come first: an agent that exists always has them.
	if err := s.identities.Write(agent.Slug, memory.SoulFile, template.Instructions); err != nil {
		return "", err
	}
	return agent.ID, s.store.CreateAgent(ctx, agent)
}
