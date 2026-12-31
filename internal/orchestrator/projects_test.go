package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func (f *fixture) selectFolder(t *testing.T, dir string) domain.Project {
	t.Helper()
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = dir
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	project, err := f.store.CurrentProject(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return project
}

// The user looks at another project while the agent works in the one of the conversation.
func TestConversationStaysInItsProject(t *testing.T) {
	var prompt strings.Builder
	calls := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		calls++
		if calls == 1 {
			for _, message := range request.Messages {
				prompt.WriteString(message.Content)
			}
			return askTool("1", "fs_write", `{"path":"made.txt","content":"x"}`), nil
		}
		return llm.Response{Text: "ok"}, nil
	}))
	project := f.useRepository(t)
	own, err := f.store.CurrentProject(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	other := t.TempDir()
	second := f.selectFolder(t, other)
	for slug, note := range map[string]string{own.Memory: "note of the first", second.Memory: "note of the second"} {
		if err := f.runner.Identities.Write(slug, memory.MemoryFile, note); err != nil {
			t.Fatal(err)
		}
	}
	f.send(t, "write")
	f.waitUntilIdle(t)
	if _, err := os.Stat(filepath.Join(project, "made.txt")); err != nil {
		t.Errorf("the file is not in the project of the conversation: %v", err)
	}
	if entries, err := os.ReadDir(other); err != nil || len(entries) != 0 {
		t.Errorf("touched the other project: %v, %v", entries, err)
	}
	if text := prompt.String(); !strings.Contains(text, "note of the first") || strings.Contains(text, "note of the second") {
		t.Error("the agent got the memory of the wrong project")
	}
}

func TestAlwaysAllowIsWorthOnlyInItsProject(t *testing.T) {
	f := newFixture(t, nil)
	first := f.selectFolder(t, t.TempDir())
	second := f.selectFolder(t, t.TempDir())
	for _, rule := range []domain.PermissionRule{
		{ID: "1", ProjectID: first.ID, Pattern: "npm test", Effect: domain.RuleAllow},
		{ID: "2", Pattern: "rm *", Effect: domain.RuleDeny},
	} {
		if err := f.store.CreatePermissionRule(t.Context(), rule); err != nil {
			t.Fatal(err)
		}
	}
	for project, want := range map[string]int{first.ID: 2, second.ID: 1} {
		if rules, err := f.store.PermissionRulesIn(t.Context(), project); err != nil || len(rules) != want {
			t.Errorf("got %+v, %v, want %d", rules, err, want)
		}
	}
}

func TestMissingFolderIsExplained(t *testing.T) {
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		t.Error("called the model without the folder")
		return llm.Response{}, nil
	}))
	dir := filepath.Join(t.TempDir(), "gone")
	f.selectFolder(t, dir)
	f.send(t, "hi")
	f.waitFor(t, events.MessageCreated)
	f.waitUntilIdle(t)
	messages := f.messages(t)
	if last := messages[len(messages)-1]; last.Status != domain.StatusFailed || !strings.Contains(last.Content, "moved or deleted") {
		t.Fatalf("got %+v", last)
	}
}
