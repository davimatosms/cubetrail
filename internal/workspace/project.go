// Package workspace decides which folders agents may touch.
package workspace

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// ResolveProject validates the folder chosen by the user and returns its real path.
// Folders that contain the user's home or CubeTrail's own data are refused, because an
// agent could then read credentials or change its own permissions.
func ResolveProject(path, dataDir string) (string, error) {
	refuse := func(message string) (string, error) {
		return "", &domain.ValidationError{Field: "project_dir", Message: message}
	}
	if !filepath.IsAbs(path) {
		return refuse("enter the full path of the folder")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return refuse("the folder does not exist or cannot be opened")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return refuse("choose a folder, not a file")
	}
	if home, err := os.UserHomeDir(); err == nil && contains(resolved, home) {
		return refuse("choose a project folder, not your home folder or one above it")
	}
	if contains(resolved, dataDir) || contains(dataDir, resolved) {
		return refuse("the CubeTrail data folder cannot be used as a project")
	}
	return resolved, nil
}

// contains reports whether inner is outer itself or is inside it.
func contains(outer, inner string) bool {
	if resolved, err := filepath.EvalSymlinks(inner); err == nil {
		inner = resolved
	}
	if resolved, err := filepath.EvalSymlinks(outer); err == nil {
		outer = resolved
	}
	relative, err := filepath.Rel(outer, inner)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

// IsFolder reports whether the folder is still there.
func IsFolder(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// IsGitRepository reports whether the folder is the root of a git repository or worktree.
func IsGitRepository(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}
