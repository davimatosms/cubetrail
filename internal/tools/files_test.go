package tools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// newProject creates a folder with the given files and a scope for a trusted agent.
func newProject(t *testing.T, contents map[string]string) Scope {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range contents {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	permissions := domain.Permissions{domain.ActionReadFiles: domain.PolicyAllow, domain.ActionWriteFiles: domain.PolicyAllow, domain.ActionRunCommands: domain.PolicyAllow}
	return Scope{Dir: dir, Agent: domain.Agent{ID: "coder", Slug: "coder", Permissions: permissions}}
}

func prepare(t *testing.T, tool Tool, scope Scope, arguments any) (Call, error) {
	t.Helper()
	raw, err := json.Marshal(arguments)
	if err != nil {
		t.Fatal(err)
	}
	return tool.Prepare(t.Context(), scope, raw)
}

// use runs a call that must not need approval.
func use(t *testing.T, tool Tool, scope Scope, arguments any) (string, error) {
	t.Helper()
	call, err := prepare(t, tool, scope, arguments)
	if err != nil {
		return "", err
	}
	// Outside macOS nothing confines a command, so all of them ask.
	_, isCommand := tool.(RunCommand)
	if call.NeedsApproval(scope.Agent) && (!isCommand || runtime.GOOS == "darwin") {
		t.Fatalf("%s %v needs approval", tool.Spec().Name, arguments)
	}
	return call.Run(t.Context())
}

type args map[string]any

func TestReadShowsNumberedRange(t *testing.T) {
	scope := newProject(t, map[string]string{"a.txt": "um\ndois\ntrês\nquatro"})
	cases := map[string]struct {
		arguments args
		want      string
	}{
		"whole":    {args{"path": "a.txt"}, "1\tum\n2\tdois\n3\ttrês\n4\tquatro\n"},
		"range":    {args{"path": filepath.Join(scope.Dir, "a.txt"), "start_line": 2, "end_line": 3}, "2\tdois\n3\ttrês\n[there are more lines: use start_line=4]\n"},
		"past end": {args{"path": "a.txt", "start_line": 9}, "[nothing to show: the file has 4 lines]"},
	}
	for name, tc := range cases {
		if got, err := use(t, ReadFile{}, scope, tc.arguments); err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v", name, got, err)
		}
	}
}

func TestReadNeverLeavesTheProject(t *testing.T) {
	scope := newProject(t, map[string]string{"a.txt": "x", "bin": "a\x00b"})
	outside := filepath.Join(t.TempDir(), "fora.txt")
	if err := os.WriteFile(outside, []byte("fora"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(scope.Dir, "link")); err != nil {
		t.Fatal(err)
	}
	makePipe(t, filepath.Join(scope.Dir, "pipe"))
	for _, path := range []string{"../x", outside, "/etc/hosts", "a/../../x", "bin", "pipe", ".", "nada"} {
		if got, err := use(t, ReadFile{}, scope, args{"path": path}); err == nil {
			t.Errorf("%s: got %q", path, got)
		}
	}
	call, err := prepare(t, ReadFile{}, scope, args{"path": "link"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := call.Run(t.Context()); err == nil {
		t.Errorf("link to the outside was read: %q", got)
	}
	if _, err := use(t, ReadFile{}, Scope{Agent: scope.Agent}, args{"path": "a.txt"}); err == nil {
		t.Error("agent without a project read a file")
	}
}

func TestSecretsAlwaysNeedApproval(t *testing.T) {
	scope := newProject(t, map[string]string{".env": "S=1", ".env.example": "S=", "sub/ID_RSA": "x", ".git/config": "x", "main.go": "x"})
	if err := os.Symlink(".env", filepath.Join(scope.Dir, "notas.txt")); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]bool{
		".env": true, ".ENV": true, "sub/ID_RSA": true, ".git/config": true, "notas.txt": true, ".env.example": false, "main.go": false,
	} {
		call, err := prepare(t, ReadFile{}, scope, args{"path": path})
		if err != nil {
			t.Fatal(err)
		}
		if got := call.NeedsApproval(scope.Agent); got != want {
			t.Errorf("%s: needs approval = %v", path, got)
		}
	}
}

func TestSearchAndList(t *testing.T) {
	contents := map[string]string{"a.go": "func Um()\n", "sub/b.go": "x\nfunc Dois()\n", "c.txt": "func texto", ".env": "func=segredo", "node_modules/x.go": "func Lixo()"}
	scope := newProject(t, contents)
	cases := []struct {
		tool      Tool
		arguments args
		want      string
	}{
		{SearchFiles{}, args{"pattern": `^func \w+\(`}, "a.go:1: func Um()\nsub/b.go:2: func Dois()\n"},
		{SearchFiles{}, args{"pattern": "func", "path": "sub"}, "sub/b.go:2: func Dois()\n"},
		{SearchFiles{}, args{"file_name": "*.txt"}, "c.txt\n"},
		{SearchFiles{}, args{"pattern": "segredo"}, "[no results]"},
		{ListFolder{}, args{"path": "sub"}, "b.go\n"},
		{ListFolder{}, args{}, ".env\na.go\nc.txt\nnode_modules/\nsub/\n"},
	}
	for _, tc := range cases {
		if got, err := use(t, tc.tool, scope, tc.arguments); err != nil || got != tc.want {
			t.Errorf("%s %v: got %q, %v", tc.tool.Spec().Name, tc.arguments, got, err)
		}
	}
	for _, bad := range []args{{}, {"pattern": "("}, {"file_name": "["}, {"pattern": "x", "path": "nada"}} {
		if _, err := use(t, SearchFiles{}, scope, bad); err == nil {
			t.Errorf("%v was accepted", bad)
		}
	}
}

func TestSearchStopsAtTheLimit(t *testing.T) {
	var lines strings.Builder
	for index := range maxSearchMatches + 50 {
		fmt.Fprintf(&lines, "achado %d\n", index)
	}
	got, err := use(t, SearchFiles{}, newProject(t, map[string]string{"a.txt": lines.String()}), args{"pattern": "achado"})
	if err != nil || strings.Count(got, "\n") != maxSearchMatches+1 || !strings.Contains(got, "narrow the search") {
		t.Fatalf("lines=%d err=%v", strings.Count(got, "\n"), err)
	}
}
