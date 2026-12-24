package workspace

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/davimatosms/cubetrail/internal/git"
)

// RulesFile is a file where the project tells agents how to work in it.
type RulesFile struct {
	Name    string // Relative to the root of the repository.
	Content string
}

// rulesNames are the files other coding agents already use.
var rulesNames = []string{"AGENTS.md", "CLAUDE.md"}

const maxGuidanceFile = 1 << 20

// ProjectRules reads the rules from the root of the repository down to dir, so the most
// specific come last. It skips what it cannot read, what holds secrets and repeated content.
func ProjectRules(ctx context.Context, dir string) ([]RulesFile, error) {
	files, subdir, err := OpenRepository(ctx, dir)
	if err != nil {
		return nil, err
	}
	defer files.Close()

	var rules []RulesFile
	seen := map[string]bool{"": true}
	for _, folder := range foldersDownTo(subdir) {
		for _, name := range rulesNames {
			name = filepath.Join(folder, name)
			content, err := files.ReadGuidance(name)
			if err != nil || seen[content] { // CLAUDE.md is often a link to AGENTS.md.
				continue
			}
			seen[content] = true
			rules = append(rules, RulesFile{Name: filepath.ToSlash(name), Content: content})
		}
	}
	return rules, nil
}

// OpenRepository opens the root of the repository that holds dir, and tells where dir is
// in it. Outside a repository it opens dir. The caller must close the files.
func OpenRepository(ctx context.Context, dir string) (files *Files, subdir string, err error) {
	root, subdir := dir, "."
	if top, err := git.Run(ctx, dir, "rev-parse", "--show-toplevel"); err == nil {
		top = strings.TrimSuffix(top, "\n")
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			if relative, err := filepath.Rel(top, resolved); err == nil && filepath.IsLocal(relative) {
				root, subdir = top, relative
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	files, err = OpenFiles(root)
	return files, subdir, err
}

// foldersDownTo returns ".", "a" and "a/b" for "a/b".
func foldersDownTo(subdir string) []string {
	folders := []string{"."}
	if subdir == "." {
		return folders
	}
	folder := ""
	for part := range strings.SplitSeq(subdir, string(filepath.Separator)) {
		folder = filepath.Join(folder, part)
		folders = append(folders, folder)
	}
	return folders
}

// ReadGuidance reads a text written for agents. It refuses files that hold secrets.
func (f *Files) ReadGuidance(name string) (string, error) {
	info, err := f.Stat(name)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() || f.HoldsSecret(name) {
		return "", errors.New("not a file with guidance")
	}
	file, err := f.Open(name)
	if err != nil {
		return "", err
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxGuidanceFile))
	if err != nil {
		return "", &fs.PathError{Op: "read", Path: name, Err: err}
	}
	return strings.TrimSpace(strings.ToValidUTF8(string(content), "")), nil
}
