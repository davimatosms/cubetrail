package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/process"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const (
	defaultCommandTimeout = 2 * time.Minute
	maxCommandTimeout     = 10 * time.Minute
	// pipeGracePeriod is how long to wait for the output after the command ends, in case a
	// child process still holds it open.
	pipeGracePeriod = 2 * time.Second
)

// gitPush finds a push typed directly in a command. It needs the user's credentials, so it
// always asks and runs outside the sandbox. A push hidden in a script stays inside, without them.
var gitPush = regexp.MustCompile(`\bgit\b[^;&|\n]*\bpush\b`)

// dangerousCommand finds what is hard to undo. It always asks, but stays in the sandbox.
var dangerousCommand = regexp.MustCompile("(^|[\\s;&|(){}`'\"/\\\\])(rm|rmdir|unlink|shred|dd|truncate|sudo|doas|su|chmod|chown|kill|killall|pkill|diskutil)([\\s;&|)`'\"]|$)" +
	`|\bgit\b[^;&|\n]*\b(clean|reset\b[^;&|\n]*--hard)\b|\s-delete\b`)

// RunCommand runs a shell command in the project folder, confined to it. Leaving the sandbox
// gives the command the same power as the user, so it always needs an approval of its own.
type RunCommand struct {
	Sandbox    Sandbox
	Background *BackgroundCommands
}

// CommandDetails is what the user sees before approving a command.
type CommandDetails struct {
	Command string `json:"command"`
	Dir     string `json:"dir"`
	// Unprotected means that the command can change any file of the user.
	Unprotected bool   `json:"unprotected,omitempty"`
	Reason      string `json:"reason,omitempty"`
	// Background means that it keeps running until someone stops it.
	Background bool `json:"background,omitempty"`
}

// Spec implements Tool.
func (RunCommand) Spec() Spec {
	return Spec{
		Name:    "shell_exec",
		Summary: "Runs a shell command in the project folder and returns the output. Does not accept interactive commands. Nothing keeps running after it ends, unless background is true: use it for servers, watchers and long tasks. You are called again with the result when it ends, so never wait for it: go on with other work or finish your answer. shell_output shows it while it runs and shell_stop ends it. Commands only write inside the project, and cannot reach credentials or other programs. If that blocks something the task really needs, call again with unprotected and the reason, and the user will decide" + shellNote(),
		Schema: json.RawMessage(`{"type":"object","properties":{
			"command":{"type":"string"},
			"timeout_seconds":{"type":"integer","description":"Default 120, maximum 600. Ignored in the background"},
			"background":{"type":"boolean","description":"Return at once and keep the command running"},
			"unprotected":{"type":"boolean","description":"Run with full access to the computer. Only after a protected run was blocked"},
			"reason":{"type":"string","description":"One short sentence for the user: why it needs full access"}},"required":["command"]}`),
		Core: true,
	}
}

// shellNote tells the model which language to write, when it is not the usual one.
func shellNote() string {
	if runtime.GOOS == "windows" {
		return ". This computer runs Windows: write the command for PowerShell"
	}
	return ""
}

// Prepare implements Tool.
func (t RunCommand) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Command        string `json:"command"`
		TimeoutSeconds int    `json:"timeout_seconds"`
		Background     bool   `json:"background"`
		Unprotected    bool   `json:"unprotected"`
		Reason         string `json:"reason"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	if strings.TrimSpace(arguments.Command) == "" {
		return Call{}, errors.New("the command is empty")
	}
	if scope.Dir == "" {
		return Call{}, ErrNoProject
	}
	timeout := defaultCommandTimeout
	if arguments.TimeoutSeconds > 0 {
		timeout = min(time.Duration(min(arguments.TimeoutSeconds, 3600))*time.Second, maxCommandTimeout)
	}
	subject := domain.RuleSubject{Text: strings.TrimSpace(arguments.Command)}
	if arguments.Unprotected || gitPush.MatchString(arguments.Command) || !t.Sandbox.Protects(scope.Dir) {
		return Call{
			Title: "Run a command with full access", Action: domain.ActionRunCommands, Risk: RiskAlwaysAsk, Subject: subject,
			Details: CommandDetails{Command: arguments.Command, Dir: scope.Dir, Unprotected: true, Reason: arguments.Reason, Background: arguments.Background},
			Run: func(ctx context.Context) (string, error) {
				program, programArguments := process.Shell(arguments.Command)
				if arguments.Background {
					return t.runInBackground(ctx, scope, arguments.Command, nil, program, programArguments...)
				}
				return runCommand(ctx, scope.Dir, timeout, nil, nil, program, programArguments...)
			},
		}, nil
	}
	risk := RiskFollowsPolicy
	if dangerousCommand.MatchString(arguments.Command) || workspace.MentionsSecret(arguments.Command) {
		risk = RiskAlwaysAsk
	}
	return Call{
		Title: "Run a command", Action: domain.ActionRunCommands, Risk: risk, Subject: subject,
		Details: CommandDetails{Command: arguments.Command, Dir: scope.Dir, Background: arguments.Background},
		Run: func(ctx context.Context) (string, error) {
			program, programArguments, err := t.Sandbox.wrap(ctx, scope.Dir, arguments.Command)
			if err != nil {
				return "", fmt.Errorf("protect command: %w", err)
			}
			if arguments.Background {
				return t.runInBackground(ctx, scope, arguments.Command, t.Sandbox.environment(), program, programArguments...)
			}
			output, err := runCommand(ctx, scope.Dir, timeout, nil, t.Sandbox.environment(), program, programArguments...)
			if err != nil && strings.Contains(output, "not permitted") {
				output += "\n[The protection of the computer may have blocked this command]\n"
			}
			return output, err
		},
	}, nil
}

// runInBackground returns after a moment, so that a command that fails at once is noticed.
func (t RunCommand) runInBackground(ctx context.Context, scope Scope, shown string, variables []string, name string, args ...string) (string, error) {
	entry, err := t.Background.start(scope, shown, variables, name, args...)
	if err != nil {
		return "", err
	}
	if err := entry.wait(ctx, startupWatch); err != nil {
		return "", err
	}
	output := t.Background.report(entry)
	if scope.CommandEnded == nil { // The one who asked is gone when it ends, as in a subtask.
		output += "\n[You will not be called when it ends. If you need the result, wait for it with shell_output]"
	}
	return output, nil
}

// runCommand returns the combined output. A non-zero exit is an error that still carries it.
func runCommand(ctx context.Context, dir string, timeout time.Duration, input io.Reader, variables []string, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var output boundedBuffer
	command := exec.CommandContext(ctx, name, args...)
	command.Dir = dir
	command.Env = append(SafeEnvironment(os.Environ()), variables...)
	command.Stdin, command.Stdout, command.Stderr = input, &output, &output
	// A process group of its own lets the children be killed together with the command.
	process.Group(command)
	command.Cancel = func() error { return process.Kill(command) }
	command.WaitDelay = pipeGracePeriod

	if err := command.Start(); err != nil {
		return "", fmt.Errorf("start command: %w", err)
	}
	err := command.Wait()
	process.KillLeftovers(command) // Children left in the background end here.

	text := output.String()
	var exit *exec.ExitError
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return text, fmt.Errorf("the command passed the limit of %s and was stopped", timeout)
	case ctx.Err() != nil:
		return text, ctx.Err()
	case errors.As(err, &exit):
		return text, fmt.Errorf("the command exited with code %d", exit.ExitCode())
	case err != nil && !errors.Is(err, exec.ErrWaitDelay):
		return text, fmt.Errorf("run command: %w", err)
	case text == "":
		return "[finished successfully, no output]", nil
	}
	return text, nil
}

// secretVariableParts identify variables that usually carry credentials.
var secretVariableParts = []string{"TOKEN", "SECRET", "PASSWORD", "PASSWD", "API_KEY", "APIKEY", "ACCESS_KEY", "PRIVATE_KEY", "CREDENTIAL"}

// SafeEnvironment removes credentials the agent could print into the conversation.
func SafeEnvironment(environment []string) []string {
	var safe []string
	for _, entry := range environment {
		name, _, _ := strings.Cut(strings.ToUpper(entry), "=")
		if strings.HasPrefix(name, "CUBETRAIL_") || containsAny(name, secretVariableParts) {
			continue
		}
		safe = append(safe, entry)
	}
	return safe
}

func containsAny(text string, parts []string) bool {
	for _, part := range parts {
		if strings.Contains(text, part) {
			return true
		}
	}
	return false
}

// boundedHalf is how much of each end of the output stays in memory.
const boundedHalf = 256 << 10

// boundedBuffer keeps the beginning and the end of a stream of any size.
type boundedBuffer struct {
	head    []byte
	tail    []byte
	dropped int
}

func (b *boundedBuffer) Write(data []byte) (int, error) {
	written := len(data)
	if room := boundedHalf - len(b.head); room > 0 {
		taken := min(room, len(data))
		b.head = append(b.head, data[:taken]...)
		data = data[taken:]
	}
	b.tail = append(b.tail, data...)
	// Trimming only when it doubles avoids copying the tail on every write.
	if len(b.tail) > 2*boundedHalf {
		excess := len(b.tail) - boundedHalf
		b.dropped += excess
		b.tail = append(b.tail[:0], b.tail[excess:]...)
	}
	return written, nil
}

func (b *boundedBuffer) String() string {
	middle := ""
	if b.dropped > 0 {
		middle = fmt.Sprintf("\n[… %d bytes omitted …]\n", b.dropped)
	}
	return strings.ToValidUTF8(string(b.head)+middle+string(b.tail), "\uFFFD")
}
