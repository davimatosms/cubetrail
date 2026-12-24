package api

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strings"
	"sync"

	"github.com/davimatosms/cubetrail/internal/desktop"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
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
	s.handle("POST /api/onboarding/complete", s.completeOnboarding)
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

// readyProviders returns the providers that can answer now, the free one first. A provider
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
	}{{models.ProviderOllama, local}, {models.ProviderClaudeCode, claude}, {models.ProviderChatGPT, chatGPT}} {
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
// because without a choice the agents use the first model of Ollama.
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
	switch {
	case isReady(models.ProviderOllama):
		return domain.ModelChoice{}, true
	case isReady(models.ProviderClaudeCode):
		return domain.ModelChoice{Provider: models.ProviderClaudeCode, Model: "default"}, true
	default:
		return domain.ModelChoice{}, false
	}
}

// completeOnboarding records the end of the first use, unless something is missing.
func (s *Server) completeOnboarding(w http.ResponseWriter, r *http.Request) error {
	ready, err := s.readyProviders(r.Context())
	if err != nil {
		return err
	}
	settings, err := s.store.UpdateSettings(r.Context(), func(settings *domain.Settings) error {
		_, err := workspace.ResolveProject(settings.ProjectDir, s.dataDir)
		if missing := onboardingGaps(*settings, err == nil, ready); len(missing) > 0 {
			return &apiError{Status: http.StatusConflict, Code: "onboarding_incomplete", Message: "still missing: " + strings.Join(missing, ", ")}
		}
		settings.ComplexModel, _ = firstModel(*settings, ready)
		settings.OnboardingDone = true
		return nil
	})
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, settings)
	return nil
}
