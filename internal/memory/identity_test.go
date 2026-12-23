package memory

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func openTestIdentities(t *testing.T) (*IdentityStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "agents")
	store, err := OpenIdentityStore(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	return store, path
}

func TestIdentityFallsBackToInitialTeamAndCanBeEdited(t *testing.T) {
	store, _ := openTestIdentities(t)
	for _, slug := range []string{"arquiteto", "coder", "revisor", "devops"} {
		if soul, err := store.Read(slug, SoulFile); err != nil || soul == "" {
			t.Errorf("%s has no default instructions: %v", slug, err)
		}
	}
	if soul, err := store.Read("pesquisador", SoulFile); err != nil || soul != "" {
		t.Fatalf("custom agent: %q, %v", soul, err)
	}
	// Clearing the instructions on purpose must not bring the default back.
	if err := store.Write("coder", SoulFile, ""); err != nil {
		t.Fatal(err)
	}
	if soul, err := store.Read("coder", SoulFile); err != nil || soul != "" {
		t.Fatalf("got %q, %v", soul, err)
	}
	if err := store.Write("coder", MemoryFile, "Usa tabs."); err != nil {
		t.Fatal(err)
	}
	if err := store.Remove("coder"); err != nil {
		t.Fatal(err)
	}
	if memory, _ := store.Read("coder", MemoryFile); memory != "" {
		t.Fatalf("memory survived the removal: %q", memory)
	}
}

func TestIdentityNeverLeavesItsFolder(t *testing.T) {
	store, path := openTestIdentities(t)
	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "SOUL.md"), []byte("segredo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(path, "link")); err != nil {
		t.Fatal(err)
	}
	for _, slug := range []string{"", ".", "..", "../x", "a/b", "link"} {
		if content, err := store.Read(slug, SoulFile); err == nil {
			t.Errorf("Read(%q) returned %q", slug, content)
		}
		if err := store.Write(slug, SoulFile, "x"); err == nil {
			t.Errorf("Write(%q) was accepted", slug)
		}
	}
}

func TestIdentityLimitsContent(t *testing.T) {
	store, path := openTestIdentities(t)
	huge := strings.Repeat("a", maxIdentityBytes+1)
	if err := store.Write("coder", SoulFile, huge); err == nil {
		t.Error("huge text accepted")
	}
	if err := store.Write("coder", SoulFile, "\xff"); err == nil {
		t.Error("invalid UTF-8 accepted")
	}
	if err := os.MkdirAll(filepath.Join(path, "coder"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(path, "coder", "SOUL.md"), []byte(huge), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := store.Read("coder", SoulFile); err == nil {
		t.Error("huge file edited outside the app was accepted")
	}
}
