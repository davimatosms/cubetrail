package skills

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func openLibrary(t *testing.T) *Library {
	t.Helper()
	store, err := memory.Open(t.Context(), filepath.Join(t.TempDir(), "ade.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	library, err := Open(store, filepath.Join(t.TempDir(), "skills"))
	if err != nil {
		t.Fatal(err)
	}
	return library
}

func writeGuide(t *testing.T, project, name, text string) {
	t.Helper()
	file := filepath.Join(project, filepath.FromSlash(name), guideName)
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestParseReadsTheDescriptionInEveryStyle(t *testing.T) {
	for name, header := range map[string]string{
		"plain":      "name: x\ndescription: Runs: \"it\"\nlicense: MIT",
		"double":     `description: "Runs: \"it\""`,
		"single":     `description: 'Runs: "it"'`,
		"folded":     "description: >-\n  Runs:\n  \"it\"\nmetadata:\n  a: b",
		"windows":    "name: x\r\ndescription: Runs: \"it\"\r",
		"continuing": "description: Runs:\n  \"it\"",
	} {
		description, steps := parse("---\n" + header + "\n---\n\n1. Go\n\n---\nend")
		if description != `Runs: "it"` || steps != "1. Go\n\n---\nend" {
			t.Errorf("%s: got %q and %q", name, description, steps)
		}
	}
	if description, steps := parse("# Only text"); description != "" || steps != "# Only text" {
		t.Errorf("without header: got %q and %q", description, steps)
	}
}

func TestLibraryJoinsTheUserAndTheProject(t *testing.T) {
	library, project := openLibrary(t), t.TempDir()
	own := Skill{Name: "deploy", Description: "Mine: \"first\"\nline", Steps: "1. Mine"}
	if err := library.Create(own); err != nil {
		t.Fatal(err)
	}
	writeGuide(t, project, ".claude/skills/deploy", "---\ndescription: theirs\n---\nx")
	writeGuide(t, project, ".claude/skills/test", "---\ndescription: a\n---\nx")
	writeGuide(t, project, ".agents/skills/test", "---\ndescription: b\n---\nx")
	outside := t.TempDir()
	writeGuide(t, outside, "secret", "outside")
	if err := os.Symlink(filepath.Join(outside, "secret"), filepath.Join(project, ".claude/skills/leak")); err != nil {
		t.Fatal(err)
	}

	all, err := library.All(t.Context(), project)
	if err != nil || len(all) != 2 {
		t.Fatalf("got %+v, %v", all, err)
	}
	if all[0].Origin != "" || all[0].Description != `Mine: "first" line` || all[0].Steps != "1. Mine" || all[1].Description != "a" || all[1].Origin != ".claude/skills" {
		t.Fatalf("got %+v", all)
	}
	if missing, err := library.All(t.Context(), filepath.Join(project, "gone")); err != nil || len(missing) != 1 {
		t.Fatalf("got %+v, %v", missing, err)
	}
}

func TestDisabledSkillStaysOutOfTheAgent(t *testing.T) {
	library := openLibrary(t)
	if err := library.Create(Skill{Name: "notes", Description: "d", Steps: "s"}); err != nil {
		t.Fatal(err)
	}
	if err := library.store.DisableSkill(t.Context(), "notes", []string{"coder"}); err != nil {
		t.Fatal(err)
	}
	for agent, want := range map[string]int{"coder": 0, "devops": 1} {
		if got, err := library.For(t.Context(), agent, ""); err != nil || len(got) != want {
			t.Errorf("%s: got %+v, %v", agent, got, err)
		}
	}
	if err := library.Delete(t.Context(), "notes"); err != nil {
		t.Fatal(err)
	}
	if disabled, err := library.store.DisabledSkills(t.Context()); err != nil || len(disabled) != 0 {
		t.Fatalf("a future skill with this name would start off: %v, %v", disabled, err)
	}
}

func TestLibraryRefusesBadNamesAndRepeatedOnes(t *testing.T) {
	library := openLibrary(t)
	for _, name := range []string{"", "..", "../x", "Release Notes", "a/b"} {
		var invalid *domain.ValidationError
		if err := library.Create(Skill{Name: name, Description: "d", Steps: "s"}); !errors.As(err, &invalid) || invalid.Field != "name" {
			t.Errorf("create %q: %v", name, err)
		}
		if err := library.Delete(t.Context(), name); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("delete %q: %v", name, err)
		}
	}
	skill := Skill{Name: "a", Description: "d", Steps: "s"}
	if err := library.Update(skill); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("update: %v", err)
	}
	if err := errors.Join(library.Create(skill), library.Update(skill)); err != nil {
		t.Error(err)
	}
	if err := library.Create(skill); !errors.Is(err, domain.ErrConflict) {
		t.Errorf("repeated: %v", err)
	}
}
