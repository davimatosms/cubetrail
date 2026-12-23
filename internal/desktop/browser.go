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
		return fmt.Errorf("endereço não permitido: %q", address)
	}
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "/usr/bin/open"
	}
	if err := exec.CommandContext(ctx, opener, parsed.String()).Run(); err != nil {
		return fmt.Errorf("abrir o navegador: %w", err)
	}
	return nil
}
