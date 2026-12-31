package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/llm"
	"github.com/davimatosms/cubetrail/internal/worktree"
)

func askTool(id, name, arguments string) llm.Response {
	return llm.Response{ToolCalls: []domain.ToolCall{{ID: id, Name: name, Arguments: json.RawMessage(arguments)}}}
}

func lastMessage(request llm.Request) llm.Message { return request.Messages[len(request.Messages)-1] }

func isSubtask(request llm.Request) bool {
	for _, message := range request.Messages {
		if message.Role == llm.RoleUser && strings.HasPrefix(message.Content, subtaskInstructions) {
			return true
		}
	}
	return false
}

func hasTool(request llm.Request, name string) bool {
	for _, tool := range request.Tools {
		if tool.Name == name {
			return true
		}
	}
	return false
}

func (f *fixture) useRepository(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "a.txt"), []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"init", "-q"}, {"config", "core.autocrlf", "false"}, {"add", "."}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "start"}} {
		if _, err := git.Run(t.Context(), project, args...); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.store.UpdateSettings(t.Context(), func(settings *domain.Settings) error {
		settings.ProjectDir = project
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f.runner.Worktrees = worktree.NewManager(f.store, filepath.Join(t.TempDir(), "copies"))
	agent, err := f.store.Agent(t.Context(), "coder")
	if err != nil {
		t.Fatal(err)
	}
	agent.Permissions[domain.ActionWriteFiles] = domain.PolicyAllow
	if err := f.store.UpdateAgent(t.Context(), agent); err != nil {
		t.Fatal(err)
	}
	return project
}

func TestSubtasksRunTogetherAndReport(t *testing.T) {
	var together sync.WaitGroup
	together.Add(2)
	step := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if isSubtask(request) {
			if hasTool(request, "subtasks_run") {
				return llm.Response{}, errors.New("a subtask can split again")
			}
			together.Done()
			together.Wait() // Ends only if both parts run at the same time.
			if strings.Contains(lastMessage(request).Content, "part one") {
				return llm.Response{Text: "report one", Usage: domain.Usage{TokensIn: 5}}, nil
			}
			return llm.Response{}, errors.New("model down")
		}
		if step++; step == 1 {
			return askTool("c1", "subtasks_run", `{"tasks":[{"title":"One","prompt":"part one"},{"title":"Two","prompt":"part two"}]}`), nil
		}
		return llm.Response{Text: lastMessage(request).Content}, nil
	}))
	f.send(t, "split it")
	if got := f.waitFor(t, events.SubtasksUpdated)["subtasks"].([]any); len(got) != 2 {
		t.Fatalf("got %v", got)
	}
	f.waitUntilIdle(t)
	messages := f.messages(t)
	if got := messages[len(messages)-1].Content; !strings.Contains(got, "report one") || !strings.Contains(got, "This part failed: model down") {
		t.Fatalf("got %q", got)
	}
	if threads, err := f.store.Threads(t.Context()); err != nil || len(threads) != 1 {
		t.Fatalf("the subtasks appear in the list: %v, %v", threads, err)
	}
	subtasks, err := f.store.Subtasks(t.Context(), f.thread.ID)
	if err != nil || len(subtasks) != 2 {
		t.Fatalf("got %v, %v", subtasks, err)
	}
	if err := f.runner.Send(t.Context(), subtasks[0].ID, "hi"); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("a subtask accepted a message of the user: %v", err)
	}
}

func TestSubtaskWritesInACopyUntilItIsApplied(t *testing.T) {
	step, part := 0, 0
	var project, beforeApply string
	idInReport := regexp.MustCompile(`subtask_apply, id (\w+)`)
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if isSubtask(request) {
			if part++; part == 1 {
				return askTool("p1", "fs_write", `{"path":"b.txt","content":"new\n"}`), nil
			}
			return llm.Response{Text: "wrote it"}, nil
		}
		switch step++; step {
		case 1:
			return askTool("c1", "subtasks_run", `{"tasks":[{"title":"Write","prompt":"write b","writes":true}]}`), nil
		case 2:
			if _, err := os.Stat(filepath.Join(project, "b.txt")); err == nil {
				beforeApply = "the project changed before the apply"
			}
			id := idInReport.FindStringSubmatch(lastMessage(request).Content)
			if id == nil {
				return llm.Response{}, errors.New("no id in " + lastMessage(request).Content)
			}
			return askTool("c2", "subtask_apply", `{"id":"`+id[1]+`"}`), nil
		}
		return llm.Response{Text: lastMessage(request).Content}, nil
	}))
	project = f.useRepository(t)
	f.send(t, "write it")
	f.waitUntilIdle(t)
	content, err := os.ReadFile(filepath.Join(project, "b.txt"))
	if err != nil || string(content) != "new\n" || beforeApply != "" {
		messages := f.messages(t)
		t.Fatalf("content=%q err=%v %s last=%q", content, err, beforeApply, messages[len(messages)-1].Content)
	}
	if copies, err := f.store.Worktrees(t.Context()); err != nil || len(copies) != 0 {
		t.Fatalf("the copy stayed: %v, %v", copies, err)
	}
	if err := f.runner.UndoAnswer(t.Context(), f.thread.ID, f.onlyChange(t).AnswerID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, "b.txt")); !os.IsNotExist(err) {
		t.Fatalf("the file of the subtask stayed: %v", err)
	}
}

func TestSubtaskThatOnlyReadsCannotWrite(t *testing.T) {
	step, part := 0, 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if isSubtask(request) {
			if part++; part == 1 {
				return askTool("p1", "fs_write", `{"path":"b.txt","content":"x"}`), nil
			}
			return llm.Response{Text: lastMessage(request).Content}, nil
		}
		if step++; step == 1 {
			return askTool("c1", "subtasks_run", `{"tasks":[{"title":"Look","prompt":"look"}]}`), nil
		}
		return llm.Response{Text: lastMessage(request).Content}, nil
	}))
	project := f.useRepository(t)
	f.send(t, "look")
	f.waitUntilIdle(t)
	if _, err := os.Stat(filepath.Join(project, "b.txt")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the subtask wrote in the project: %v", err)
	}
	messages := f.messages(t)
	if got := messages[len(messages)-1].Content; !strings.Contains(got, "can only read") {
		t.Fatalf("got %q", got)
	}
}

func TestSubtasksShareTheBudgetAndHaveALimit(t *testing.T) {
	turn := newGuard(100, false)
	turn.fork().recordUsage(domain.Usage{TokensIn: 100})
	if err := turn.beforeModelCall(domain.Agent{MaxSteps: 5}, 0); err == nil {
		t.Fatal("the tokens of a subtask were not counted")
	}
	if err := turn.beforeSubtasks(maxSubtasksPerTurn); err != nil {
		t.Fatal(err)
	}
	if err := turn.fork().beforeSubtasks(1); err == nil {
		t.Fatal("the limit of subtasks was ignored")
	}
}
