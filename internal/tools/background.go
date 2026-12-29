package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/process"
)

const (
	maxBackgroundPerThread = 5
	// keptFinished is how many ended commands of a thread can still have their output read.
	keptFinished = 10
	// startupWatch catches the commands that fail as soon as they start.
	startupWatch  = 1500 * time.Millisecond
	maxOutputWait = time.Minute
	// calledOutputWait is the maximum for an agent that is called when the command ends.
	calledOutputWait = 10 * time.Second
)

// BackgroundCommand is a command that keeps running while the conversation goes on.
type BackgroundCommand struct {
	ID        string    `json:"id"`
	ThreadID  string    `json:"thread_id"`
	AgentID   string    `json:"agent_id"`
	Command   string    `json:"command"`
	Running   bool      `json:"running"`
	ExitCode  int       `json:"exit_code"` // -1 when it was stopped.
	StartedAt time.Time `json:"started_at"`
}

// BackgroundCommands keeps the commands of every thread. They end with the program.
type BackgroundCommands struct {
	onChange func(threadID string)

	mu      sync.Mutex
	entries []*backgroundEntry // Oldest first.
	closed  bool
}

type backgroundEntry struct {
	info    BackgroundCommand // Guarded by BackgroundCommands.mu.
	isKnown bool              // The agent saw the end, or someone asked for it. Guarded by BackgroundCommands.mu.
	command *exec.Cmd
	output  lockedBuffer
	done    chan struct{}
}

// lockedBuffer can be read while the command writes.
type lockedBuffer struct {
	mu     sync.Mutex
	buffer boundedBuffer
}

func (b *lockedBuffer) Write(data []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.Write(data)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buffer.String()
}

// NewBackgroundCommands calls onChange whenever a command of the thread starts or ends.
func NewBackgroundCommands(onChange func(threadID string)) *BackgroundCommands {
	return &BackgroundCommands{onChange: onChange}
}

// List returns the commands of a thread, oldest first.
func (b *BackgroundCommands) List(threadID string) []BackgroundCommand {
	b.mu.Lock()
	defer b.mu.Unlock()
	list := []BackgroundCommand{}
	for _, entry := range b.entries {
		if entry.info.ThreadID == threadID {
			list = append(list, entry.info)
		}
	}
	return list
}

// Output returns what the command wrote so far.
func (b *BackgroundCommands) Output(threadID, id string) (string, error) {
	entry, err := b.find(threadID, id)
	if err != nil {
		return "", err
	}
	return entry.output.String(), nil
}

// Stop ends one command and its children, and waits for it.
func (b *BackgroundCommands) Stop(threadID, id string) error {
	entry, err := b.find(threadID, id)
	if err != nil {
		return err
	}
	b.end([]*backgroundEntry{entry})
	return nil
}

// StopThread ends and forgets every command of a thread.
func (b *BackgroundCommands) StopThread(threadID string) {
	b.mu.Lock()
	var ending []*backgroundEntry
	b.entries = slices.DeleteFunc(b.entries, func(entry *backgroundEntry) bool {
		if entry.info.ThreadID != threadID {
			return false
		}
		ending = append(ending, entry)
		return true
	})
	b.mu.Unlock()
	b.end(ending)
}

// Close ends everything and refuses new commands.
func (b *BackgroundCommands) Close() {
	b.mu.Lock()
	b.closed = true
	ending := slices.Clone(b.entries)
	b.mu.Unlock()
	b.end(ending)
}

func (b *BackgroundCommands) end(entries []*backgroundEntry) {
	b.mu.Lock()
	for _, entry := range entries {
		entry.isKnown = true
	}
	b.mu.Unlock()
	for _, entry := range entries {
		select {
		case <-entry.done: // The PID may already belong to another program.
		default:
			_ = process.Kill(entry.command)
		}
	}
	for _, entry := range entries {
		<-entry.done
	}
}

func (b *BackgroundCommands) find(threadID, id string) (*backgroundEntry, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for _, entry := range b.entries {
		if entry.info.ThreadID == threadID && entry.info.ID == id {
			return entry, nil
		}
	}
	return nil, fmt.Errorf("background command %q: %w", id, domain.ErrNotFound)
}

func (b *BackgroundCommands) start(scope Scope, shown string, variables []string, name string, args ...string) (*backgroundEntry, error) {
	if scope.ParentID != "" {
		return nil, errors.New("a subtask cannot leave commands running, run it without background")
	}
	entry := &backgroundEntry{done: make(chan struct{})}
	command := exec.Command(name, args...)
	command.Dir = scope.Dir
	command.Env = append(SafeEnvironment(os.Environ()), variables...)
	command.Stdout, command.Stderr = &entry.output, &entry.output
	process.Group(command)
	command.WaitDelay = pipeGracePeriod

	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return nil, errors.New("CubeTrail is closing")
	}
	running := 0
	for _, other := range b.entries {
		if other.info.ThreadID == scope.ThreadID && other.info.Running {
			running++
		}
	}
	if running >= maxBackgroundPerThread {
		return nil, fmt.Errorf("this conversation already has %d commands in the background. Stop one with shell_stop first", running)
	}
	if err := command.Start(); err != nil {
		return nil, fmt.Errorf("start command: %w", err)
	}
	entry.command = command
	entry.info = BackgroundCommand{
		ID: domain.NewID(), ThreadID: scope.ThreadID, AgentID: scope.Agent.ID, Command: shown, Running: true, StartedAt: time.Now().UTC(),
	}
	b.entries = append(b.entries, entry)
	b.forgetOldest(scope.ThreadID)
	go b.watch(entry, command, scope.CommandEnded)
	return entry, nil
}

func (b *BackgroundCommands) watch(entry *backgroundEntry, command *exec.Cmd, tellEnd func(EndedCommand)) {
	b.onChange(entry.info.ThreadID)
	_ = command.Wait() // The exit code tells the rest.
	process.KillLeftovers(command)
	b.mu.Lock()
	entry.info.Running = false
	entry.info.ExitCode = command.ProcessState.ExitCode()
	b.mu.Unlock()
	close(entry.done)
	b.onChange(entry.info.ThreadID)
	if ended := (EndedCommand{commands: b, entry: entry}); tellEnd != nil && !ended.IsKnown() {
		tellEnd(ended)
	}
}

func (e *backgroundEntry) hasEnded() bool {
	select {
	case <-e.done:
		return true
	default:
		return false
	}
}

// endNotice tells the agent what to do while the command runs. Models wait for the end when only
// the description of the tool tells them not to.
func endNotice(entry *backgroundEntry, scope Scope) string {
	switch {
	case entry.hasEnded():
		return ""
	case scope.CommandEnded == nil:
		return "\n[You will not be called when it ends. If you need the result, wait for it with shell_output]"
	}
	return "\n[You will be called with the result when it ends. Do not wait for it with shell_output: go on with other work, or finish your answer now]"
}

// EndedCommand is a background command that ended without being stopped.
type EndedCommand struct {
	commands *BackgroundCommands
	entry    *backgroundEntry
}

// Command is the text that the agent ran.
func (e EndedCommand) Command() string { return e.entry.info.Command }

// IsKnown tells whether the agent already saw that it ended.
func (e EndedCommand) IsKnown() bool {
	e.commands.mu.Lock()
	defer e.commands.mu.Unlock()
	return e.entry.isKnown
}

// Read returns the call that the agent would make to see the end, and its answer.
func (e EndedCommand) Read() (domain.ToolCall, string) {
	arguments, _ := json.Marshal(map[string]string{"id": e.entry.info.ID}) // Strings never fail.
	return domain.ToolCall{ID: domain.NewID(), Name: ReadBackground{}.Spec().Name, Arguments: arguments},
		"This command ended: " + e.entry.info.Command + "\n" + e.commands.report(e.entry)
}

// forgetOldest drops the ended commands beyond the limit. The caller holds the lock.
func (b *BackgroundCommands) forgetOldest(threadID string) {
	finished := 0
	for _, entry := range slices.Backward(b.entries) {
		if entry.info.ThreadID != threadID || entry.info.Running {
			continue
		}
		if finished++; finished > keptFinished {
			b.entries = slices.DeleteFunc(b.entries, func(other *backgroundEntry) bool { return other == entry })
		}
	}
}

// report describes the command to the model.
func (b *BackgroundCommands) report(entry *backgroundEntry) string {
	b.mu.Lock()
	info := entry.info
	entry.isKnown = entry.isKnown || !info.Running
	b.mu.Unlock()
	state := "running"
	if !info.Running {
		state = fmt.Sprintf("ended with code %d", info.ExitCode)
	}
	return fmt.Sprintf("[%s · %s]\n%s", info.ID, state, cmp.Or(entry.output.String(), "[no output yet]"))
}

func (e *backgroundEntry) wait(ctx context.Context, limit time.Duration) error {
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-e.done:
	case <-timer.C:
	}
	return nil
}

// ReadBackground shows what a background command wrote.
type ReadBackground struct{ Commands *BackgroundCommands }

// Spec implements Tool.
func (ReadBackground) Spec() Spec {
	return Spec{
		Name:    "shell_output",
		Summary: "Shows the state and the output of a command started in the background. Without id, lists the background commands of this conversation",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"id":{"type":"string"},
			"wait_seconds":{"type":"integer","description":"Wait up to this long for the command to end. Maximum 60"}}}`),
	}
}

// Prepare implements Tool.
func (t ReadBackground) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		ID          string `json:"id"`
		WaitSeconds int    `json:"wait_seconds"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	return Call{Title: "Read a background command", Risk: RiskNone, Run: func(ctx context.Context) (string, error) {
		if arguments.ID == "" {
			return t.list(scope.ThreadID), nil
		}
		entry, err := t.Commands.find(scope.ThreadID, arguments.ID)
		if err != nil {
			return "", err
		}
		wait := time.Duration(min(max(arguments.WaitSeconds, 0), 60)) * time.Second
		limit := maxOutputWait
		if scope.CommandEnded != nil {
			limit = calledOutputWait
		}
		if err := entry.wait(ctx, min(wait, limit)); err != nil {
			return "", err
		}
		return t.Commands.report(entry) + endNotice(entry, scope), nil
	}}, nil
}

func (t ReadBackground) list(threadID string) string {
	var text strings.Builder
	for _, info := range t.Commands.List(threadID) {
		state := "running"
		if !info.Running {
			state = fmt.Sprintf("ended with code %d", info.ExitCode)
		}
		fmt.Fprintf(&text, "%s · %s · %s\n", info.ID, state, info.Command)
	}
	return cmp.Or(text.String(), "No background commands in this conversation.")
}

// StopBackground ends a background command.
type StopBackground struct{ Commands *BackgroundCommands }

// Spec implements Tool.
func (StopBackground) Spec() Spec {
	return Spec{
		Name:    "shell_stop",
		Summary: "Stops a command started in the background",
		Schema:  json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"}},"required":["id"]}`),
	}
}

// Prepare implements Tool. It only reaches commands that agents started in this conversation.
func (t StopBackground) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		ID string `json:"id"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	entry, err := t.Commands.find(scope.ThreadID, arguments.ID)
	if err != nil {
		return Call{}, err
	}
	return Call{Title: "Stop a background command", Risk: RiskNone, Run: func(context.Context) (string, error) {
		t.Commands.end([]*backgroundEntry{entry})
		return t.Commands.report(entry), nil
	}}, nil
}
