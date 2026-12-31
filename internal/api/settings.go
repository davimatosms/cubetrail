package api

import (
	"net/http"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

// settingsRequest changes only the fields that are present.
type settingsRequest struct {
	ProjectDir      *string                      `json:"project_dir"`
	SimpleModel     *domain.ModelChoice          `json:"simple_model"`
	ComplexModel    *domain.ModelChoice          `json:"complex_model"`
	ReviewerModel   *domain.ModelChoice          `json:"reviewer_model"`
	MaxSteps        *int                         `json:"max_steps"`
	TurnTokenBudget *int                         `json:"turn_token_budget"`
	ToolOutputLimit *int                         `json:"tool_output_limit"`
	Notifications   *domain.NotificationSettings `json:"notifications"`
	Animations      *bool                        `json:"animations"`
	Island          *bool                        `json:"island"`
	ShortcutOn      *bool                        `json:"shortcut_on"`
	Shortcut        *string                      `json:"shortcut"`
}

func (s *Server) registerSettingsRoutes() {
	s.handle("GET /api/settings", s.getSettings)
	s.handle("PATCH /api/settings", s.updateSettings)
}

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) error {
	settings, err := s.store.Settings(r.Context())
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, settings)
	return nil
}

func (s *Server) updateSettings(w http.ResponseWriter, r *http.Request) error {
	var request settingsRequest
	if err := readJSON(w, r, &request); err != nil {
		return err
	}
	if request.ProjectDir != nil {
		resolved, err := workspace.ResolveProject(*request.ProjectDir, s.dataDir)
		if err != nil {
			return err
		}
		request.ProjectDir = &resolved
	}
	settings, err := s.store.UpdateSettings(r.Context(), func(settings *domain.Settings) error {
		setIfPresent(&settings.ProjectDir, request.ProjectDir)
		setIfPresent(&settings.SimpleModel, request.SimpleModel)
		setIfPresent(&settings.ComplexModel, request.ComplexModel)
		setIfPresent(&settings.ReviewerModel, request.ReviewerModel)
		setIfPresent(&settings.MaxSteps, request.MaxSteps)
		setIfPresent(&settings.TurnTokenBudget, request.TurnTokenBudget)
		setIfPresent(&settings.ToolOutputLimit, request.ToolOutputLimit)
		setIfPresent(&settings.Notifications, request.Notifications)
		setIfPresent(&settings.Animations, request.Animations)
		setIfPresent(&settings.Island, request.Island)
		setIfPresent(&settings.ShortcutOn, request.ShortcutOn)
		setIfPresent(&settings.Shortcut, request.Shortcut)
		return settings.Validate()
	})
	if err != nil {
		return err
	}
	// The Mac app shows the interface in two windows.
	s.hub.Publish(events.Event{Type: events.SettingsUpdated, Payload: struct{}{}})
	writeJSON(w, http.StatusOK, settings)
	return nil
}
