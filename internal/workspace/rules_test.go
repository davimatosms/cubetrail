package workspace

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/davimatosms/cubetrail/internal/git"
)

func TestProjectRulesGoFromTheRootToTheFolder(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.md")
	project := filepath.Join(root, "packages", "web")
	if err := os.MkdirAll(project, 0o700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(root, "AGENTS.md"): "geral\n", filepath.Join(root, ".env"): "SENHA=1", filepath.Join(project, "CLAUDE.md"): "web", outside: "fora",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for link, target := range map[string]string{
		filepath.Join(root, "CLAUDE.md"): "AGENTS.md", filepath.Join(root, "packages", "AGENTS.md"): "../.env", filepath.Join(project, "AGENTS.md"): outside,
	} {
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
	}

	names := func() (got []string) {
		rules, err := ProjectRules(t.Context(), project)
		if err != nil {
			t.Fatal(err)
		}
		for _, file := range rules {
			got = append(got, file.Name+"="+file.Content)
		}
		return got
	}
	if got := names(); len(got) != 1 || got[0] != "CLAUDE.md=web" {
		t.Fatalf("outside of a repository only the folder counts: %q", got)
	}
	if _, err := git.Run(t.Context(), root, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	if got := names(); len(got) != 2 || got[0] != "AGENTS.md=geral" || got[1] != "packages/web/CLAUDE.md=web" {
		t.Fatalf("got %q", got)
	}
}
