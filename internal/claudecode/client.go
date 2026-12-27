// Package claudecode runs the official Claude Code program, installed and signed in by the
// user, so that agents can use the user's own plan. CubeTrail never sees the credentials.
//
// Claude Code gets no tools of its own: it only receives ours, through a local MCP server.
// Every file, command and app therefore goes through CubeTrail's permissions and approvals.
package claudecode

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/process"
)

const (
	// InstallPage has the official installer.
	InstallPage = "https://code.claude.com/docs/en/setup"

	statusTimeout = 15 * time.Second
	loginTimeout  = 10 * time.Minute
	exitGrace     = 5 * time.Second
)

// Model is one that the plan can use.
type Model struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	// Versions are the exact ones of a family, the newest first.
	Versions []Model `json:"versions,omitempty"`
}

// Models are the names that Claude Code resolves to the newest version of each family.
//
// shortcut: the program does not list the versions, so a new one only shows up here with an
// update of CubeTrail. The family itself already uses it. Read the list when the program has it.
func Models() []Model {
	return []Model{
		{Name: "default", Label: "Claude, chosen by your plan"},
		family("opus", "Opus", "5.6", "5.5", "5", "4.8"),
		family("sonnet", "Sonnet", "5.6", "5.5", "5", "4.6"),
		family("haiku", "Haiku", "5.5", "4.5"),
	}
}

func family(name, label string, versions ...string) Model {
	model := Model{Name: name, Label: "Claude " + label}
	for _, version := range versions {
		model.Versions = append(model.Versions, Model{Name: "claude-" + name + "-" + strings.ReplaceAll(version, ".", "-"), Label: label + " " + version})
	}
	return model
}

var (
	// ErrNotInstalled means that the program was not found.
	ErrNotInstalled = errors.New("Claude Code is not installed")
	// ErrLoginInProgress means that the browser is already waiting for the user.
	ErrLoginInProgress = errors.New("the Claude Code sign-in is already open in the browser")
	// ErrModelUnavailable means that the plan of the user does not include the chosen model.
	ErrModelUnavailable = errors.New("your Claude plan does not include this model, choose another one next to the send button")
)

// Status says whether agents can use the plan of the user.
type Status struct {
	Installed bool   `json:"installed"`
	SignedIn  bool   `json:"signed_in"`
	Plan      string `json:"plan,omitempty"`
}

// Client starts the program.
type Client struct {
	find func() (string, error)

	mu     sync.Mutex
	closed bool
	cancel context.CancelFunc // Of the login in progress, or nil.
	logins sync.WaitGroup
	usage  Usage
}

// NewClient returns a client for the program installed on this computer.
func NewClient() *Client { return &Client{find: findProgram} }

// findProgram also checks the usual places, because apps started from the Finder do not
// inherit the PATH of the terminal.
func findProgram() (string, error) {
	if path, err := exec.LookPath("claude"); err == nil {
		return path, nil
	}
	places := []string{"/opt/homebrew/bin/claude", "/usr/local/bin/claude"}
	if home, err := os.UserHomeDir(); err == nil {
		places = append(places, filepath.Join(home, ".local", "bin", "claude"), filepath.Join(home, ".claude", "local", "claude"))
	}
	for _, place := range places {
		if _, err := os.Stat(place); err == nil {
			return place, nil
		}
	}
	return "", ErrNotInstalled
}

// Status asks the program itself.
func (c *Client) Status(ctx context.Context) (Status, error) {
	program, err := c.find()
	if errors.Is(err, ErrNotInstalled) {
		return Status{}, nil
	}
	if err != nil {
		return Status{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	output, runErr := newCommand(ctx, program, "auth", "status").Output()
	var reply struct {
		LoggedIn         bool   `json:"loggedIn"`
		SubscriptionType string `json:"subscriptionType"`
	}
	// Being signed out also exits with an error, so the answer matters more than the code.
	if err := json.Unmarshal(output, &reply); err != nil {
		return Status{}, fmt.Errorf("check the Claude Code sign-in: %w", errors.Join(runErr, err))
	}
	return Status{Installed: true, SignedIn: reply.LoggedIn, Plan: reply.SubscriptionType}, nil
}

// DefaultModel returns the model that the plan prefers, or an empty name when signed out.
func (c *Client) DefaultModel(ctx context.Context) (string, error) {
	status, err := c.Status(ctx)
	if err != nil || !status.SignedIn {
		return "", err
	}
	return "default", nil
}

// LightModel returns the model that spends the least of the plan.
func (c *Client) LightModel(context.Context) (string, error) { return "haiku", nil }

// StartLogin opens the official login, which happens entirely between the browser and
// Claude Code. The result shows up in Status.
func (c *Client) StartLogin() error {
	program, err := c.find()
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return errors.New("CubeTrail is closing")
	}
	if c.cancel != nil {
		return ErrLoginInProgress
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginTimeout)
	command := newCommand(ctx, program, "auth", "login")
	if err := command.Start(); err != nil {
		cancel()
		return fmt.Errorf("open the Claude Code sign-in: %w", err)
	}
	c.cancel = cancel
	c.logins.Go(func() {
		_ = command.Wait() // Giving up is not a failure: Status tells the result.
		cancel()
		c.mu.Lock()
		c.cancel = nil
		c.mu.Unlock()
	})
	return nil
}

// Close ends a login left open.
func (c *Client) Close() {
	c.mu.Lock()
	c.closed = true
	if c.cancel != nil {
		c.cancel()
	}
	c.mu.Unlock()
	c.logins.Wait()
}

// newCommand prepares the program so that cancelling also ends its children.
func newCommand(ctx context.Context, program string, args ...string) *exec.Cmd {
	command := exec.CommandContext(ctx, program, args...)
	command.Env = cleanEnvironment(os.Environ())
	process.Group(command)
	command.Cancel = func() error { return process.Terminate(command) }
	command.WaitDelay = exitGrace
	return command
}

// cleanEnvironment removes what would replace the user's plan with a stray API key, or
// make the program believe it runs inside another Claude Code.
func cleanEnvironment(environment []string) []string {
	clean := []string{
		"MCP_TOOL_TIMEOUT=86400000", // One day: the user may take long to approve.
		"ENABLE_TOOL_SEARCH=false",
	}
	for _, entry := range environment {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "ANTHROPIC") || strings.HasPrefix(name, "CLAUDE") || strings.HasPrefix(name, "CUBETRAIL") ||
			name == "MCP_TOOL_TIMEOUT" || name == "ENABLE_TOOL_SEARCH" {
			continue
		}
		clean = append(clean, entry)
	}
	return clean
}
