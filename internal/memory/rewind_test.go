package memory

import (
	"errors"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// conversationToCut has two questions, each with an answer, and a file in the first one.
func conversationToCut(t *testing.T, store *Store) (thread domain.Thread, messages []domain.Message) {
	t.Helper()
	thread = createTestThread(t, store, "coder")
	file := domain.Attachment{ID: "file", ThreadID: thread.ID, Name: "a.txt", MediaType: "text/plain", Size: 2, CreatedAt: time.Now()}
	if err := store.SaveAttachment(t.Context(), file, []byte("oi")); err != nil {
		t.Fatal(err)
	}
	for index, id := range []string{"q1", "a1", "q2", "a2"} {
		message := domain.Message{ID: id, ThreadID: thread.ID, Role: domain.RoleUser, Content: id, Status: domain.StatusComplete, CreatedAt: time.Now()}
		var files []string
		if index == 0 {
			files = []string{"file"}
		}
		if index%2 == 1 {
			message.Role, message.AgentID, message.Usage = domain.RoleAgent, "coder", domain.Usage{TokensIn: 10}
		}
		saved, err := store.AppendUserMessage(t.Context(), message, files)
		if err != nil {
			t.Fatal(err)
		}
		messages = append(messages, saved)
	}
	return thread, messages
}

func textsOf(t *testing.T, store *Store, threadID string) (texts []string) {
	t.Helper()
	messages, err := store.MessagesAfter(t.Context(), threadID, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, message := range messages {
		texts = append(texts, message.Content)
	}
	return texts
}

func TestRewindRemovesTheMessageAndWhatFollows(t *testing.T) {
	store := openTestStore(t)
	thread, messages := conversationToCut(t, store)
	if err := store.SaveSummary(t.Context(), thread.ID, "resumo", messages[3].Position); err != nil {
		t.Fatal(err)
	}
	if err := store.RewindThread(t.Context(), thread.ID, "a1"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("cut in an answer: %v", err)
	}
	if err := store.RewindThread(t.Context(), thread.ID, "q2"); err != nil {
		t.Fatal(err)
	}
	if got := textsOf(t, store, thread.ID); len(got) != 2 || got[1] != "a1" {
		t.Fatalf("got %v", got)
	}
	if after, err := store.Thread(t.Context(), thread.ID); err != nil || after.Summary != "" || after.SummarizedUntil != 0 {
		t.Fatalf("the summary still covers removed messages: %+v, %v", after, err)
	}
	if err := store.RewindThread(t.Context(), thread.ID, "q1"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := store.Attachment(t.Context(), "file"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("the file stayed: %v", err)
	}
}

func TestBranchCopiesWithoutTouchingTheOriginal(t *testing.T) {
	store := openTestStore(t)
	thread, messages := conversationToCut(t, store)
	if err := store.SaveSummary(t.Context(), thread.ID, "resumo", messages[0].Position); err != nil {
		t.Fatal(err)
	}
	branch, err := store.BranchThread(t.Context(), thread.ID, "q2")
	if err != nil {
		t.Fatal(err)
	}
	copies, err := store.MessagesAfter(t.Context(), branch.ID, 0)
	if err != nil || len(copies) != 2 || len(copies[0].Attachments) != 1 || copies[0].Attachments[0].ID == "file" {
		t.Fatalf("got %+v, %v", copies, err)
	}
	if saved, err := store.Thread(t.Context(), branch.ID); err != nil || saved.Summary != "resumo" || saved.SummarizedUntil != copies[0].Position {
		t.Fatalf("got %+v, %v", saved, err)
	}
	if got := textsOf(t, store, thread.ID); len(got) != 4 {
		t.Fatalf("the original changed: %v", got)
	}
	usage, err := store.Usage(t.Context(), domain.Period{}, "")
	if err != nil || len(usage) != 1 || usage[0].Usage.TokensIn != 20 {
		t.Fatalf("the tokens were counted twice: %+v, %v", usage, err)
	}
	if err := store.DeleteThread(t.Context(), thread.ID); err != nil {
		t.Fatal(err)
	}
	if _, content, err := store.Attachment(t.Context(), copies[0].Attachments[0].ID); err != nil || string(content) != "oi" {
		t.Fatalf("the branch depends on the original: %q, %v", content, err)
	}
}
