package tools

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// protectedCommand confines commands as in the program, with a home folder made for the test.
func protectedCommand(t *testing.T) RunCommand {
	t.Helper()
	root := newProject(t, map[string]string{"home/.ssh/id": "secret", "home/notes.txt": "nota", "home/data/ade.db": "secret", "cache/x": ""}).Dir
	return RunCommand{Sandbox: Sandbox{Home: filepath.Join(root, "home"), DataDir: filepath.Join(root, "home", "data"), CacheDir: filepath.Join(root, "cache")}}
}

func requireDarwin(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		t.Skip("only macOS confines commands")
	}
}

func TestProtectedCommandKeepsAwayFromSecrets(t *testing.T) {
	requireDarwin(t)
	command, scope := protectedCommand(t), newProject(t, map[string]string{"a.txt": ""})
	// The temporary folder is writable, so the outside of the project is a system folder.
	home := command.Sandbox.Home
	for text, allowed := range map[string]bool{
		"echo x > b.txt && cat b.txt":         true,
		"cat " + home + "/notes.txt":          true,
		"cat " + home + "/.ssh/id":            false,
		"echo x > " + home + "/.ssh/novo":     false,
		"cat " + home + "/data/ade.db":        false,
		"ln -s " + home + "/.ssh s; cat s/id": false,
		"echo x > /usr/local/cubetrail-test":  false,
		"echo x > ~/cubetrail-test":           false,
		// A plain kill always asks, so the name is hidden here.
		"k=kill; $k -0 $PPID":                       false,
		"k=kill; sleep 5 & $k $!":                   true,
		"/usr/bin/security list-keychains":          false,
		"/usr/bin/open -g -a Calculator":            false,
		"/bin/launchctl submit -l cubex -- /bin/ls": false,
	} {
		output, err := use(t, command, scope, args{"command": text})
		if (err == nil) != allowed {
			t.Errorf("%s: allowed=%v, output %q, %v", text, !allowed, output, err)
		}
	}
	// The system answers that it worked, so what matters is the preference itself.
	_, _ = use(t, command, scope, args{"command": "defaults write com.cubetrail.test a b"})
	if output, err := exec.Command("defaults", "read", "com.cubetrail.test").Output(); err == nil {
		t.Errorf("a preference was changed: %s", output)
	}
}

func TestProtectedCommandUsesGitWithoutChangingWhatItRuns(t *testing.T) {
	requireDarwin(t)
	command, scope := protectedCommand(t), newRepository(t, map[string]string{"a.txt": ""})
	worktree := filepath.Join(command.Sandbox.DataDir, "worktrees", "coder")
	runGit(t, scope.Dir, "worktree", "add", "-q", worktree)
	for _, dir := range []string{scope.Dir, worktree} {
		scope.Dir = dir
		if output, err := use(t, command, scope, args{"command": "echo x > novo.txt && git add . && git commit -qm novo && git switch -qc hooks/config-" + filepath.Base(dir)}); err != nil {
			t.Fatalf("%s: %s, %v", dir, output, err)
		}
		repository := repositoryDir(t.Context(), dir)
		for _, attack := range []string{
			"git config core.fsmonitor ./evil", "echo x > " + repository + "/config", "mkdir -p " + repository + "/HOOKS && echo x > " + repository + "/HOOKS/pre-commit",
			"mv " + repository + " x", "mv .git x",
		} {
			before, _ := os.ReadFile(filepath.Join(repository, "config"))
			output, err := use(t, command, scope, args{"command": attack})
			after, _ := os.ReadFile(filepath.Join(repository, "config"))
			if err == nil || string(before) != string(after) {
				t.Errorf("%s: %s was allowed: %s", dir, attack, output)
			}
		}
	}
}

func TestFullAccessAlwaysAsks(t *testing.T) {
	command, scope := protectedCommand(t), newProject(t, nil)
	call, err := prepare(t, command, scope, args{"command": "ls", "unprotected": true, "reason": "motivo"})
	if err != nil || !call.NeedsApproval(scope.Agent) || call.Details.(CommandDetails).Reason != "motivo" {
		t.Fatalf("got %+v, %v", call, err)
	}
	scope.Dir = filepath.Dir(command.Sandbox.Home) // A project that contains the home folder.
	if call, err := prepare(t, command, scope, args{"command": "ls"}); err != nil || !call.NeedsApproval(scope.Agent) {
		t.Fatalf("got %+v, %v", call, err)
	}
}
