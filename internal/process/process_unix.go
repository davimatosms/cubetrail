//go:build !windows

package process

import (
	"errors"
	"os"
	"os/exec"
	"syscall"
)

// Shell returns the program and the arguments that run a command line.
func Shell(command string) (string, []string) { return "/bin/sh", []string{"-c", command} }

// Program prepares a command line that talks through its input and output, in a group of its own.
func Program(line string) *exec.Cmd {
	command := exec.Command("/bin/sh", "-c", line)
	Group(command)
	return command
}

// KillBeforeClose does nothing here, because KillLeftovers still finds the children afterwards.
func KillBeforeClose(*exec.Cmd) {}

// Group puts the command in a group of its own, so that its children can end with it.
func Group(command *exec.Cmd) { command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} }

// Detach also takes the terminal away, so that nothing can stop to ask for a password there.
func Detach(command *exec.Cmd) { command.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }

// Terminate asks a running command and its children to end.
func Terminate(command *exec.Cmd) error { return signalGroup(command, syscall.SIGTERM) }

// Kill ends a running command and its children.
func Kill(command *exec.Cmd) error { return signalGroup(command, syscall.SIGKILL) }

// KillLeftovers ends the children of a command that has already ended.
func KillLeftovers(command *exec.Cmd) { _ = Kill(command) }

func signalGroup(command *exec.Cmd, signal syscall.Signal) error {
	if command.Process == nil {
		return os.ErrProcessDone
	}
	err := syscall.Kill(-command.Process.Pid, signal)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

// Lock keeps the file for this process until it is closed.
func Lock(file *os.File) error {
	err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return ErrLocked
	}
	return err
}
