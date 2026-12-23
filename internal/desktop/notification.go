package desktop

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
)

// ShowNotification uses the notification center of the system.
func ShowNotification(ctx context.Context, title, text string) error {
	program, args := notificationCommand(runtime.GOOS, title, text)
	if err := exec.CommandContext(ctx, program, args...).Run(); err != nil {
		return fmt.Errorf("mostrar notificação: %w", err)
	}
	return nil
}

// notificationCommand passes the text as an argument, never as part of a script.
// shortcut: on macOS the notification appears as coming from the Script Editor, use the
// native API once CubeTrail is a packaged app.
func notificationCommand(system, title, text string) (program string, args []string) {
	if system == "darwin" {
		return "/usr/bin/osascript", []string{
			"-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)", "-e", "end run", "--", title, text,
		}
	}
	return "notify-send", []string{"--app-name=CubeTrail", "--", title, text}
}
