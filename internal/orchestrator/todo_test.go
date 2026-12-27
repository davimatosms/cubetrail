package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/llm"
)

func TestTaskListIsShownAndSaved(t *testing.T) {
	step := 0
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		if step++; step > 1 {
			return llm.Response{Text: "pronto"}, nil
		}
		return llm.Response{ToolCalls: []domain.ToolCall{{
			ID: "c1", Name: "todo_write", Arguments: json.RawMessage(`{"todos":[{"text":" Ler  o código ","status":"in_progress"}]}`),
		}}}, nil
	}))
	f.send(t, "comece")
	if got := f.waitFor(t, events.TodosUpdated); len(got["todos"].([]any)) != 1 {
		t.Fatalf("got %v", got)
	}
	f.waitUntilIdle(t)
	thread, err := f.store.Thread(t.Context(), f.thread.ID)
	if err != nil || len(thread.Todos) != 1 || thread.Todos[0] != (domain.Todo{Text: "Ler o código", Status: domain.TodoInProgress}) {
		t.Fatalf("todos=%v err=%v", thread.Todos, err)
	}
}

func TestSummaryKeepsOnlyUnfinishedTaskLists(t *testing.T) {
	open := []domain.Todo{{Text: "a", Status: domain.TodoDone}, {Text: "b", Status: domain.TodoPending}}
	if got := openSteps(open); !strings.Contains(got, "[done] a") || !strings.Contains(got, "[pending] b") {
		t.Fatalf("got %q", got)
	}
	if got := openSteps(open[:1]); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestStepsAreDismissedOnlyWhenTheAgentStopped(t *testing.T) {
	working, release := make(chan struct{}), make(chan struct{})
	f := newFixture(t, scriptedModel(func(context.Context, llm.Request, func(string)) (llm.Response, error) {
		close(working)
		<-release
		return llm.Response{Text: "pronto"}, nil
	}))
	if err := f.store.SaveTodos(t.Context(), f.thread.ID, []domain.Todo{{Text: "a", Status: domain.TodoInProgress}}); err != nil {
		t.Fatal(err)
	}
	f.send(t, "comece")
	<-working
	if err := f.runner.DismissTodos(t.Context(), f.thread.ID); !errors.Is(err, ErrThreadBusy) {
		t.Errorf("got %v while working", err)
	}
	close(release)
	f.waitUntilIdle(t)
	if err := f.runner.DismissTodos(t.Context(), f.thread.ID); err != nil {
		t.Fatal(err)
	}
	if thread, err := f.store.Thread(t.Context(), f.thread.ID); err != nil || len(thread.Todos) != 0 {
		t.Errorf("todos=%v err=%v", thread.Todos, err)
	}
	if err := f.runner.DismissTodos(t.Context(), "nenhuma"); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("got %v for an unknown conversation", err)
	}
}
