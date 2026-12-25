// Package hooks runs the programs of the user around the actions of the agents.
package hooks

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const (
	// ProjectFile is where a project keeps its hooks.
	ProjectFile = ".cubetrail/hooks.json"

	timeout        = time.Minute
	maxProjectFile = 64 << 10
)

// Status says whether the hooks of a project run.
type Status string

const (
	StatusNone      Status = "none"
	StatusUntrusted Status = "untrusted" // They do not run.
	StatusTrusted   Status = "trusted"
	StatusChanged   Status = "changed" // The user trusted another content, so nothing runs until they look.
)

// Project is what the hooks file of a project has.
type Project struct {
	Status Status
	Digest string
	Hooks  []domain.Hook
	Error  string // Why the file cannot be used.
}

// Store keeps the hooks of the user and what they trust.
type Store interface {
	Settings(ctx context.Context) (domain.Settings, error)
	Hooks(ctx context.Context) ([]domain.Hook, error)
	TrustedHooks(ctx context.Context, projectDir string) (string, error)
}

// Shell runs a command and returns what it wrote. An exit code other than zero is an error.
type Shell interface {
	// RunFree has the access of the user, and starts in the home folder.
	RunFree(ctx context.Context, command string, input io.Reader, timeout time.Duration) (string, error)
	// RunConfined reaches no more than a protected command of an agent.
	RunConfined(ctx context.Context, dir, command string, input io.Reader, timeout time.Duration) (string, error)
}

// Runner finds and runs the hooks.
type Runner struct {
	Store Store
	Shell Shell
}

// Event is what a hook receives as JSON in its input.
type Event struct {
	Moment    domain.HookMoment    `json:"moment"`
	Agent     string               `json:"agent"`
	Tool      string               `json:"tool"`
	Title     string               `json:"title"`
	Arguments json.RawMessage      `json:"arguments"`
	Dir       string               `json:"dir"`
	Outcome   domain.ActionOutcome `json:"outcome,omitempty"`
}

// FailedError is a hook that ended with an error. Before an action, it blocks the action.
type FailedError struct {
	Command string
	Output  string
	Err     error
}

func (e *FailedError) Error() string {
	return fmt.Sprintf("the hook %q failed: %v\n%s", e.Command, e.Err, e.Output)
}

func (e *FailedError) Unwrap() error { return e.Err }

// ErrChanged stops the actions, so that an agent cannot turn off a hook by editing the file.
var ErrChanged = errors.New("the hooks of the project changed. The user must review them in Settings before any action")

// Run runs the hooks of the event in order, first the ones of the user, and stops at the first failure.
func (r *Runner) Run(ctx context.Context, event Event) error {
	own, err := r.Store.Hooks(ctx)
	if err != nil {
		return err
	}
	settings, err := r.Store.Settings(ctx)
	if err != nil {
		return err
	}
	project, err := r.Project(ctx, settings.ProjectDir)
	if err != nil {
		return err
	}
	if project.Status == StatusChanged && event.Moment == domain.HookBefore {
		return ErrChanged
	}
	input, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("describe the action to the hooks: %w", err)
	}
	for _, hook := range own {
		if hook.Covers(event.Moment, event.Tool) {
			output, err := r.Shell.RunFree(ctx, hook.Command, bytes.NewReader(input), timeout)
			if err != nil {
				return &FailedError{hook.Command, output, err}
			}
		}
	}
	if project.Status != StatusTrusted {
		return nil
	}
	for _, hook := range project.Hooks {
		if hook.Covers(event.Moment, event.Tool) {
			output, err := r.Shell.RunConfined(ctx, settings.ProjectDir, hook.Command, bytes.NewReader(input), timeout)
			if err != nil {
				return &FailedError{hook.Command, output, err}
			}
		}
	}
	return nil
}

// Project reads the hooks of a project and compares them with what the user trusts.
func (r *Runner) Project(ctx context.Context, dir string) (Project, error) {
	if dir == "" {
		return Project{Status: StatusNone}, nil
	}
	trusted, err := r.Store.TrustedHooks(ctx, dir)
	if err != nil {
		return Project{}, err
	}
	content, err := readProjectFile(dir)
	if errors.Is(err, fs.ErrNotExist) {
		if trusted != "" {
			return Project{Status: StatusChanged, Error: "the file was removed"}, nil
		}
		return Project{Status: StatusNone}, nil
	}
	project := Project{Status: StatusUntrusted}
	if err == nil {
		sum := sha256.Sum256(content)
		project.Digest = hex.EncodeToString(sum[:])
		project.Hooks, err = parse(content)
	}
	if err != nil {
		project.Error, project.Digest, project.Hooks = err.Error(), "", nil
	}
	if trusted != "" {
		project.Status = StatusChanged
		if project.Digest == trusted {
			project.Status = StatusTrusted
		}
	}
	return project, nil
}

func readProjectFile(dir string) ([]byte, error) {
	files, err := workspace.OpenFiles(dir)
	if err != nil {
		return nil, err
	}
	defer files.Close()
	info, err := files.Stat(ProjectFile)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxProjectFile {
		return nil, errors.New("the file must be a regular file of up to 64 KB")
	}
	return files.ReadFile(ProjectFile)
}

func parse(content []byte) ([]domain.Hook, error) {
	var file struct {
		Hooks []struct {
			Moment  domain.HookMoment `json:"moment"`
			Tool    string            `json:"tool"`
			Command string            `json:"command"`
		} `json:"hooks"`
	}
	decoder := json.NewDecoder(bytes.NewReader(content))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&file); err != nil {
		return nil, fmt.Errorf("the file is not valid: %w", err)
	}
	var hooks []domain.Hook
	for index, entry := range file.Hooks {
		hook, err := domain.NewHook(entry.Moment, entry.Tool, entry.Command, time.Time{})
		if err != nil {
			return nil, fmt.Errorf("hook %d: %w", index+1, err)
		}
		hooks = append(hooks, hook)
	}
	return hooks, nil
}
