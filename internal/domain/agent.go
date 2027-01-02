package domain

import (
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

const (
	DefaultMaxSteps = 8
	maxStepsLimit   = 100
	maxNameLength   = 40
	maxRoleLength   = 120
	maxModelLength  = 200
)

// Colors and accessories the interface knows how to draw.
var (
	agentColors      = []string{"violet", "blue", "teal", "pink", "lime", "red", "ice", "classic", "orange", "gold", "mint", "blush"}
	agentAccessories = []string{"none", "beret", "headphones", "glasses", "hardhat", "gradcap", "bowtie", "megaphone", "visor"}
)

// WorkspaceMode says where an agent touches files.
type WorkspaceMode string

const (
	WorkspaceNone     WorkspaceMode = "none"     // No access to project files.
	WorkspaceShared   WorkspaceMode = "shared"   // Works directly in the project folder.
	WorkspaceWorktree WorkspaceMode = "worktree" // Works in its own git worktree.
)

// Action is a kind of operation the user can allow an agent to do.
type Action string

const (
	ActionReadFiles   Action = "read_files"
	ActionWriteFiles  Action = "write_files"
	ActionRunCommands Action = "run_commands"
)

// Policy says whether an action needs the user's approval.
type Policy string

const (
	PolicyAllow Policy = "allow"
	PolicyAsk   Policy = "ask"
)

// Permissions maps each action to its policy.
type Permissions map[Action]Policy

// DefaultPermissions lets a new agent read, and makes it ask before changing anything.
func DefaultPermissions() Permissions {
	return Permissions{ActionReadFiles: PolicyAllow, ActionWriteFiles: PolicyAsk, ActionRunCommands: PolicyAsk}
}

// PolicyFor returns the policy of an action. Unknown actions need approval.
func (p Permissions) PolicyFor(action Action) Policy {
	if p[action] == PolicyAllow {
		return PolicyAllow
	}
	return PolicyAsk
}

// Agent is a specialized assistant the user talks to.
type Agent struct {
	ID string
	// Slug is what the user types after "@" and names the agent's folder.
	// It never changes after creation.
	Slug string
	Name string
	Role string
	// Provider and Model are both empty when the agent uses the default model.
	Provider      string
	Model         string
	WorkspaceMode WorkspaceMode
	MaxSteps      int
	Color         string
	Accessory     string
	Look          *Look // Nil when the agent only has the accessory.
	Permissions   Permissions
	FullAccess    bool // Works without asking, except for what always asks. Only the user turns it on.
	Pinned        bool
	Hidden        bool      // Out of the way in the list. It keeps working.
	SeenAt        time.Time // What the agent said after this is new to the user.
	CreatedAt     time.Time
}

// NewAgent completes the identity of a draft and validates it.
func NewAgent(draft Agent, now time.Time) (Agent, error) {
	draft.ID = NewID()
	draft.CreatedAt = now
	draft.Name = strings.TrimSpace(draft.Name)
	draft.Slug = Slugify(draft.Name)
	draft.Permissions = withMissingPermissions(draft.Permissions)
	if draft.WorkspaceMode == "" {
		draft.WorkspaceMode = WorkspaceShared
	}
	if draft.MaxSteps == 0 {
		draft.MaxSteps = DefaultMaxSteps
	}
	return draft, draft.Validate()
}

// Validate checks every rule an agent must follow before being saved.
func (a Agent) Validate() error {
	switch {
	case strings.TrimSpace(a.Name) == "" || utf8.RuneCountInString(a.Name) > maxNameLength:
		return invalid("name", "enter a name with up to 40 characters")
	case a.Slug == "":
		return invalid("name", "the name needs at least one letter or number")
	case utf8.RuneCountInString(a.Role) > maxRoleLength:
		return invalid("role", "the role can have up to 120 characters")
	case (a.Provider == "") != (a.Model == ""):
		return invalid("model", "enter the provider and the model together")
	case len(a.Model) > maxModelLength:
		return invalid("model", "model name too long")
	case a.MaxSteps < 1 || a.MaxSteps > maxStepsLimit:
		return invalid("max_steps", "the step limit goes from 1 to 100")
	case !slices.Contains([]WorkspaceMode{WorkspaceNone, WorkspaceShared, WorkspaceWorktree}, a.WorkspaceMode):
		return invalid("workspace_mode", "unknown mode")
	case !slices.Contains(agentColors, a.Color):
		return invalid("color", "unknown color")
	case !slices.Contains(agentAccessories, a.Accessory):
		return invalid("accessory", "unknown accessory")
	}
	if a.Look != nil {
		if err := a.Look.validate(); err != nil {
			return err
		}
	}
	return a.Permissions.validate()
}

func (p Permissions) validate() error {
	known := DefaultPermissions()
	for action, policy := range p {
		if _, ok := known[action]; !ok {
			return invalid("permissions", "unknown action: "+string(action))
		}
		if policy != PolicyAllow && policy != PolicyAsk {
			return invalid("permissions", "unknown policy: "+string(policy))
		}
	}
	return nil
}

func withMissingPermissions(chosen Permissions) Permissions {
	complete := DefaultPermissions()
	maps.Copy(complete, chosen)
	return complete
}

// Slugify turns "Revisão de Código" into "revisao-de-codigo".
func Slugify(name string) string {
	var slug strings.Builder
	pendingDash := false
	// NFD splits "ã" into "a" plus an accent mark, and the mark is dropped below.
	for _, char := range norm.NFD.String(strings.ToLower(name)) {
		switch {
		case char >= 'a' && char <= 'z' || char >= '0' && char <= '9':
			if pendingDash && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			pendingDash = false
			slug.WriteRune(char)
		case unicode.Is(unicode.Mn, char):
		default:
			pendingDash = true
		}
	}
	return slug.String()
}
