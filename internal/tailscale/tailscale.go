// Package tailscale makes a local port reachable by the other devices of the user, and only by them.
package tailscale

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// publicPort is not the default one, so that it never replaces what the user already serves.
const publicPort = "8443"

const timeout = 20 * time.Second

// ErrMissing means that Tailscale is not installed.
var ErrMissing = errors.New("install Tailscale on this computer first")

// programs are the places of the command: in the path, or inside the app of the Mac.
var programs = []string{"tailscale", "/Applications/Tailscale.app/Contents/MacOS/Tailscale"}

// Client runs the Tailscale command.
type Client struct{}

// Host returns the address of this computer in the private network, with the port.
func (Client) Host(ctx context.Context) (string, error) {
	output, err := run(ctx, "status", "--json")
	if err != nil {
		return "", err
	}
	return parseHost(output)
}

func parseHost(output []byte) (string, error) {
	var status struct {
		BackendState string
		Self         struct{ DNSName string }
	}
	if err := json.Unmarshal(output, &status); err != nil {
		return "", fmt.Errorf("read the Tailscale status: %w", err)
	}
	name := strings.TrimSuffix(status.Self.DNSName, ".")
	if status.BackendState != "Running" || name == "" {
		return "", errors.New("open Tailscale and sign in first")
	}
	return name + ":" + publicPort, nil
}

// Serve offers the local port to the private network, with HTTPS. It never uses Funnel, which is public.
func (Client) Serve(ctx context.Context, localPort int) error {
	_, err := run(ctx, "serve", "--bg", "--https="+publicPort, fmt.Sprintf("http://127.0.0.1:%d", localPort))
	return err
}

// Stop removes only what Serve added.
func (Client) Stop(ctx context.Context) error {
	_, err := run(ctx, "serve", "--https="+publicPort, "off")
	return err
}

func run(ctx context.Context, arguments ...string) ([]byte, error) {
	program := ""
	for _, candidate := range programs {
		if found, err := exec.LookPath(candidate); err == nil {
			program = found
			break
		}
	}
	if program == "" {
		return nil, ErrMissing
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	command := exec.CommandContext(ctx, program, arguments...)
	command.Env = append(command.Environ(), "TAILSCALE_BE_CLI=1") // The app of the Mac opens its window without it.
	command.WaitDelay = time.Second
	var problem strings.Builder
	command.Stderr = &problem
	output, err := command.Output()
	if err != nil {
		// Without HTTPS in the network, the command shows a page to turn it on and waits.
		return nil, fmt.Errorf("tailscale %s: %w\n%s", arguments[0], err, strings.TrimSpace(string(output)+problem.String()))
	}
	return output, nil
}
