package tools

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func TestPageIsUpdatedInPlace(t *testing.T) {
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	thread, err := domain.NewThread("coder", "Status", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if err := store.CreateThread(t.Context(), thread); err != nil {
		t.Fatal(err)
	}
	changes := 0
	save, read := SavePage{Store: store, Changed: func() { changes++ }}, ReadPages{Store: store}
	scope := Scope{Agent: domain.Agent{ID: "coder"}, ThreadID: thread.ID}

	if _, err := use(t, save, scope, args{"title": " Weekly  status ", "content": "first"}); err != nil {
		t.Fatal(err)
	}
	pages, err := store.Pages(t.Context())
	if err != nil || len(pages) != 1 || pages[0].Title != "Weekly status" || pages[0].OwnerID != "coder" {
		t.Fatalf("pages=%+v err=%v", pages, err)
	}
	id := pages[0].ID
	if list, err := use(t, read, scope, args{}); err != nil || !strings.Contains(list, id+": Weekly status") {
		t.Fatalf("list=%q err=%v", list, err)
	}
	if _, err := use(t, save, scope, args{"id": id, "title": "Weekly status", "content": "second"}); err != nil {
		t.Fatal(err)
	}
	if text, err := use(t, read, scope, args{"id": id}); err != nil || !strings.HasSuffix(text, "second") || strings.Contains(text, "first") {
		t.Fatalf("text=%q err=%v", text, err)
	}
	for _, wrong := range []args{{"id": "other", "title": "a", "content": "b"}, {"title": "", "content": "b"}, {"title": "a", "content": " "}, {"title": "a", "content": strings.Repeat("x", domain.MaxPageContent+1)}} {
		if _, err := use(t, save, scope, wrong); err == nil {
			t.Errorf("accepted %.40v", wrong)
		}
	}
	if err := store.DeleteThread(t.Context(), thread.ID); err != nil {
		t.Fatal(err)
	}
	if pages, err = store.Pages(t.Context()); err != nil || len(pages) != 1 || pages[0].ThreadID != "" || changes != 2 {
		t.Fatalf("after the conversation: pages=%+v changes=%d err=%v", pages, changes, err)
	}
}
