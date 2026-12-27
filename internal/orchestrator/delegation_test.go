package orchestrator

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/llm"
)

// runToEnd waits for the answer and for every task that came from it.
func (f *fixture) runToEnd(t *testing.T, text string) error {
	t.Helper()
	outcome, err := f.runner.Start(t.Context(), f.thread.ID, text)
	if err != nil {
		t.Fatal(err)
	}
	return <-outcome
}

func (f *fixture) threadOf(t *testing.T, agentID string) domain.Thread {
	t.Helper()
	threads, err := f.store.ThreadsOfAgent(t.Context(), agentID)
	if err != nil || len(threads) != 1 {
		t.Fatalf("%s has %d conversations, %v", agentID, len(threads), err)
	}
	return threads[0]
}

func describe(messages []domain.Message) string {
	var lines []string
	for _, message := range messages {
		lines = append(lines, string(message.Role)+" "+message.AgentID+": "+message.Content)
	}
	return strings.Join(lines, "\n")
}

func (f *fixture) describeThread(t *testing.T, id string) string {
	t.Helper()
	messages, err := f.store.MessagesAfter(t.Context(), id, 0)
	if err != nil {
		t.Fatal(err)
	}
	return describe(messages)
}

func speaker(request llm.Request) string {
	name, _, _ := strings.Cut(strings.TrimPrefix(request.Messages[0].Content, "You are "), ",")
	return name
}

func TestTaskRunsInTheConversationOfTheColleagueAndTheResultComesBack(t *testing.T) {
	var mu sync.Mutex
	var order []string
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		mu.Lock()
		defer mu.Unlock()
		name := speaker(request)
		order = append(order, name)
		switch name {
		case "Coder":
			if lastPrompt(request) != "corrija o login" {
				return llm.Response{Text: "Terminei"}, nil
			}
			return llm.Response{Text: "Vou pedir.\n@devops rode os testes\n@reviewer revise"}, nil
		case "DevOps":
			var prompt strings.Builder
			for _, message := range request.Messages {
				prompt.WriteString(message.Content + "\n")
			}
			for _, want := range []string{"[Coder]: rode os testes", "corrija o login"} {
				if !strings.Contains(prompt.String(), want) {
					t.Errorf("the colleague does not see %q", want)
				}
			}
			return llm.Response{Text: "12 passaram"}, nil
		}
		return llm.Response{Text: "Sem problemas"}, nil
	}))
	for range 2 { // The second time continues the same conversations.
		if err := f.runToEnd(t, "corrija o login"); err != nil {
			t.Fatal(err)
		}
	}
	if got := strings.Join(order, " "); got != "Coder DevOps Reviewer Coder Coder DevOps Reviewer Coder" {
		t.Errorf("wrong order: %s", got)
	}
	once := "user : corrija o login\nagent coder: Vou pedir.\n@devops rode os testes\n@reviewer revise\n" +
		"event coder: Coder handed a task to DevOps\nevent devops: DevOps finished the task\nagent devops: 12 passaram\n" +
		"event coder: Coder handed a task to Reviewer\nevent revisor: Reviewer finished the task\nagent revisor: Sem problemas\nagent coder: Terminei"
	if got := f.describeThread(t, f.thread.ID); got != once+"\n"+once {
		t.Errorf("conversation that asked:\n%s", got)
	}
	received := f.threadOf(t, "devops")
	once = "agent coder: rode os testes\nagent devops: 12 passaram"
	if got := f.describeThread(t, received.ID); got != once+"\n"+once {
		t.Errorf("conversation that received:\n%s", got)
	}
	if request, err := f.runner.lastUserRequest(t.Context(), received.ID); err != nil || request != "corrija o login" {
		t.Errorf("the automatic reviewer sees %q as the request, %v", request, err)
	}
	if first, err := f.runner.firstThread(t.Context(), received); err != nil || first.ID != f.thread.ID {
		t.Errorf("the isolated copy is not the one of the first conversation: %v", err)
	}
	previews, err := f.store.ThreadPreviews(t.Context())
	if err != nil || previews[received.ID].TaskFrom != "coder" || previews[f.thread.ID].TaskFrom != "" {
		t.Errorf("wrong authors of the work: %+v, %v", previews, err)
	}
}

func TestFailedTaskIsReportedAndStopsTheNextOnes(t *testing.T) {
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if lastPrompt(request) == "comece" {
			return llm.Response{Text: "@devops rode os testes\n@reviewer revise"}, nil
		}
		if speaker(request) == "Coder" {
			return llm.Response{Text: "O DevOps falhou"}, nil
		}
		return llm.Response{}, errors.New("sem rede")
	}))
	if err := f.runToEnd(t, "comece"); err == nil {
		t.Error("the failure of the colleague was lost")
	}
	if got := f.describeThread(t, f.thread.ID); !strings.HasSuffix(got, "DevOps did not finish the task\nagent coder: O DevOps falhou") {
		t.Errorf("got:\n%s", got)
	}
}

func TestWorkHandedBackIsNotRepeated(t *testing.T) {
	answers := 0
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		answers++
		switch answers {
		case 1:
			return llm.Response{Text: "@reviewer revise"}, nil
		case 2:
			return llm.Response{Text: "@coder troque o nome"}, nil
		}
		return llm.Response{Text: "Troquei"}, nil
	}))
	if err := f.runToEnd(t, "comece"); err != nil {
		t.Fatal(err)
	}
	want := "user : comece\nagent coder: @reviewer revise\nevent coder: Coder handed a task to Reviewer\nagent revisor: troque o nome\nagent coder: Troquei"
	if got := f.describeThread(t, f.thread.ID); got != want {
		t.Errorf("got:\n%s", got)
	}
}

func TestPlanModeFollowsTheTask(t *testing.T) {
	f := newFixture(t, scriptedModel(func(_ context.Context, request llm.Request, _ func(string)) (llm.Response, error) {
		if lastPrompt(request) == "comece" {
			return llm.Response{Text: "@devops publique"}, nil
		}
		return llm.Response{Text: "Só li"}, nil
	}))
	if err := f.runner.SetPlanMode(t.Context(), f.thread.ID, true); err != nil {
		t.Fatal(err)
	}
	if err := f.runToEnd(t, "comece"); err != nil {
		t.Fatal(err)
	}
	if !f.threadOf(t, "devops").PlanMode {
		t.Error("the colleague could change files before the plan was approved")
	}
}
