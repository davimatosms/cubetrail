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
		return refuse("informe o caminho completo da pasta")
	}
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return refuse("a pasta não existe ou não pode ser aberta")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return refuse("escolha uma pasta, e não um arquivo")
	}
	if home, err := os.UserHomeDir(); err == nil && contains(resolved, home) {
		return refuse("escolha a pasta de um projeto, e não a sua pasta pessoal ou uma acima dela")
	}
	if contains(resolved, dataDir) || contains(dataDir, resolved) {
		return refuse("a pasta de dados do CubeTrail não pode ser usada como projeto")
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

// IsGitRepository reports whether the folder is the root of a git repository or worktree.
func IsGitRepository(path string) bool {
	_, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil
}
