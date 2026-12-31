package orchestrator

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func (f *fixture) onlyChange(t *testing.T) domain.AnswerChanges {
	t.Helper()
	answers, err := f.store.FileChanges(t.Context(), f.thread.ID)
	if err != nil || len(answers) == 0 {
		t.Fatalf("got %v, %v", answers, err)
	}
	return answers[len(answers)-1]
}

func TestUndoAnswerRestoresTheFilesAndTellsTheAgent(t *testing.T) {
	step, prompt := 0, ""
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return askTool("1", "fs_write", `{"path":"a.txt","content":"middle\n"}`), nil
		case 2:
			return askTool("2", "fs_write", `{"path":"a.txt","content":"new\n"}`), nil
		case 3:
			return askTool("3", "fs_write", `{"path":"b.txt","content":"b"}`), nil
		}
		for _, message := range request.Messages {
			prompt += message.Content + "\n"
		}
		return llm.Response{Text: "ok"}, nil
	}))
	project := f.useRepository(t)
	f.send(t, "change it")
	f.waitUntilIdle(t)
	change := f.onlyChange(t)
	if change.Files != 2 || change.AnswerID != f.messages(t)[0].ID {
		t.Fatalf("got %+v", change)
	}

	// Moving the project folder keeps the undo.
	moved := project + "-moved"
	if err := os.Rename(project, moved); err != nil {
		t.Fatal(err)
	}
	current, err := f.store.CurrentProject(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.MoveProject(t.Context(), current.ID, moved); err != nil {
		t.Fatal(err)
	}
	if err := f.runner.UndoAnswer(t.Context(), f.thread.ID, change.AnswerID); err != nil {
		t.Fatal(err)
	}
	if content, err := os.ReadFile(filepath.Join(moved, "a.txt")); err != nil || string(content) != "old\n" {
		t.Fatalf("got %q, %v", content, err)
	}
	if _, err := os.Stat(filepath.Join(moved, "b.txt")); !os.IsNotExist(err) {
		t.Fatalf("the new file stayed: %v", err)
	}
	if change := f.onlyChange(t); change.Restored != 2 || change.Kept != 0 {
		t.Fatalf("got %+v", change)
	}
	if err := f.runner.UndoAnswer(t.Context(), f.thread.ID, change.AnswerID); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("undid it twice: %v", err)
	}
	prompt = ""
	f.send(t, "and now?")
	f.waitUntilIdle(t)
	if !strings.Contains(prompt, "Changes undone in a.txt, b.txt, by the user") {
		t.Fatalf("the agent does not know: %s", prompt)
	}
}

func TestUndoAnswerKeepsWhatSomethingElseChanged(t *testing.T) {
	step := 0
	var project string
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		switch step++; step {
		case 1:
			return askTool("1", "fs_write", `{"path":"a.txt","content":"first\n"}`), nil
		case 2: // The user edits in the middle of the answer, and the agent writes over it.
			if err := os.WriteFile(filepath.Join(project, "a.txt"), []byte("user\n"), 0o600); err != nil {
				return llm.Response{}, err
			}
			return askTool("2", "fs_write", `{"path":"a.txt","content":"second\n"}`), nil
		}
		return llm.Response{Text: "ok"}, nil
	}))
	project = f.useRepository(t)
	f.send(t, "change it")
	f.waitUntilIdle(t)
	if err := f.runner.UndoAnswer(t.Context(), f.thread.ID, f.onlyChange(t).AnswerID); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("got %v", err)
	}
	if content, err := os.ReadFile(filepath.Join(project, "a.txt")); err != nil || string(content) != "second\n" {
		t.Fatalf("got %q, %v", content, err)
	}
	if change := f.onlyChange(t); change.Restored+change.Kept != 0 {
		t.Fatalf("recorded an undo that did nothing: %+v", change)
	}
}
