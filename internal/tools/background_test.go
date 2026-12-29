//go:build !windows

package tools

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func newBackground(t *testing.T) (RunCommand, *BackgroundCommands) {
	t.Helper()
	commands := NewBackgroundCommands(func(string) {})
	t.Cleanup(commands.Close)
	tool := protectedCommand(t)
	tool.Background = commands
	return tool, commands
}

func TestBackgroundCommandRunsIsReadAndStops(t *testing.T) {
	tool, commands := newBackground(t)
	scope := newProject(t, nil)
	scope.ThreadID = "a"
	got, err := use(t, tool, scope, args{"command": "echo ready; sleep 60 & echo $! > pid; wait", "background": true})
	if err != nil || !strings.Contains(got, "running") || !strings.Contains(got, "ready") {
		t.Fatalf("got %q, %v", got, err)
	}
	if !strings.Contains(got, "You will not be called") {
		t.Errorf("an agent that nobody calls back was not told: %q", got)
	}
	child := waitForChild(t, scope)
	id := commands.List("a")[0].ID

	other := scope
	other.ThreadID = "b"
	if _, err := use(t, ReadBackground{commands}, other, args{"id": id}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("another conversation read the command: %v", err)
	}
	if got, err := use(t, StopBackground{commands}, scope, args{"id": id}); err != nil || !strings.Contains(got, "ended with code -1") {
		t.Fatalf("got %q, %v", got, err)
	}
	requireDead(t, child)
	if got, err := use(t, ReadBackground{commands}, scope, args{"id": id}); err != nil || !strings.Contains(got, "ready") {
		t.Fatalf("the output was lost: %q, %v", got, err)
	}
}

func TestBackgroundCommandsEndWithTheirOwner(t *testing.T) {
	for name, end := range map[string]func(*BackgroundCommands){
		"thread":  func(commands *BackgroundCommands) { commands.StopThread("a") },
		"program": (*BackgroundCommands).Close,
	} {
		t.Run(name, func(t *testing.T) {
			tool, commands := newBackground(t)
			scope := newProject(t, nil)
			scope.ThreadID = "a"
			if _, err := use(t, tool, scope, args{"command": "sleep 60 & echo $! > pid; wait", "background": true}); err != nil {
				t.Fatal(err)
			}
			child := waitForChild(t, scope)
			end(commands)
			requireDead(t, child)
		})
	}
}

func TestBackgroundCommandsHaveALimitAndReportFailures(t *testing.T) {
	tool, commands := newBackground(t)
	scope := newProject(t, nil)
	scope.ThreadID = "a"
	if got, err := use(t, tool, scope, args{"command": "echo broken; exit 3", "background": true}); err != nil || !strings.Contains(got, "ended with code 3") {
		t.Fatalf("got %q, %v", got, err)
	}
	for range maxBackgroundPerThread {
		if _, err := commands.start(scope, "sleep", nil, "/bin/sleep", "60"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := commands.start(scope, "sleep", nil, "/bin/sleep", "60"); err == nil || !strings.Contains(err.Error(), "already has") {
		t.Fatalf("got %v", err)
	}
}

func TestBackgroundCommandStaysInTheSandbox(t *testing.T) {
	requireDarwin(t)
	tool, _ := newBackground(t)
	scope := newProject(t, nil)
	scope.ThreadID = "a"
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(home, "cubetrail-background-test")
	t.Cleanup(func() { _ = os.Remove(outside) })
	got, err := use(t, tool, scope, args{"command": "touch '" + outside + "'", "background": true})
	if err != nil || !strings.Contains(got, "not permitted") {
		t.Fatalf("got %q, %v", got, err)
	}
}
