package domain

// ModelChoice names a model of a provider. The zero value means "not chosen".
type ModelChoice struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// IsZero reports whether no model was chosen.
func (c ModelChoice) IsZero() bool { return c == ModelChoice{} }

// NotificationSettings says which events notify the user.
type NotificationSettings struct {
	NeedsApproval bool `json:"needs_approval"`
	Failure       bool `json:"failure"`
	ScheduleDone  bool `json:"schedule_done"`
}

// Settings are the preferences the user changes in the app.
type Settings struct {
	// ProjectDir is the folder where agents work. Empty until the user chooses one.
	ProjectDir string `json:"project_dir"`
	// SimpleModel and ComplexModel serve the agents that have no model of their own.
	SimpleModel  ModelChoice `json:"simple_model"`
	ComplexModel ModelChoice `json:"complex_model"`
	// ReviewerModel checks the risky actions before they run. Zero turns the reviewer off.
	ReviewerModel ModelChoice `json:"reviewer_model"`
	// PhoneHost is the private address that paired phones use. Empty turns the access off.
	PhoneHost string `json:"phone_host"`
	// RelayAddress is the server that takes encrypted messages to the phones paired by QR code. Empty turns it off.
	RelayAddress    string               `json:"relay_address"`
	MaxSteps        int                  `json:"max_steps"`         // For new agents.
	TurnTokenBudget int                  `json:"turn_token_budget"` // Shared by the agents of one turn.
	ToolOutputLimit int                  `json:"tool_output_limit"` // In characters.
	Notifications   NotificationSettings `json:"notifications"`
	Animations      bool                 `json:"animations"`
	Island          bool                 `json:"island"` // Agents at work around the camera of the Mac.
	OnboardingDone  bool                 `json:"onboarding_done"`
}

// DefaultSettings returns the preferences of a new installation.
func DefaultSettings() Settings {
	return Settings{
		MaxSteps:        DefaultMaxSteps,
		TurnTokenBudget: 200_000,
		ToolOutputLimit: 4_000,
		Notifications:   NotificationSettings{NeedsApproval: true, Failure: true, ScheduleDone: true},
		Animations:      true,
		Island:          true,
	}
}

func isTokenBudget(tokens int) bool { return tokens >= 1_000 && tokens <= 10_000_000 }

// Validate checks the limits. The project folder is checked by the workspace package.
func (s Settings) Validate() error {
	switch {
	case s.MaxSteps < 1 || s.MaxSteps > maxStepsLimit:
		return invalid("max_steps", "the step limit goes from 1 to 100")
	case !isTokenBudget(s.TurnTokenBudget):
		return invalid("turn_token_budget", "the token limit goes from 1,000 to 10,000,000")
	case s.ToolOutputLimit < 500 || s.ToolOutputLimit > 100_000:
		return invalid("tool_output_limit", "the tool output goes from 500 to 100,000 characters")
	case (s.SimpleModel.Provider == "") != (s.SimpleModel.Model == ""):
		return invalid("simple_model", "enter the provider and the model together")
	case (s.ComplexModel.Provider == "") != (s.ComplexModel.Model == ""):
		return invalid("complex_model", "enter the provider and the model together")
	case (s.ReviewerModel.Provider == "") != (s.ReviewerModel.Model == ""):
		return invalid("reviewer_model", "enter the provider and the model together")
	}
	return nil
}
