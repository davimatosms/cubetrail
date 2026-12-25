package process

import (
	"errors"
	"os"
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"
)

// Shell returns the program and the arguments that run a command line.
func Shell(command string) (string, []string) {
	return "powershell.exe", []string{"-NoProfile", "-NonInteractive", "-Command", command}
}

// Group keeps the command away from the console of CubeTrail.
func Group(command *exec.Cmd) {
	command.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
}

// Detach is the same here: without a console, nothing can stop to ask for a password.
func Detach(command *exec.Cmd) { Group(command) }

// Terminate ends the command at once, because Windows has no polite request for programs without a window.
func Terminate(command *exec.Cmd) error { return Kill(command) }

// Kill ends a running command and its children. The process handle, still open, keeps the number from being reused.
func Kill(command *exec.Cmd) error {
	if command.Process == nil {
		return os.ErrProcessDone
	}
	if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(command.Process.Pid)).Run(); err != nil {
		return command.Process.Kill()
	}
	return nil
}

// KillLeftovers does nothing, because the number of an ended process may already belong to another program.
// shortcut: children that outlive their parent keep running, use a job object if people report them.
func KillLeftovers(*exec.Cmd) {}

// Lock keeps the file for this process until it is closed.
func Lock(file *os.File) error {
	err := windows.LockFileEx(windows.Handle(file.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return ErrLocked
	}
	return err
}
