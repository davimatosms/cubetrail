package desktop

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
)

// ErrNoFolderChooser means that this system has no chooser, so the user types the path.
var ErrNoFolderChooser = errors.New("this system cannot open the folder picker, type the path")

// windowsFolderChooser ends with 1 when the user cancels, like the programs of the other systems.
const windowsFolderChooser = `[Console]::OutputEncoding = [Text.Encoding]::UTF8
Add-Type -AssemblyName System.Windows.Forms
$chooser = New-Object System.Windows.Forms.FolderBrowserDialog
if ($chooser.ShowDialog() -ne 'OK') { exit 1 }
[Console]::Out.Write($chooser.SelectedPath)`

// ChooseFolder opens the folder chooser of the system. It returns "" when the user gives up.
func ChooseFolder(ctx context.Context) (string, error) {
	program, args := "zenity", []string{"--file-selection", "--directory"}
	switch runtime.GOOS {
	case "windows":
		program, args = "powershell.exe", []string{"-NoProfile", "-STA", "-Command", windowsFolderChooser}
	case "darwin":
		// "activate" brings the chooser to the front of the browser.
		program, args = "/usr/bin/osascript", []string{"-e", "activate", "-e", `POSIX path of (choose folder with prompt "Choose the project folder")`}
	}
	if _, err := exec.LookPath(program); err != nil {
		return "", ErrNoFolderChooser
	}
	output, err := exec.CommandContext(ctx, program, args...).Output()
	var ended *exec.ExitError
	if errors.As(err, &ended) && ended.ExitCode() == 1 && ctx.Err() == nil {
		return "", nil // The programs end with 1 when the user cancels.
	}
	if err != nil {
		return "", fmt.Errorf("open the folder picker: %w", err)
	}
	return cleanChosenFolder(string(output)), nil
}

// cleanChosenFolder removes the line break and the final slash, but keeps the root.
func cleanChosenFolder(output string) string {
	folder := strings.TrimRight(output, "\r\n")
	if trimmed := strings.TrimRight(folder, "/"); trimmed != "" {
		return trimmed
	}
	return folder
}
