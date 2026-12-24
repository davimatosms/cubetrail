package tools

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/davimatosms/cubetrail/internal/diff"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const (
	maxCommitFiles   = 200
	maxCommitMessage = 10_000
	maxShownBytes    = 256 << 10 // Larger files appear in the approval without their lines.
	maxShownCommits  = 50
)

// GitStatus shows the branch and the files that changed.
type GitStatus struct{}

// Spec implements Tool.
func (GitStatus) Spec() Spec {
	return Spec{Name: "git_status", Summary: "Shows the current branch, the changed files and the latest commits", Schema: json.RawMessage(`{"type":"object","properties":{}}`)}
}

// Prepare implements Tool.
func (GitStatus) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	if _, err := decodeArguments[struct{}](raw); err != nil {
		return Call{}, err
	}
	if scope.Dir == "" {
		return Call{}, ErrNoProject
	}
	return Call{Title: "View the git status", Action: domain.ActionReadFiles, Risk: RiskFollowsPolicy, Run: func(ctx context.Context) (string, error) {
		changes, err := git.Run(ctx, scope.Dir, "status", "--short", "--branch", "--untracked-files=all", "--", ".")
		if err != nil {
			return "", err
		}
		history, err := git.Run(ctx, scope.Dir, "log", "--oneline", "--no-decorate", "--max-count=10")
		if err != nil {
			history = "[no commits]\n"
		}
		return changes + "\nLatest commits:\n" + history, nil
	}}, nil
}

// GitDiff shows what changed since the last commit.
type GitDiff struct{}

// Spec implements Tool.
func (GitDiff) Spec() Spec {
	return Spec{Name: "git_diff", Summary: "Shows the lines changed since the last commit, in everything or in one path. New files only appear in git_status",
		Schema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","description":"File or folder. Default: everything"}}}`)}
}

// Prepare implements Tool.
func (GitDiff) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Path string `json:"path"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	return withFiles(scope, func(files *workspace.Files) (Call, error) {
		name, err := files.Relative(arguments.Path)
		if err != nil {
			return Call{}, err
		}
		return Call{Title: "View the git changes", Action: domain.ActionReadFiles, Risk: RiskFollowsPolicy, Run: func(ctx context.Context) (string, error) {
			return withFiles(scope, func(files *workspace.Files) (string, error) { return readDiff(ctx, scope.Dir, files, name) })
		}}, nil
	})
}

// readDiff leaves out the files that hold secrets, which need approval to be read.
func readDiff(ctx context.Context, dir string, files *workspace.Files, name string) (string, error) {
	listed, err := git.Run(ctx, dir, "diff", "--name-only", "--relative", "--no-renames", "-z", "HEAD", "--", name)
	if err != nil {
		return "", err
	}
	var shown, hidden []string
	for _, changed := range splitNul(listed) {
		if files.HoldsSecret(changed) {
			hidden = append(hidden, changed)
		} else {
			shown = append(shown, changed)
		}
	}
	text := "[nothing changed since the last commit]"
	if len(shown) > 0 {
		args := append([]string{"diff", "--relative", "--no-renames", "--no-ext-diff", "--no-textconv", "HEAD", "--"}, shown...)
		if text, err = git.Run(ctx, dir, args...); err != nil {
			return "", err
		}
	}
	if len(hidden) > 0 {
		text += "\n[changed, but may contain passwords and are not shown: " + strings.Join(hidden, ", ") + "]"
	}
	return text, nil
}

func splitNul(text string) []string {
	return slices.DeleteFunc(strings.Split(text, "\x00"), func(part string) bool { return part == "" })
}

// CommitDetails is what the user sees before approving a commit.
type CommitDetails struct {
	Branch  string          `json:"branch"`
	Message string          `json:"message"`
	Files   []CommittedFile `json:"files"`
}

// CommittedFile is one file of a commit.
type CommittedFile struct {
	Path   string       `json:"path"`
	Change string       `json:"change"`         // "created", "changed" or "deleted".
	Diff   *diff.Result `json:"diff,omitempty"` // Nil for binary and very large files.

	fingerprint [sha256.Size]byte
}

// GitCommit records files in the current branch.
type GitCommit struct{}

// Spec implements Tool.
func (GitCommit) Spec() Spec {
	return Spec{Name: "git_commit", Summary: "Makes a commit, on the current branch, with only the given files. Git hooks do not run",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"message":{"type":"string"},
			"paths":{"type":"array","items":{"type":"string"},"description":"Files or folders to include in the commit"}},"required":["message","paths"]}`)}
}

// Prepare implements Tool.
func (GitCommit) Prepare(ctx context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Message string   `json:"message"`
		Paths   []string `json:"paths"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	message := strings.TrimSpace(arguments.Message)
	if message == "" || len(message) > maxCommitMessage || len(arguments.Paths) == 0 {
		return Call{}, errors.New("enter the message, with up to 10,000 characters, and at least one path")
	}
	return withFiles(scope, func(files *workspace.Files) (Call, error) {
		branch, err := git.CurrentBranch(ctx, scope.Dir)
		if err != nil {
			return Call{}, err
		}
		if branch == "" {
			return Call{}, errors.New("the repository is not on any branch, so the commit would be lost")
		}
		changed, err := changedFiles(ctx, scope.Dir, files, arguments.Paths)
		if err != nil {
			return Call{}, err
		}
		risk := RiskFollowsPolicy
		for _, file := range changed {
			if files.HoldsSecret(file.Path) {
				risk = RiskAlwaysAsk
			}
		}
		return Call{
			Title: "Make a commit on " + branch, Action: domain.ActionWriteFiles, Risk: risk,
			Details: CommitDetails{Branch: branch, Message: message, Files: changed},
			Run: func(ctx context.Context) (string, error) {
				return commit(ctx, scope, branch, message, arguments.Paths, changed)
			},
		}, nil
	})
}

// changedFiles expands the paths into the exact list of files that differ from the last commit.
func changedFiles(ctx context.Context, dir string, files *workspace.Files, paths []string) ([]CommittedFile, error) {
	args := []string{"status", "--porcelain", "-z", "--no-renames", "--untracked-files=all", "--"}
	for _, path := range paths {
		name, err := files.Relative(path)
		if err != nil {
			return nil, err
		}
		args = append(args, name)
	}
	output, err := git.Run(ctx, dir, args...)
	if err != nil {
		return nil, err
	}
	prefix, err := git.Run(ctx, dir, "rev-parse", "--show-prefix")
	if err != nil {
		return nil, err
	}
	entries := splitNul(output)
	switch {
	case len(entries) == 0:
		return nil, errors.New("nothing changed in these paths")
	case len(entries) > maxCommitFiles:
		return nil, fmt.Errorf("there are %d files, and a commit can have up to %d", len(entries), maxCommitFiles)
	}
	var changed []CommittedFile
	for _, entry := range entries {
		// Each entry is two letters, a space and the path from the root of the repository.
		if len(entry) < 4 {
			return nil, errors.New("unexpected response from git")
		}
		state, name := entry[:2], strings.TrimPrefix(entry[3:], strings.TrimSuffix(prefix, "\n"))
		if strings.Contains(state, "U") || state == "AA" || state == "DD" {
			return nil, fmt.Errorf("%s is in conflict, resolve it first", name)
		}
		if strings.HasSuffix(name, "/") {
			return nil, fmt.Errorf("%s is another git repository", name)
		}
		file, err := describeChange(ctx, dir, files, name, state)
		if err != nil {
			return nil, err
		}
		changed = append(changed, file)
	}
	return changed, nil
}

func describeChange(ctx context.Context, dir string, files *workspace.Files, name, state string) (CommittedFile, error) {
	file := CommittedFile{Path: name, Change: "changed"}
	before := ""
	if state == "??" || state[0] == 'A' {
		file.Change = "created"
	} else {
		var err error
		if before, err = git.Run(ctx, dir, "show", "HEAD:./"+name); err != nil {
			return CommittedFile{}, err
		}
	}
	info, err := files.Lstat(name)
	var after []byte
	switch {
	case errors.Is(err, fs.ErrNotExist):
		file.Change = "deleted"
	case err != nil:
		return CommittedFile{}, explainFileError(name, err)
	case info.Mode()&os.ModeSymlink != 0:
		target, err := files.Readlink(name)
		if err != nil {
			return CommittedFile{}, explainFileError(name, err)
		}
		after = []byte(target)
	case !info.Mode().IsRegular():
		return CommittedFile{}, fmt.Errorf("%s is not a regular file", name)
	default:
		if after, err = files.ReadFile(name); err != nil {
			return CommittedFile{}, explainFileError(name, err)
		}
		file.fingerprint = sha256.Sum256(append([]byte(info.Mode().String()+"\x00"), after...))
	}
	if info != nil && info.Mode()&os.ModeSymlink != 0 {
		file.fingerprint = sha256.Sum256(append([]byte("link\x00"), after...))
	}
	if isShownText([]byte(before)) && isShownText(after) {
		result := diff.Compare(before, string(after))
		file.Diff = &result
	}
	return file, nil
}

func isShownText(content []byte) bool {
	return len(content) <= maxShownBytes && utf8.Valid(content) && bytes.IndexByte(content, 0) < 0
}

// commit refuses to run if anything differs from what was approved.
func commit(ctx context.Context, scope Scope, branch, message string, paths []string, approved []CommittedFile) (string, error) {
	return withFiles(scope, func(files *workspace.Files) (string, error) {
		writing.Lock()
		defer writing.Unlock()
		current, err := changedFiles(ctx, scope.Dir, files, paths)
		if err != nil {
			return "", err
		}
		currentBranch, err := git.CurrentBranch(ctx, scope.Dir)
		if err != nil {
			return "", err
		}
		same := slices.EqualFunc(current, approved, func(a, b CommittedFile) bool {
			return a.Path == b.Path && a.Change == b.Change && a.fingerprint == b.fingerprint
		})
		if !same || currentBranch != branch {
			return "", errors.New("the files or the branch changed after the request, check them and ask for the commit again")
		}
		names := make([]string, len(approved))
		for index, file := range approved {
			names[index] = file.Path
		}
		if _, err := git.Run(ctx, scope.Dir, append([]string{"add", "--"}, names...)...); err != nil {
			return "", err
		}
		// The message goes through the standard input, and "only" ignores whatever else the user
		// had already staged.
		args := append([]string{"commit", "--quiet", "--cleanup=whitespace", "--file=-", "--only", "--"}, names...)
		if _, err := git.RunWithInput(ctx, scope.Dir, message, args...); err != nil {
			return "", err
		}
		return git.Run(ctx, scope.Dir, "log", "--max-count=1", "--no-decorate", "--stat", "--format=Commit %h on "+strings.ReplaceAll(branch, "%", "%%")+": %s")
	})
}

// PushDetails is what the user sees before approving a push.
type PushDetails struct {
	Remote  string   `json:"remote"`
	URL     string   `json:"url"`
	Branch  string   `json:"branch"`
	Commits []string `json:"commits"`
	More    bool     `json:"more"` // There are commits beyond the ones listed.
}

// GitPush sends the current branch to the remote repository. It never forces.
type GitPush struct{}

// Spec implements Tool.
func (GitPush) Spec() Spec {
	return Spec{Name: "git_push", Summary: "Pushes the commits of the current branch to the remote repository. Always asks for approval", Schema: json.RawMessage(`{"type":"object","properties":{}}`)}
}

// Prepare implements Tool.
func (GitPush) Prepare(ctx context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	if _, err := decodeArguments[struct{}](raw); err != nil {
		return Call{}, err
	}
	if scope.Dir == "" {
		return Call{}, ErrNoProject
	}
	branch, err := git.CurrentBranch(ctx, scope.Dir)
	if err != nil {
		return Call{}, err
	}
	if branch == "" {
		return Call{}, errors.New("the repository is not on any branch")
	}
	remote := "origin"
	if configured, err := git.Run(ctx, scope.Dir, "config", "--get", "branch."+branch+".remote"); err == nil {
		remote = strings.TrimSpace(configured)
	}
	address, err := git.Run(ctx, scope.Dir, "remote", "get-url", "--push", "--all", "--", remote)
	if err != nil {
		return Call{}, fmt.Errorf("the remote repository %s is not configured", remote)
	}
	tip, err := git.Run(ctx, scope.Dir, "rev-parse", "--verify", "refs/heads/"+branch)
	if err != nil {
		return Call{}, err
	}
	tip = strings.TrimSpace(tip)
	log, err := git.Run(ctx, scope.Dir, "log", "--oneline", "--no-decorate", fmt.Sprintf("--max-count=%d", maxShownCommits+1), tip, "--not", "--remotes="+remote)
	if err != nil {
		return Call{}, err
	}
	commits := strings.Split(strings.TrimSpace(log), "\n")
	if log == "" {
		commits = []string{} // The branch itself may still be new to the remote.
	}
	details := PushDetails{Remote: remote, URL: git.HideCredentials(strings.TrimSpace(address)), Branch: branch, Commits: commits[:min(len(commits), maxShownCommits)], More: len(commits) > maxShownCommits}
	return Call{
		Title: "Push " + branch + " to " + remote, Action: domain.ActionRunCommands, Risk: RiskAlwaysAsk, Details: details,
		Run: func(ctx context.Context) (string, error) {
			// The approved commit is sent, even if the branch has moved since then.
			if _, err := git.Run(ctx, scope.Dir, "push", "--quiet", "--", remote, tip+":refs/heads/"+branch); err != nil {
				return "", err
			}
			return fmt.Sprintf("Pushed: %s to %s", branch, remote), nil
		},
	}, nil
}
