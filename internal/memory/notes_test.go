package memory

import (
	"path/filepath"
	"testing"
)

func TestNotesAreOrganizedCorrectedAndForgotten(t *testing.T) {
	store, err := OpenIdentityStore(filepath.Join(t.TempDir(), "agents"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	save := func(topic, note, replaces string) func() error {
		return func() error { return store.SaveNote("coder", topic, note, replaces) }
	}
	forget := func(note string) func() error { return func() error { return store.ForgetNote("coder", note) } }

	for _, step := range []struct {
		name   string
		change func() error
		want   string // Empty means that the change fails.
	}{
		{"first topic", save("Tests", "Run make test", ""), "## Tests\n\n- Run make test\n"},
		{"without a topic", save("", "Uses tabs", ""), "- Uses tabs\n\n## Tests\n\n- Run make test\n"},
		{"second topic", save("Style", "Short names", ""), "- Uses tabs\n\n## Tests\n\n- Run make test\n\n## Style\n\n- Short names\n"},
		{"same topic", save("tests", "Run make lint", ""), "- Uses tabs\n\n## Tests\n\n- Run make test\n- Run make lint\n\n## Style\n\n- Short names\n"},
		{"repeated", save("", "Uses tabs", ""), "- Uses tabs\n\n## Tests\n\n- Run make test\n- Run make lint\n\n## Style\n\n- Short names\n"},
		{"ambiguous", forget("run make"), ""},
		{"missing", forget("nothing"), ""},
		{"corrected", save("", "Uses spaces", "uses tabs"), "- Uses spaces\n\n## Tests\n\n- Run make test\n- Run make lint\n\n## Style\n\n- Short names\n"},
		{"forgotten", forget("- Run make lint"), "- Uses spaces\n\n## Tests\n\n- Run make test\n\n## Style\n\n- Short names\n"},
		{"topic left empty", forget("make test"), "- Uses spaces\n\n## Style\n\n- Short names\n"},
	} {
		if err := step.change(); (err != nil) != (step.want == "") {
			t.Fatalf("%s: %v", step.name, err)
		}
		if got, err := store.Read("coder", MemoryFile); err != nil || step.want != "" && got != step.want {
			t.Fatalf("%s: got %q, %v", step.name, got, err)
		}
	}

	if err := store.SaveNote(SharedSlug, "", "For all", ""); err != nil {
		t.Fatal(err)
	}
	if own, _ := store.Read("devops", MemoryFile); own != "" {
		t.Fatalf("the memory of the team leaked into an agent: %q", own)
	}
}
