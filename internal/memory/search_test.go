package memory

import (
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

func TestSearchFindsWordsInConversations(t *testing.T) {
	store := openTestStore(t)
	thread, err := domain.NewThread("coder", "t", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	for index, content := range []string{"A sessão expira", "SESSAO nova no login", `foo" OR bar`, "sessão de ferramenta"} {
		role := domain.RoleUser
		if index == 3 {
			role = domain.RoleTool
		}
		if _, err := store.AppendMessage(t.Context(), domain.Message{ID: domain.NewID(), ThreadID: thread.ID, Role: role, Content: content, Status: domain.StatusComplete, CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	for text, want := range map[string]int{"sessao": 2, "sess log": 1, "Sessão": 2, "nada": 0, "": 0, `" * ( NEAR`: 0, `foo" OR`: 1, "-login": 1, "content:login": 0} {
		found, err := store.SearchMessages(t.Context(), text, 10)
		if err != nil || len(found) != want {
			t.Errorf("%q: got %+v, %v", text, found, err)
		}
	}
	found, err := store.SearchMessages(t.Context(), "login", 10)
	if err != nil || len(found[0].Snippet) != 2 || found[0].Snippet[1] != (SnippetPart{Text: "login", IsMatch: true}) {
		t.Fatalf("got %+v, %v", found, err)
	}
	if err := store.DeleteThread(t.Context(), thread.ID); err != nil {
		t.Fatal(err)
	}
	if found, err := store.SearchMessages(t.Context(), "sessao", 10); err != nil || len(found) != 0 {
		t.Fatalf("a deleted conversation was found: %+v, %v", found, err)
	}
	if _, err := store.db.Exec("INSERT INTO message_search (message_search, rank) VALUES ('integrity-check', 1)"); err != nil {
		t.Error(err)
	}
}
