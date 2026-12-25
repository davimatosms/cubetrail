//go:build !windows

package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestCommandReportsOutputAndExitCode(t *testing.T) {
	scope := newProject(t, map[string]string{"a.txt": ""})
	if got, err := use(t, protectedCommand(t), scope, args{"command": "ls; echo erro >&2"}); err != nil || got != "a.txt\nerro\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	got, err := use(t, protectedCommand(t), scope, args{"command": "echo parcial; exit 3"})
	if err == nil || !strings.Contains(err.Error(), "code 3") || got != "parcial\n" {
		t.Fatalf("got %q, %v", got, err)
	}
	if got, err := use(t, protectedCommand(t), scope, args{"command": "cat"}); err != nil || !strings.Contains(got, "no output") {
		t.Fatalf("command waiting for input: %q, %v", got, err)
	}
}

// waitForChild returns the PID that the command under test wrote to a file.
func waitForChild(t *testing.T, scope Scope) int {
	t.Helper()
	for range 200 {
		content, _ := os.ReadFile(filepath.Join(scope.Dir, "pid"))
		if pid, err := strconv.Atoi(strings.TrimSpace(string(content))); err == nil {
			return pid
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("child did not start")
	return 0
}

func requireDead(t *testing.T, pid int) {
	t.Helper()
	for range 200 {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("process %d is still running", pid)
}

func TestNoChildSurvivesTheCommand(t *testing.T) {
	const spawnChild = "sleep 60 & echo $! > pid; "
	t.Run("timeout", func(t *testing.T) {
		scope := newProject(t, nil)
		_, err := use(t, protectedCommand(t), scope, args{"command": spawnChild + "wait", "timeout_seconds": 1})
		if err == nil || !strings.Contains(err.Error(), "limit") {
			t.Fatalf("got %v", err)
		}
		requireDead(t, waitForChild(t, scope))
	})
	t.Run("cancellation", func(t *testing.T) {
		scope := newProject(t, nil)
		call, err := prepare(t, protectedCommand(t), scope, args{"command": spawnChild + "wait"})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan error, 1)
		go func() {
			_, err := call.Run(ctx)
			done <- err
		}()
		pid := waitForChild(t, scope)
		cancel()
		if err := <-done; !errors.Is(err, context.Canceled) {
			t.Fatalf("got %v", err)
		}
		requireDead(t, pid)
	})
	t.Run("left in the background", func(t *testing.T) {
		scope := newProject(t, nil)
		if _, err := use(t, protectedCommand(t), scope, args{"command": spawnChild}); err != nil {
			t.Fatal(err)
		}
		requireDead(t, waitForChild(t, scope))
	})
}

func TestCommandDoesNotSeeCredentials(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "vazou")
	t.Setenv("openai_api_key", "vazou")
	t.Setenv("CUBETRAIL_DATA_DIR", "vazou")
	t.Setenv("COMUM", "visível")
	got, err := use(t, protectedCommand(t), newProject(t, nil), args{"command": "env"})
	if err != nil || strings.Contains(got, "vazou") || !strings.Contains(got, "visível") || !strings.Contains(got, "PATH=") {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestHugeOutputStaysBounded(t *testing.T) {
	got, err := use(t, protectedCommand(t), newProject(t, nil), args{"command": "echo inicio; head -c 5000000 /dev/zero | tr '\\0' x; echo; echo final"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) > 3*boundedHalf+100 || !strings.HasPrefix(got, "inicio") || !strings.HasSuffix(got, "final\n") || !strings.Contains(got, "omitted") {
		t.Fatalf("got %d bytes", len(got))
	}
}
