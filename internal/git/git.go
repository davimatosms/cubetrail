// Package git runs the git program installed on the computer.
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"syscall"
	"time"
)

const (
	timeout       = 2 * time.Minute
	exitGrace     = 5 * time.Second
	maxErrorRunes = 1_000
)

// safeConfig stops the repository from running programs of its own. An agent may be allowed
// to write files but not to run commands, and a hook would let it do both. Literal pathspecs
// keep a file name from being read as a pattern.
var safeConfig = []string{"--literal-pathspecs", "-c", "color.ui=false", "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-c", "protocol.ext.allow=never"}

// Error is a failure reported by git.
type Error struct{ Message string }

func (e *Error) Error() string { return "git: " + e.Message }

// Run returns the output of a git command. Callers must put "--" or a fixed prefix before
// anything that came from a model or a user.
func Run(ctx context.Context, dir string, args ...string) (string, error) {
	return RunWithInput(ctx, dir, "", args...)
}

// RunWithInput also sends a text to the standard input.
func RunWithInput(ctx context.Context, dir, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(ctx, "git", append(append([]string{}, safeConfig...), args...)...)
	command.Dir = dir
	command.Env = environment(os.Environ())
	command.Stdin = strings.NewReader(input)
	var output, failure bytes.Buffer
	command.Stdout, command.Stderr = &output, &failure
	// A session of its own has no terminal, so nothing can stop to ask for a password there.
	command.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGTERM) }
	command.WaitDelay = exitGrace

	err := command.Run()
	var exit *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "", &Error{Message: "o comando demorou demais e foi encerrado"}
	case ctx.Err() != nil:
		return "", ctx.Err()
	case errors.Is(err, exec.ErrNotFound):
		return "", &Error{Message: "o programa não está instalado"}
	case errors.As(err, &exit):
		message := []rune(HideCredentials(strings.TrimSpace(strings.ToValidUTF8(failure.String(), "\uFFFD"))))
		if len(message) == 0 {
			message = []rune(fmt.Sprintf("terminou com código %d", exit.ExitCode()))
		}
		return "", &Error{Message: string(message[:min(len(message), maxErrorRunes)])}
	case err != nil:
		return "", fmt.Errorf("rodar git: %w", err)
	}
	return output.String(), nil
}

var addressCredentials = regexp.MustCompile(`(\w+://)[^/\s@]+@`)

// HideCredentials removes the user and password from the addresses in a text.
func HideCredentials(text string) string { return addressCredentials.ReplaceAllString(text, "$1") }

// environment removes the variables that would point git to another repository.
func environment(current []string) []string {
	clean := []string{"GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0", "LC_ALL=C"}
	for _, entry := range current {
		if !strings.HasPrefix(entry, "GIT_") && !strings.HasPrefix(entry, "LC_ALL=") && !strings.HasPrefix(entry, "CUBETRAIL_") {
			clean = append(clean, entry)
		}
	}
	return clean
}

// CurrentBranch returns the branch name, or "" when the repository is not on any branch.
func CurrentBranch(ctx context.Context, dir string) (string, error) {
	output, err := Run(ctx, dir, "branch", "--show-current")
	return strings.TrimSpace(output), err
}
