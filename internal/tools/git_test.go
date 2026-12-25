package tools

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
)

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	output, err := git.Run(t.Context(), dir, args...)
	if err != nil {
		t.Fatalf("%v: %v", args, err)
	}
	return strings.TrimSpace(output)
}

func newRepository(t *testing.T, contents map[string]string) Scope {
	t.Helper()
	scope := newProject(t, contents)
	runGit(t, scope.Dir, "init", "-q", "-b", "main")
	for name, value := range map[string]string{"user.name": "T", "user.email": "t@exemplo.com", "commit.gpgsign": "false"} {
		runGit(t, scope.Dir, "config", name, value)
	}
	runGit(t, scope.Dir, "add", "-A")
	runGit(t, scope.Dir, "commit", "-q", "-m", "inicial")
	return scope
}

func write(t *testing.T, scope Scope, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(scope.Dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGitStatusAndDiffHideSecrets(t *testing.T) {
	scope := newRepository(t, map[string]string{"a.txt": "um\n", ".env": "SENHA=velha\n"})
	write(t, scope, "a.txt", "dois\n")
	write(t, scope, ".env", "SENHA=nova\n")
	write(t, scope, "novo.txt", "x")
	status, err := use(t, GitStatus{}, scope, args{})
	if err != nil || !strings.Contains(status, "?? novo.txt") || !strings.Contains(status, "inicial") {
		t.Fatalf("got %s, %v", status, err)
	}
	changes, err := use(t, GitDiff{}, scope, args{})
	if err != nil || !strings.Contains(changes, "+dois") || strings.Contains(changes, "SENHA") || !strings.Contains(changes, "are not shown: .env") {
		t.Fatalf("got %s, %v", changes, err)
	}
	if _, err := use(t, GitDiff{}, scope, args{"path": "../fora"}); err == nil {
		t.Fatal("left the project")
	}
}

func TestCommitTakesOnlyTheApprovedFiles(t *testing.T) {
	scope := newRepository(t, map[string]string{"a.txt": "um\n", "b.txt": "b\n", "some.txt": "s\n"})
	hook := filepath.Join(scope.Dir, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hook, []byte("#!/bin/sh\ntouch hook-rodou\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, scope, "a.txt", "dois\n")
	write(t, scope, "b.txt", "preparado pelo usuário\n")
	runGit(t, scope.Dir, "add", "b.txt")
	write(t, scope, "--all", "nome que parece opção\n")
	if err := os.Remove(filepath.Join(scope.Dir, "some.txt")); err != nil {
		t.Fatal(err)
	}
	call, err := prepare(t, GitCommit{}, scope, args{"message": "--amend\n\n# título", "paths": []string{"a.txt", "--all", "some.txt"}})
	if err != nil {
		t.Fatal(err)
	}
	details := call.Details.(CommitDetails)
	if len(details.Files) != 3 || details.Branch != "main" || details.Files[0].Diff == nil {
		t.Fatalf("got %+v", details)
	}
	if _, err := call.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := runGit(t, scope.Dir, "log", "-1", "--format=%B"); got != "--amend\n\n# título" {
		t.Fatalf("message: %q", got)
	}
	if got := runGit(t, scope.Dir, "show", "--name-status", "--format="); got != "A\t--all\nM\ta.txt\nD\tsome.txt" {
		t.Fatalf("files: %q", got)
	}
	if got := runGit(t, scope.Dir, "diff", "--cached", "--name-only"); got != "b.txt" {
		t.Fatalf("the user's staged file changed: %q", got)
	}
	if _, err := os.Stat(filepath.Join(scope.Dir, "hook-rodou")); err == nil {
		t.Fatal("a hook ran")
	}
}

func TestCommitPermissionsAndLateChanges(t *testing.T) {
	scope := newRepository(t, map[string]string{"a.txt": "um\n"})
	write(t, scope, "a.txt", "dois\n")
	call, err := prepare(t, GitCommit{}, scope, args{"message": "m", "paths": []string{"."}})
	if err != nil || call.NeedsApproval(scope.Agent) {
		t.Fatalf("got %v", err)
	}
	asking := scope.Agent
	asking.Permissions = domain.DefaultPermissions()
	if !call.NeedsApproval(asking) {
		t.Fatal("a commit must follow the write permission")
	}
	write(t, scope, "a.txt", "outra coisa\n")
	if _, err := call.Run(t.Context()); err == nil || runGit(t, scope.Dir, "rev-list", "--count", "HEAD") != "1" {
		t.Fatalf("committed something that was not approved: %v", err)
	}
	write(t, scope, ".env", "SENHA=1")
	if call, err = prepare(t, GitCommit{}, scope, args{"message": "m", "paths": []string{"."}}); err != nil || !call.NeedsApproval(scope.Agent) {
		t.Fatalf("a secret would be committed without asking: %v", err)
	}
	for _, bad := range []args{{"message": " ", "paths": []string{"."}}, {"message": "m", "paths": []string{}}, {"message": "m", "paths": []string{"../x"}}} {
		if _, err := prepare(t, GitCommit{}, scope, bad); err == nil {
			t.Errorf("accepted %v", bad)
		}
	}
}

func TestPushAlwaysAsksAndSendsTheApprovedCommit(t *testing.T) {
	scope := newRepository(t, map[string]string{"a.txt": "um\n"})
	if _, err := prepare(t, GitPush{}, scope, args{}); err == nil {
		t.Fatal("there is no remote")
	}
	remote := t.TempDir()
	runGit(t, remote, "init", "-q", "--bare")
	runGit(t, scope.Dir, "remote", "add", "origin", remote)
	call, err := prepare(t, GitPush{}, scope, args{})
	if err != nil || !call.NeedsApproval(scope.Agent) {
		t.Fatalf("got %v", err)
	}
	if details := call.Details.(PushDetails); len(details.Commits) != 1 || details.Branch != "main" {
		t.Fatalf("got %+v", details)
	}
	approved := runGit(t, scope.Dir, "rev-parse", "HEAD")
	runGit(t, scope.Dir, "commit", "-q", "--allow-empty", "-m", "depois")
	if _, err := call.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	if got := runGit(t, remote, "rev-parse", "refs/heads/main"); got != approved {
		t.Fatalf("sent %s, approved %s", got, approved)
	}
	for command, want := range map[string]bool{"git push": true, "cd x && git -C . push -f": true, "git status; echo push": false, "ls": false,
		"rm -rf x": true, "ls && /bin/rm x": true, "sudo ls": true, "find . -delete": true, "git reset --hard HEAD~1": true, "git clean -fd": true,
		"npm run confirm": false, "git reset x": false, "ls form": false} {
		want = want || runtime.GOOS != "darwin" // Only macOS confines commands.
		call, err := prepare(t, protectedCommand(t), scope, args{"command": command})
		if err != nil || call.NeedsApproval(scope.Agent) != want {
			t.Errorf("%s: needs approval = %v, %v", command, !want, err)
		}
	}
}
