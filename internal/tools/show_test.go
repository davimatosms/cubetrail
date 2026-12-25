package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestDocumentsAppearInTheConversation(t *testing.T) {
	scope := newProject(t, map[string]string{"old.md": "old", "chart.png": "picture"})
	var shown []string
	scope.Attach = func(_ context.Context, name string, content []byte) error {
		shown = append(shown, name+"="+string(content))
		return nil
	}
	for _, step := range []struct {
		tool      Tool
		arguments args
	}{
		{WriteFile{}, args{"path": "docs/report.md", "content": "# Report"}},
		{WriteFile{}, args{"path": "page.HTML", "content": "<p>hi"}},
		{WriteFile{}, args{"path": "main.go", "content": "package main"}}, // Code is not a document.
		{WriteFile{}, args{"path": "old.md", "content": "new"}},           // Not a new file.
		{WriteFile{}, args{"path": "empty.md", "content": ""}},
		{ShowFile{}, args{"path": "chart.png"}},
	} {
		if _, err := use(t, step.tool, scope, step.arguments); err != nil {
			t.Fatalf("%v: %v", step.arguments, err)
		}
	}
	if want := []string{"report.md=# Report", "page.HTML=<p>hi", "chart.png=picture"}; !slices.Equal(shown, want) {
		t.Fatalf("shown=%q", shown)
	}
}

func TestShowFileStaysInTheProject(t *testing.T) {
	scope := newProject(t, map[string]string{".env": "KEY=1"})
	scope.Attach = func(context.Context, string, []byte) error { return errors.New("should not show") }
	if err := os.Symlink("/etc/hosts", filepath.Join(scope.Dir, "link.txt")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"../x.png", "/etc/hosts", "link.txt", "missing.png", "."} {
		if _, err := use(t, ShowFile{}, scope, args{"path": name}); err == nil || err.Error() == "should not show" {
			t.Errorf("%s: err=%v", name, err)
		}
	}
	call, err := prepare(t, ShowFile{}, scope, args{"path": ".env"})
	if err != nil || call.Risk != RiskAlwaysAsk {
		t.Fatalf("risk=%v err=%v", call.Risk, err)
	}
}

func TestDocumentIsSavedEvenWithoutPreview(t *testing.T) {
	scope := newProject(t, nil)
	scope.Attach = func(context.Context, string, []byte) error { return errors.New("full") }
	if _, err := use(t, WriteFile{}, scope, args{"path": "a.md", "content": "a"}); err != nil || readProjectFile(t, scope, "a.md") != "a" {
		t.Fatalf("err=%v", err)
	}
}
