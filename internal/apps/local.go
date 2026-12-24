package apps

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	localStartTimeout = 2 * time.Minute // The first start may download the program.
	localStopTimeout  = 2 * time.Second
	maxLocalErrors    = 4 << 10
)

var variableLine = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=.*$`)

// localApp is an app that runs on this computer. It stays open between uses, because some
// keep state and most are slow to start.
type localApp struct {
	mu     sync.Mutex // Held while starting, so that two calls do not start two.
	server *localServer
}

type localServer struct {
	session *session
	command *exec.Cmd
	ended   chan struct{}
	cancel  context.CancelFunc
}

// ConnectLocal starts the program that the user reviewed, and saves it if it answers.
// The variables, one NAME=value per line, go to the vault.
func (m *Manager) ConnectLocal(ctx context.Context, name, command, variables string, trustsReadOnly bool) (domain.Connection, error) {
	connection, err := domain.NewLocalConnection(name, command, trustsReadOnly, time.Now().UTC())
	if err != nil {
		return domain.Connection{}, err
	}
	var lines []string
	for line := range strings.Lines(variables) {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		if !variableLine.MatchString(line) || strings.ContainsRune(line, 0) {
			return domain.Connection{}, &domain.ValidationError{Field: "variables", Message: "write one NAME=value per line"}
		}
		lines = append(lines, line)
	}
	if err := m.store.CheckConnectionName(ctx, connection); err != nil {
		return domain.Connection{}, err
	}
	server, err := startLocal(ctx, connection, lines)
	if err != nil {
		return domain.Connection{}, err
	}
	defer server.stop()
	readCtx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	if connection.Tools, err = readTools(readCtx, server.session); err != nil {
		return domain.Connection{}, fmt.Errorf("%w: %s: %s", ErrUnavailable, connection.Name, shorten(err.Error(), maxErrorRunes))
	}
	if err := m.keep(ctx, connection, credential{Variables: strings.Join(lines, "\n")}, m.store.CreateConnection); err != nil {
		return domain.Connection{}, err
	}
	return m.store.Connection(ctx, connection.ID)
}

// useLocal runs a call in the open program, or starts it.
func useLocal[T any](ctx context.Context, m *Manager, connection domain.Connection, use func(context.Context, *session) (T, error)) (T, error) {
	var none T
	server, err := m.localServer(ctx, connection)
	if err != nil {
		return none, err
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	result, err := use(ctx, server.session)
	switch {
	case err == nil:
		return result, nil
	case ctx.Err() != nil && errors.Is(ctx.Err(), context.Canceled):
		return none, ctx.Err()
	}
	return none, fmt.Errorf("%w: %s: %s", ErrUnavailable, connection.Name, shorten(err.Error(), maxErrorRunes))
}

func (m *Manager) localServer(ctx context.Context, connection domain.Connection) (*localServer, error) {
	m.mu.Lock()
	if m.closed {
		m.mu.Unlock()
		return nil, errors.New("CubeTrail is closing")
	}
	app := m.locals[connection.ID]
	if app == nil {
		app = &localApp{}
		m.locals[connection.ID] = app
	}
	m.mu.Unlock()

	app.mu.Lock()
	defer app.mu.Unlock()
	if app.server != nil && !app.server.hasEnded() {
		return app.server, nil
	}
	m.credentials.Lock()
	saved, err := m.load(connection.ID)
	m.credentials.Unlock()
	if err != nil {
		return nil, err
	}
	server, err := startLocal(ctx, connection, strings.Split(saved.Variables, "\n"))
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	isWanted := !m.closed && m.locals[connection.ID] == app
	m.mu.Unlock()
	if !isWanted { // Disconnected, or closing, while it started.
		server.stop()
		return nil, fmt.Errorf("%w: %s was disconnected", ErrUnavailable, connection.Name)
	}
	app.server = server
	return server, nil
}

// stopLocal ends the program of a connection, or of all of them when the ID is empty.
func (m *Manager) stopLocal(id string) {
	m.mu.Lock()
	var stopping []*localApp
	for connectionID, app := range m.locals {
		if id == "" || id == connectionID {
			stopping = append(stopping, app)
			delete(m.locals, connectionID)
		}
	}
	m.mu.Unlock()
	var waiting sync.WaitGroup
	for _, app := range stopping {
		waiting.Go(func() {
			app.mu.Lock()
			defer app.mu.Unlock()
			if app.server != nil {
				app.server.stop()
			}
		})
	}
	waiting.Wait()
}

func startLocal(ctx context.Context, connection domain.Connection, variables []string) (*localServer, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	command := exec.Command("/bin/sh", "-c", connection.Command)
	command.Dir = home
	command.Env = append(withUsualPath(tools.SafeEnvironment(os.Environ()), home), slices.DeleteFunc(slices.Clone(variables), func(line string) bool { return line == "" })...)
	// A group of its own lets what the program starts end together with it.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	errorOutput := &firstBytes{limit: maxLocalErrors}
	command.Stderr = errorOutput

	// The session must outlive this call, but stopping the agent stops a slow start.
	sessionCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	tooSlow := time.AfterFunc(localStartTimeout, cancel)
	stopFollowing := context.AfterFunc(ctx, cancel)
	client := mcp.NewClient(&mcp.Implementation{Name: "CubeTrail", Version: "1"}, &mcp.ClientOptions{Capabilities: &mcp.ClientCapabilities{}})
	opened, err := client.Connect(sessionCtx, &mcp.CommandTransport{Command: command, TerminateDuration: localStopTimeout, MaxLineLength: maxResponseBytes}, nil)
	tooSlow.Stop()
	stopFollowing()
	if err != nil {
		cancel()
		killGroup(command)
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		message := errorOutput.String()
		if message == "" {
			message = err.Error()
		}
		return nil, fmt.Errorf("%w: %s did not start: %s", ErrUnavailable, connection.Name, shorten(hideValues(message, variables), maxErrorRunes))
	}
	server := &localServer{session: &session{opened}, command: command, ended: make(chan struct{}), cancel: cancel}
	go func() {
		_ = opened.Wait()
		close(server.ended)
	}()
	return server, nil
}

func (s *localServer) hasEnded() bool {
	select {
	case <-s.ended:
		return true
	default:
		return false
	}
}

func (s *localServer) stop() {
	_ = s.session.Close()
	s.cancel()
	killGroup(s.command)
}

func killGroup(command *exec.Cmd) {
	if command.Process != nil {
		_ = syscall.Kill(-command.Process.Pid, syscall.SIGKILL)
	}
}

// withUsualPath adds the folders that apps started from the Finder do not get.
// shortcut: programs of version managers such as nvm need their full path, read the PATH of the login shell if people ask.
func withUsualPath(environment []string, home string) []string {
	path := os.Getenv("PATH")
	for _, folder := range []string{"/opt/homebrew/bin", "/usr/local/bin", filepath.Join(home, ".local", "bin")} {
		if !slices.Contains(filepath.SplitList(path), folder) {
			path += string(filepath.ListSeparator) + folder
		}
	}
	return append(environment, "PATH="+path)
}

// hideValues keeps the variables out of an error message.
func hideValues(message string, variables []string) string {
	for _, line := range variables {
		if _, value, _ := strings.Cut(line, "="); len(value) >= 4 {
			message = strings.ReplaceAll(message, value, "[hidden]")
		}
	}
	return strings.TrimSpace(message)
}

// firstBytes keeps the beginning of the error output.
type firstBytes struct {
	limit int
	mu    sync.Mutex
	data  []byte
}

func (b *firstBytes) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data = append(b.data, data[:min(len(data), b.limit-len(b.data))]...)
	return len(data), nil
}

func (b *firstBytes) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return string(b.data)
}
