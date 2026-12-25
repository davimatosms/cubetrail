package orchestrator

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/hooks"
	"github.com/davimatosms/cubetrail/internal/tools"
)

func addHook(t *testing.T, f *fixture, moment domain.HookMoment, tool, command string) {
	t.Helper()
	hook, err := domain.NewHook(moment, tool, command, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.CreateHook(t.Context(), hook); err != nil {
		t.Fatal(err)
	}
}

func lastToolResult(t *testing.T, f *fixture) string {
	t.Helper()
	result := ""
	for _, message := range f.messages(t) {
		if message.Role == domain.RoleTool {
			result = message.Content
		}
	}
	return result
}

func TestHookBlocksTheAction(t *testing.T) {
	f, runs := newRuledFixture(t, tools.RiskNone)
	addHook(t, f, domain.HookBefore, "other", "exit 1") // Another tool.
	addHook(t, f, domain.HookBefore, "dan*", "echo not today; exit 3")
	f.send(t, "go")
	f.waitUntilIdle(t)
	if runs.Load() != 0 || !strings.Contains(lastToolResult(t, f), "not today") {
		t.Fatalf("runs=%d result=%q", runs.Load(), lastToolResult(t, f))
	}
	requireLastAction(t, f, domain.DecidedByHook, "echo not today; exit 3", domain.ActionNotRun)
}

func TestHooksReceiveTheAction(t *testing.T) {
	f, runs := newRuledFixture(t, tools.RiskNone)
	seen := filepath.Join(t.TempDir(), "seen")
	save := "cat >> '" + seen + "'; echo >> '" + seen + "'"
	if runtime.GOOS == "windows" {
		save = "[IO.File]::AppendAllText('" + seen + "', [Console]::In.ReadToEnd() + [char]10)"
	}
	addHook(t, f, domain.HookBefore, "*", save)
	addHook(t, f, domain.HookAfter, "*", save+"; echo 'lint failed'; exit 1")
	f.send(t, "go")
	f.waitUntilIdle(t)
	content, err := os.ReadFile(seen)
	if err != nil {
		t.Fatal(err)
	}
	before, after, _ := strings.Cut(string(content), "\n")
	var first, second hooks.Event
	if json.Unmarshal([]byte(before), &first) != nil || json.Unmarshal([]byte(after), &second) != nil {
		t.Fatalf("hooks received %q", content)
	}
	if first.Moment != domain.HookBefore || first.Tool != "danger" || second.Moment != domain.HookAfter || second.Outcome != domain.ActionDone {
		t.Fatalf("first=%+v second=%+v", first, second)
	}
	// A failure after the action does not undo it, and the agent hears about it.
	if runs.Load() != 1 || !strings.Contains(lastToolResult(t, f), "lint failed") {
		t.Fatalf("runs=%d result=%q", runs.Load(), lastToolResult(t, f))
	}
	requireLastAction(t, f, domain.DecidedByNobody, "", domain.ActionDone)
}

func TestProjectHooksNeedTrustInTheExactContent(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("the protection of commands works only on macOS")
	}
	project := t.TempDir()
	write := func(content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(project, ".cubetrail"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(project, hooks.ProjectFile), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, test := range map[string]struct {
		prepare func(f *fixture, trust func())
		ran     int32
		result  string
	}{
		"not trusted": {func(*fixture, func()) {}, 1, ""},
		"trusted":     {func(_ *fixture, trust func()) { trust() }, 0, "blocked by the project"},
		"changed":     {func(_ *fixture, trust func()) { trust(); write(`{"hooks":[]}`) }, 0, "must review"},
		"removed": {func(_ *fixture, trust func()) {
			trust()
			if err := os.Remove(filepath.Join(project, hooks.ProjectFile)); err != nil {
				t.Fatal(err)
			}
		}, 0, "must review"},
	} {
		t.Run(name, func(t *testing.T) {
			write(`{"hooks":[{"moment":"before","tool":"*","command":"echo blocked by the project; exit 1"}]}`)
			f, runs := newRuledFixture(t, tools.RiskNone)
			sandbox, err := tools.NewSandbox(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			f.runner.Hooks.Shell = sandbox
			if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
				settings.ProjectDir = project
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			test.prepare(f, func() {
				found, err := f.runner.Hooks.Project(t.Context(), project)
				if err != nil || found.Status != hooks.StatusUntrusted || found.Digest == "" {
					t.Fatalf("project=%+v err=%v", found, err)
				}
				if err := f.store.TrustHooks(t.Context(), project, found.Digest); err != nil {
					t.Fatal(err)
				}
			})
			f.send(t, "go")
			f.waitUntilIdle(t)
			if runs.Load() != test.ran || !strings.Contains(lastToolResult(t, f), test.result) {
				t.Fatalf("runs=%d result=%q", runs.Load(), lastToolResult(t, f))
			}
		})
	}
}
