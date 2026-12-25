// Package desktop asks the operating system to do things on the user's screen.
package desktop

import (
	"context"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
)

// OpenBrowser shows a web page in the user's default browser.
func OpenBrowser(ctx context.Context, address string) error {
	// Other schemes could open files or start programs.
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
		return fmt.Errorf("address not allowed: %q", address)
	}
	program, args := "xdg-open", []string{parsed.String()}
	switch runtime.GOOS {
	case "darwin":
		program = "/usr/bin/open"
	case "windows":
		// Not "cmd /c start", which would run what comes after an & in the address.
		program, args = "rundll32.exe", []string{"url.dll,FileProtocolHandler", parsed.String()}
	}
	if err := exec.CommandContext(ctx, program, args...).Run(); err != nil {
		return fmt.Errorf("open the browser: %w", err)
	}
	return nil
}
