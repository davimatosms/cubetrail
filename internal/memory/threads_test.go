package memory

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func createTestThread(t *testing.T, store *Store, agentID string) domain.Thread {
	t.Helper()
	thread, err := domain.NewThread(agentID, "Conversa", time.Now().UTC().Truncate(time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	return thread
}

func appendText(t *testing.T, store *Store, threadID, text string, at time.Time) domain.Message {
	t.Helper()
	message, err := store.AppendMessage(t.Context(), domain.Message{
		ID: domain.NewID(), ThreadID: threadID, Role: domain.RoleUser, Content: text, Status: domain.StatusComplete, CreatedAt: at,
	})
	if err != nil {
		t.Fatal(err)
	}
	return message
}

func contents(messages []domain.Message) []string {
	texts := []string{}
	for _, message := range messages {
		texts = append(texts, message.Content)
	}
	return texts
}

func TestMessageRoundTripKeepsToolCallsAndUsage(t *testing.T) {
	store := openTestStore(t)
	thread := createTestThread(t, store, "coder")
	saved, err := store.AppendMessage(t.Context(), domain.Message{
		ID: domain.NewID(), ThreadID: thread.ID, Role: domain.RoleAgent, AgentID: "coder", Content: "olá", Status: domain.StatusStopped,
		ToolCalls: []domain.ToolCall{{ID: "c1", Name: "fs_read", Arguments: json.RawMessage(`{"path":"a.go"}`)}},
		Provider:  "ollama", Model: "qwen3:8b", Usage: domain.Usage{TokensIn: 10, TokensOut: 3, CachedTokens: 4},
		CreatedAt: time.Now().UTC().Truncate(time.Millisecond),
	})
	if err != nil {
		t.Fatal(err)
	}
	messages, err := store.MessagesAfter(t.Context(), thread.ID, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(messages) != 1 || !reflect.DeepEqual(messages[0], saved) {
		t.Fatalf("got  %+v\nwant %+v", messages, saved)
	}
}

func TestMessagesArePagedInStableOrder(t *testing.T) {
	store := openTestStore(t)
	thread, other := createTestThread(t, store, "coder"), createTestThread(t, store, "coder")
	sameInstant := time.Now()
	for index := range 5 {
		appendText(t, store, thread.ID, fmt.Sprint(index), sameInstant)
		appendText(t, store, other.ID, "outra", sameInstant)
	}

	latest, err := store.MessagesBefore(t.Context(), thread.ID, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := store.MessagesBefore(t.Context(), thread.ID, latest[0].Position, 10)
	if err != nil {
		t.Fatal(err)
	}
	if got := fmt.Sprint(contents(previous), contents(latest)); got != "[0 1 2] [3 4]" {
		t.Fatalf("got %s", got)
	}
}

func TestThreadsAreSortedByActivity(t *testing.T) {
	store := openTestStore(t)
	first, second := createTestThread(t, store, "coder"), createTestThread(t, store, "revisor")
	appendText(t, store, first.ID, "oi", time.Now().Add(time.Minute))
	threads, err := store.Threads(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(threads) != 2 || threads[0].ID != first.ID || threads[1].ID != second.ID {
		t.Fatalf("unexpected order: %+v", threads)
	}
}

func TestDeletingThreadOrAgentRemovesMessages(t *testing.T) {
	store := openTestStore(t)
	byThread, byAgent := createTestThread(t, store, "coder"), createTestThread(t, store, "revisor")
	appendText(t, store, byThread.ID, "a", time.Now())
	appendText(t, store, byAgent.ID, "b", time.Now())

	if err := store.DeleteThread(t.Context(), byThread.ID); err != nil {
		t.Fatal(err)
	}
	if err := store.DeleteAgent(t.Context(), "revisor"); err != nil {
		t.Fatal(err)
	}
	var remaining int
	if err := store.db.QueryRow("SELECT count(*) FROM messages").Scan(&remaining); err != nil || remaining != 0 {
		t.Fatalf("remaining=%d err=%v", remaining, err)
	}
}

func TestThreadErrorsAreRecognizable(t *testing.T) {
	store := openTestStore(t)
	thread, _ := domain.NewThread("ninguem", "x", time.Now())
	if err := store.CreateThread(t.Context(), thread); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown agent: %v", err)
	}
	_, err := store.AppendMessage(t.Context(), domain.Message{ID: "m", ThreadID: "sumiu", Role: domain.RoleUser, Status: domain.StatusComplete})
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown thread: %v", err)
	}
	if err := store.SaveSummary(t.Context(), "sumiu", "r", 1); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("summary of unknown thread: %v", err)
	}
}

func TestThreadPreviewsIgnoreTools(t *testing.T) {
	store := openTestStore(t)
	thread, empty := createTestThread(t, store, "coder"), createTestThread(t, store, "revisor")
	appendText(t, store, thread.ID, "Pode revisar?", time.Now())
	if _, err := store.AppendMessage(t.Context(), domain.Message{ID: "tool", ThreadID: thread.ID, Role: domain.RoleTool, AgentID: "coder", Content: "saída", Status: domain.StatusComplete, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	previews, err := store.ThreadPreviews(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, found := previews[empty.ID]; found || previews[thread.ID].Text != "Pode revisar?" || previews[thread.ID].Failed {
		t.Fatalf("got %+v", previews)
	}
}

func TestThreadPreviewsTellWhenTheLatestWorkFailed(t *testing.T) {
	store := openTestStore(t)
	thread := createTestThread(t, store, "coder")
	hasFailed := func() bool {
		t.Helper()
		previews, err := store.ThreadPreviews(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return previews[thread.ID].Failed
	}
	if _, err := store.AppendMessage(t.Context(), domain.Message{ID: "erro", ThreadID: thread.ID, Role: domain.RoleEvent, AgentID: "coder", Content: "sem rede", Status: domain.StatusFailed, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	if !hasFailed() {
		t.Error("the failure was lost")
	}
	appendText(t, store, thread.ID, "Tente de novo", time.Now())
	if hasFailed() {
		t.Error("a new message must clear the failure")
	}
}
