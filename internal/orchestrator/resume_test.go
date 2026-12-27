package orchestrator

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/llm"
)

// lastPrompt is what the model read last.
func lastPrompt(request llm.Request) string {
	return request.Messages[len(request.Messages)-1].Content
}

// continueIn sends a message of the user to a conversation and waits for everything it causes.
func (f *fixture) continueIn(t *testing.T, threadID, text string) error {
	t.Helper()
	outcome, err := f.runner.Start(t.Context(), threadID, text)
	if err != nil {
		t.Fatal(err)
	}
	return <-outcome
}

func TestWhoAskedGoesOnWithTheResult(t *testing.T) {
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		switch {
		case speaker(request) == "DevOps":
			return llm.Response{Text: "12 passaram"}, nil
		case lastPrompt(request) == "[DevOps]: 12 passaram":
			return llm.Response{Text: "Terminei"}, nil
		}
		return llm.Response{Text: "@devops rode os testes"}, nil
	}))
	if err := f.runToEnd(t, "comece"); err != nil {
		t.Fatal(err)
	}
	want := "user : comece\nagent coder: @devops rode os testes\nevent coder: Coder handed a task to DevOps\n" +
		"event devops: DevOps finished the task\nagent devops: 12 passaram\nagent coder: Terminei"
	if got := f.describeThread(t, f.thread.ID); got != want {
		t.Errorf("got:\n%s", got)
	}
}

func TestResultComesBackAfterTheUserContinuesAFailedTask(t *testing.T) {
	fails := true
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		switch last := lastPrompt(request); {
		case speaker(request) == "DevOps" && fails:
			return llm.Response{}, errors.New("sem rede")
		case speaker(request) == "DevOps":
			return llm.Response{Text: "12 passaram"}, nil
		case strings.Contains(last, "DevOps did not finish the task"):
			return llm.Response{Text: "O DevOps falhou"}, nil
		case last == "[DevOps]: 12 passaram":
			return llm.Response{Text: "Terminei"}, nil
		}
		return llm.Response{Text: "@devops rode os testes"}, nil
	}))
	if err := f.runToEnd(t, "comece"); err == nil {
		t.Error("the failure of the colleague was lost")
	}
	failed := f.describeThread(t, f.thread.ID)
	if !strings.HasSuffix(failed, "event devops: DevOps did not finish the task\nagent coder: O DevOps falhou") {
		t.Fatalf("the user was not told:\n%s", failed)
	}
	fails = false
	colleague := f.threadOf(t, "devops").ID
	for range 2 { // The second message is a new subject, so nothing else goes back.
		if err := f.continueIn(t, colleague, "continue"); err != nil {
			t.Fatal(err)
		}
	}
	want := failed + "\nevent devops: DevOps finished the task\nagent devops: 12 passaram\nagent coder: Terminei"
	if got := f.describeThread(t, f.thread.ID); got != want {
		t.Errorf("got:\n%s", got)
	}
}

func TestResultWaitsForWhoAskedToBeFree(t *testing.T) {
	working, asked, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		switch last := lastPrompt(request); {
		case speaker(request) == "DevOps":
			close(working)
			<-asked
			return llm.Response{Text: "12 passaram"}, nil
		case last == "outra coisa":
			close(asked)
			<-release
			return llm.Response{Text: "Feito"}, nil
		case last == "[DevOps]: 12 passaram":
			return llm.Response{Text: "Terminei"}, nil
		}
		return llm.Response{Text: "@devops rode os testes"}, nil
	}))
	first, err := f.runner.Start(t.Context(), f.thread.ID, "comece")
	if err != nil {
		t.Fatal(err)
	}
	<-working
	second, err := f.runner.Start(t.Context(), f.thread.ID, "outra coisa")
	if err != nil {
		t.Fatal(err)
	}
	<-asked
	for colleague := f.threadOf(t, "devops").ID; f.runner.IsBusy(colleague); {
		time.Sleep(time.Millisecond)
	}
	if got := f.describeThread(t, f.thread.ID); strings.Contains(got, "12 passaram") {
		t.Errorf("the result interrupted the other answer:\n%s", got)
	}
	close(release)
	if err := errors.Join(<-second, <-first); err != nil {
		t.Fatal(err)
	}
	if got := f.describeThread(t, f.thread.ID); !strings.HasSuffix(got, "agent coder: Feito\nevent devops: DevOps finished the task\nagent devops: 12 passaram\nagent coder: Terminei") {
		t.Errorf("got:\n%s", got)
	}
}

func TestStoppedTaskWakesWhoAskedOnlyAfterItIsContinued(t *testing.T) {
	for name, interrupt := range map[string]func(*fixture, string){
		"stop button": func(f *fixture, threadID string) { f.runner.Stop(threadID) },
		"program closed": func(f *fixture, _ string) {
			f.runner.Close()
			f.runner = NewRunner(f.runner.Options)
		},
	} {
		t.Run(name, func(t *testing.T) {
			started := make(chan struct{})
			f := newFixture(t, scriptedModel(func(ctx context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
				switch last := lastPrompt(request); {
				case last == "[Coder]: rode os testes":
					close(started)
					<-ctx.Done()
					return llm.Response{}, ctx.Err()
				case speaker(request) == "DevOps":
					return llm.Response{Text: "12 passaram"}, nil
				case last == "[DevOps]: 12 passaram":
					return llm.Response{Text: "Terminei"}, nil
				}
				return llm.Response{Text: "@devops rode os testes"}, nil
			}))
			outcome, err := f.runner.Start(t.Context(), f.thread.ID, "comece")
			if err != nil {
				t.Fatal(err)
			}
			<-started
			colleague := f.threadOf(t, "devops").ID
			interrupt(f, colleague)
			if err := <-outcome; !errors.Is(err, ErrStopped) {
				t.Fatalf("got %v", err)
			}
			if got := f.describeThread(t, f.thread.ID); strings.Contains(got, "Terminei") || strings.Count(got, "agent coder") != 1 {
				t.Errorf("who asked went on after the stop:\n%s", got)
			}
			if err := f.continueIn(t, colleague, "continue"); err != nil {
				t.Fatal(err)
			}
			if got := f.describeThread(t, f.thread.ID); !strings.HasSuffix(got, "event devops: DevOps finished the task\nagent devops: 12 passaram\nagent coder: Terminei") {
				t.Errorf("got:\n%s", got)
			}
		})
	}
}

func TestAgentsThatKeepAskingEachOtherStop(t *testing.T) {
	answers := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if speaker(request) == "DevOps" {
			return llm.Response{Text: "Pronto"}, nil
		}
		answers++
		return llm.Response{Text: "@devops de novo"}, nil
	}))
	if err := f.runToEnd(t, "comece"); !errors.Is(err, errTooManyHandoffs) {
		t.Fatalf("got %v", err)
	}
	if answers != maxHandoffs+1 {
		t.Errorf("got %d answers", answers)
	}
}
