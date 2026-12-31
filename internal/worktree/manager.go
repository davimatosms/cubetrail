// Package worktree gives each thread its own copy of the project, in its own git branch, so
// that agents working at the same time do not step on each other or on the user.
package worktree

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/memory"
)

const maxBranchTitle = 40

var (
	// ErrUnsavedWork means that removing the copy would lose changes that are not in a commit.
	ErrUnsavedWork = errors.New("the isolated copy has changes without a commit, confirm to discard them")

	errNotRepository = errors.New("this agent works in an isolated copy, which requires the project folder to be a git repository with at least one commit")
	errOtherProject  = errors.New("this conversation has an isolated copy of another project, start a new conversation for this one")
)

// Manager keeps every copy in one folder, named after the thread.
type Manager struct {
	store *memory.Store
	dir   string

	mu sync.Mutex // Git does not expect two worktree changes at once in a repository.
}

// Status is a copy and what would happen to it.
type Status struct {
	domain.Worktree
	Path        string
	UnsavedWork bool
}

// NewManager uses dir, which belongs only to it.
func NewManager(store *memory.Store, dir string) *Manager { return &Manager{store: store, dir: dir} }

func (m *Manager) path(threadID string) string { return filepath.Join(m.dir, threadID) }

// Dir returns the project folder inside the copy of the thread, creating the copy on the
// first use. A copy deleted by hand is restored from its branch.
func (m *Manager) Dir(ctx context.Context, thread domain.Thread, projectDir string) (string, error) {
	return m.DirFrom(ctx, thread, projectDir, "HEAD")
}

// DirFrom is Dir with a new copy starting at the given commit.
func (m *Manager) DirFrom(ctx context.Context, thread domain.Thread, projectDir, start string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	worktree, err := m.store.Worktree(ctx, thread.ID)
	if errors.Is(err, domain.ErrNotFound) {
		worktree, err = m.register(ctx, thread, projectDir)
	}
	if err != nil {
		return "", err
	}
	if worktree.ProjectDir != projectDir {
		return "", errOtherProject
	}
	if err := m.checkOut(ctx, worktree, start); err != nil {
		return "", err
	}
	return filepath.Join(m.path(thread.ID), worktree.Subdir), nil
}

// register comes before creating the folder, so that a crash never leaves an unknown copy.
func (m *Manager) register(ctx context.Context, thread domain.Thread, projectDir string) (domain.Worktree, error) {
	if _, err := git.Run(ctx, projectDir, "rev-parse", "--verify", "--quiet", "HEAD^{commit}"); err != nil {
		var refusal *git.Error
		if errors.As(err, &refusal) {
			return domain.Worktree{}, errNotRepository
		}
		return domain.Worktree{}, err
	}
	subdir, err := git.Run(ctx, projectDir, "rev-parse", "--show-prefix")
	if err != nil {
		return domain.Worktree{}, err
	}
	worktree := domain.Worktree{
		ThreadID: thread.ID, ProjectDir: projectDir, Subdir: strings.TrimSuffix(subdir, "\n"),
		Branch: branchName(thread), CreatedAt: time.Now().UTC(),
	}
	return worktree, m.store.CreateWorktree(ctx, worktree)
}

func branchName(thread domain.Thread) string {
	title := domain.Slugify(thread.Title)
	title = strings.Trim(title[:min(len(title), maxBranchTitle)], "-")
	suffix := strings.ToLower(thread.ID[:min(len(thread.ID), 8)])
	return "cubetrail/" + strings.TrimPrefix(title+"-"+suffix, "-")
}

func (m *Manager) checkOut(ctx context.Context, worktree domain.Worktree, start string) error {
	path := m.path(worktree.ThreadID)
	if exists(path) {
		return nil
	}
	if err := os.MkdirAll(m.dir, 0o700); err != nil {
		return fmt.Errorf("create isolated copy: %w", err)
	}
	args := []string{"worktree", "add", "-b", worktree.Branch, path, start}
	if _, err := git.Run(ctx, worktree.ProjectDir, "show-ref", "--verify", "--quiet", "refs/heads/"+worktree.Branch); err == nil {
		// Force only means "even if git still remembers the folder that disappeared".
		args = []string{"worktree", "add", "--force", path, worktree.Branch}
	}
	if _, err := git.Run(ctx, worktree.ProjectDir, args...); err != nil {
		return fmt.Errorf("create isolated copy: %w", err)
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

// Repair tells the copies of a project where its folder is now.
func (m *Manager) Repair(ctx context.Context, projectDir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	worktrees, err := m.store.Worktrees(ctx)
	if err != nil {
		return err
	}
	args := []string{"worktree", "repair"}
	for _, worktree := range worktrees {
		if path := m.path(worktree.ThreadID); worktree.ProjectDir == projectDir && exists(path) {
			args = append(args, path)
		}
	}
	if len(args) == 2 {
		return nil
	}
	_, err = git.Run(ctx, projectDir, args...)
	return err
}

// List returns every copy.
func (m *Manager) List(ctx context.Context) ([]Status, error) {
	worktrees, err := m.store.Worktrees(ctx)
	if err != nil {
		return nil, err
	}
	list := []Status{}
	for _, worktree := range worktrees {
		path := m.path(worktree.ThreadID)
		list = append(list, Status{Worktree: worktree, Path: path, UnsavedWork: hasUnsavedWork(ctx, path)})
	}
	return list, nil
}

// hasUnsavedWork answers yes when in doubt. Files ignored by git do not count.
func hasUnsavedWork(ctx context.Context, path string) bool {
	if !exists(path) {
		return false
	}
	changes, err := git.Run(ctx, path, "status", "--porcelain", "--untracked-files=all")
	if err != nil || changes != "" {
		return true
	}
	// Outside a branch, the commits would become unreachable.
	branch, err := git.CurrentBranch(ctx, path)
	return err != nil || branch == ""
}

// Remove deletes the copy of a thread. Unless discard is set, it refuses to lose work. The
// branch stays while it has commits that exist nowhere else. The thread must be idle.
func (m *Manager) Remove(ctx context.Context, threadID string, discard bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	worktree, err := m.store.Worktree(ctx, threadID)
	if err != nil {
		return err
	}
	path := m.path(threadID)
	if exists(path) {
		if !discard && hasUnsavedWork(ctx, path) {
			return ErrUnsavedWork
		}
		args := []string{"worktree", "remove", path}
		if discard {
			args = []string{"worktree", "remove", "--force", path}
		}
		_, err := git.Run(ctx, worktree.ProjectDir, args...)
		if err != nil && discard && ctx.Err() == nil {
			err = os.RemoveAll(path) // The project itself may be gone.
		}
		if err != nil {
			return fmt.Errorf("remove isolated copy: %w", err)
		}
	}
	deleteRedundantBranch(ctx, worktree)
	return m.store.DeleteWorktree(ctx, threadID)
}

// deleteRedundantBranch only tidies up, so a failure just leaves the branch there.
func deleteRedundantBranch(ctx context.Context, worktree domain.Worktree) {
	count, err := git.Run(ctx, worktree.ProjectDir, "rev-list", "--count", "refs/heads/"+worktree.Branch,
		"--not", "--exclude="+worktree.Branch, "--branches", "--remotes", "--tags")
	if err == nil && strings.TrimSpace(count) == "0" {
		_, _ = git.Run(ctx, worktree.ProjectDir, "branch", "-D", "--", worktree.Branch)
	}
}
