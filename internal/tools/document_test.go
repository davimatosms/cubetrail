package tools

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "HANDOFF.md")
	check := func(want string) {
		t.Helper()
		if content, err := os.ReadFile(path); err != nil || string(content) != want {
			t.Fatalf("got %q, %v, want %q", content, err, want)
		}
	}
	if err := SaveDocument(dir, "HANDOFF.md", "first\n", false); err != nil {
		t.Fatal(err)
	}
	check("first\n")
	if err := SaveDocument(dir, "HANDOFF.md", "first\n", false); err != nil {
		t.Fatalf("the same text again: %v", err)
	}
	if err := SaveDocument(dir, "HANDOFF.md", "second", false); !errors.Is(err, ErrDocumentExists) {
		t.Fatalf("got %v", err)
	}
	check("first\n")
	if err := SaveDocument(dir, "HANDOFF.md", "second", true); err != nil {
		t.Fatal(err)
	}
	check("second")
	for _, content := range []string{"", " \n", strings.Repeat("a", maxWrittenBytes+1)} {
		if err := SaveDocument(dir, "HANDOFF.md", content, true); !errors.Is(err, ErrInvalidDocument) {
			t.Errorf("%d bytes: got %v", len(content), err)
		}
	}
	check("second")
	if err := SaveDocument("", "HANDOFF.md", "text", true); !errors.Is(err, ErrNoProject) {
		t.Errorf("without a project: %v", err)
	}
}

func TestSaveDocumentDoesNotFollowLinks(t *testing.T) {
	dir, outside := t.TempDir(), filepath.Join(t.TempDir(), "outside.md")
	if err := os.WriteFile(outside, []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(dir, "HANDOFF.md")); err != nil {
		t.Skip(err)
	}
	if err := SaveDocument(dir, "HANDOFF.md", "text", true); err == nil {
		t.Error("the link was replaced")
	}
	if content, _ := os.ReadFile(outside); string(content) != "mine" {
		t.Errorf("the file outside became %q", content)
	}
}
