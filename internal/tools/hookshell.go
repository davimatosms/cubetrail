package tools

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/davimatosms/cubetrail/internal/process"
)

// RunFree runs a command that the user wrote in CubeTrail. It starts in the home folder, so
// that a short path never leads to a program that an agent can change.
func (s Sandbox) RunFree(ctx context.Context, command string, input io.Reader, timeout time.Duration) (string, error) {
	program, arguments := process.Shell(command)
	return runCommand(ctx, s.Home, timeout, input, nil, program, arguments...)
}

// RunConfined runs a command that came with a project. The agents can change the programs of
// the project, so it never runs without the protection.
func (s Sandbox) RunConfined(ctx context.Context, dir, command string, input io.Reader, timeout time.Duration) (string, error) {
	if !s.Protects(dir) {
		return "", errors.New("the hooks of a project need the protection of commands, which does not work in this folder")
	}
	program, arguments, err := s.wrap(ctx, dir, command)
	if err != nil {
		return "", err
	}
	return runCommand(ctx, dir, timeout, input, s.environment(), program, arguments...)
}
