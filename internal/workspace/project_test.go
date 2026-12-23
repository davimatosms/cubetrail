package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveProjectRefusesDangerousFolders(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	home, project, data := filepath.Join(base, "home"), filepath.Join(base, "home", "projeto"), filepath.Join(base, "home", "dados")
	for _, folder := range []string{project, filepath.Join(data, "agents")} {
		if err := os.MkdirAll(folder, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	file, link := filepath.Join(project, "a.txt"), filepath.Join(project, "link")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)

	if got, err := ResolveProject(project+"/../projeto/", data); err != nil || got != project {
		t.Fatalf("got %q, %v", got, err)
	}
	for name, path := range map[string]string{
		"relative": "projeto", "missing": filepath.Join(base, "nada"), "file": file, "home": home, "above home": base,
		"root": "/", "link to home": link, "data folder": data, "inside data folder": filepath.Join(data, "agents"),
	} {
		if got, err := ResolveProject(path, data); err == nil {
			t.Errorf("%s was accepted as %q", name, got)
		}
	}
}
