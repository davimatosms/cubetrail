package orchestrator

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestSuggestionsNeverChangeAnything(t *testing.T) {
	attempts := []llm.Response{
		askTool("c1", "fs_write", `{"path":"a.txt","content":"x"}`),
		askTool("c2", "shell_exec", `{"command":"touch a.txt"}`),
		askTool("c3", "subtasks_run", `{"tasks":[{"title":"Write","prompt":"write","writes":true}]}`),
		askTool("c4", "schedule_create", `{"title":"x","prompt":"x","cron":"0 9 * * *"}`),
	}
	step := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		if step++; step <= len(attempts) {
			return attempts[step-1], nil
		}
		return llm.Response{Text: "I suggest a test."}, nil
	}))
	project := t.TempDir()
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	outcome, err := f.runner.Suggest(t.Context(), f.thread.ID, "look", 100_000)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-outcome; err != nil {
		t.Fatal(err)
	}
	refused := 0
	for _, message := range f.messages(t) {
		if message.Role == domain.RoleTool {
			if !strings.Contains(message.Content, errReadOnly.Error()) {
				t.Errorf("not refused: %s", message.Content)
			}
			refused++
		}
	}
	if files, err := os.ReadDir(project); err != nil || len(files) != 0 {
		t.Errorf("the project changed: %v, %v", files, err)
	}
	if refused != len(attempts) {
		t.Fatalf("refused %d of %d", refused, len(attempts))
	}
}

func TestSuggestionsHaveTheirOwnBudget(t *testing.T) {
	calls := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		calls++
		response := askTool("c", "git_status", `{}`)
		response.Usage = domain.Usage{TokensIn: 1_000}
		return response, nil
	}))
	outcome, err := f.runner.Suggest(t.Context(), f.thread.ID, "look", 1_000)
	if err != nil {
		t.Fatal(err)
	}
	if err := <-outcome; err == nil || !strings.Contains(err.Error(), "1000 tokens") || calls != 1 {
		t.Fatalf("got %d calls, %v", calls, err)
	}
}
