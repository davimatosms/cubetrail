package workspace

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"
)

// ErrOutside means a path leaves the folder the agent may touch.
var ErrOutside = errors.New("the path is outside the project folder")

// Files gives access to the files of one folder. os.Root refuses any path that leaves it,
// including through "..", and symbolic links.
type Files struct {
	*os.Root
	dir string
}

// OpenFiles opens the folder. The caller must close it.
func OpenFiles(dir string) (*Files, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open project folder: %w", err)
	}
	return &Files{Root: root, dir: dir}, nil
}

// Relative converts what the model wrote into a clean path inside the folder. Models often
// send absolute paths, which are fine as long as they stay inside.
func (f *Files) Relative(name string) (string, error) {
	if name == "" {
		return ".", nil
	}
	if filepath.IsAbs(name) {
		relative, err := filepath.Rel(f.dir, name)
		if err != nil {
			return "", ErrOutside
		}
		name = relative
	}
	name = filepath.Clean(name)
	if !filepath.IsLocal(name) {
		return "", ErrOutside
	}
	return name, nil
}

// HoldsSecret reports whether a file probably contains credentials. It also checks where a
// symbolic link leads, so that an innocent name cannot hide one.
func (f *Files) HoldsSecret(name string) bool {
	if isSecretPath(name) {
		return true
	}
	resolved, err := filepath.EvalSymlinks(filepath.Join(f.dir, name))
	if err != nil {
		return false // Missing files hold nothing.
	}
	base, err := filepath.EvalSymlinks(f.dir)
	if err != nil {
		return true
	}
	relative, err := filepath.Rel(base, resolved)
	return err != nil || isSecretPath(relative)
}

var (
	secretNames      = []string{".git", ".netrc", ".npmrc", ".pypirc", ".git-credentials", "credentials", "credentials.json", "secrets.json", "secrets.yml", "secrets.yaml"}
	secretPatterns   = []string{".env", ".env.*", "*.pem", "*.key", "*.p12", "*.pfx", "*.keystore", "*.jks", "id_rsa*", "id_ed25519*", "id_ecdsa*"}
	harmlessPatterns = []string{".env.example", ".env.sample", ".env.template", "*.pub"}
	secretFolders    = []string{".git", ".ssh", ".aws", ".gnupg"}
)

// isSecretPath ignores case because macOS does.
func isSecretPath(name string) bool {
	parts := strings.Split(strings.ToLower(filepath.ToSlash(name)), "/")
	base := parts[len(parts)-1]
	for _, folder := range parts[:len(parts)-1] {
		if matchesAny(folder, secretFolders) {
			return true
		}
	}
	return !matchesAny(base, harmlessPatterns) && (matchesAny(base, secretNames) || matchesAny(base, secretPatterns))
}

// skippedGit finds the options that keep a search out of .git. They are common and read nothing.
var skippedGit = regexp.MustCompile(`(--exclude(-dir)?=|(!|-not)\s+-(path|name)\s+|!)['"]?(\./|\*/|\*\*/)?\.git(/\*{0,2})?['"]?(\s|$|[;|&)])` +
	`|-path\s+['"]?(\./|\*/)?\.git['"]?\s+-prune\b|--exclude-dir=\{[\w.,-]*\}`)

// MentionsSecret reports whether a command names a file that HoldsSecret would recognize, also
// inside quotes, options and code. A name that the command builds or hides is not found.
func MentionsSecret(command string) bool {
	words := strings.FieldsFunc(skippedGit.ReplaceAllString(command, " "), func(char rune) bool {
		return unicode.IsSpace(char) || strings.ContainsRune("\"'`\\;&|<>(){}[]=@,:$!#", char)
	})
	for _, word := range words {
		// The shell completes a name such as .env*.
		if isSecretPath(word) || isSecretPath(strings.TrimRight(word, "*?")) {
			return true
		}
	}
	return false
}

func matchesAny(name string, patterns []string) bool {
	for _, pattern := range patterns {
		if matched, _ := path.Match(pattern, name); matched {
			return true
		}
	}
	return false
}

// skippedFolders hold generated content that only wastes the agent's attention.
var skippedFolders = []string{".git", "node_modules", "vendor", "dist", "build", ".venv", "__pycache__", ".next", "target"}

// WalkSource visits the regular files a person would call source: it skips generated
// folders, symbolic links and files that hold secrets.
func (f *Files) WalkSource(start string, visit func(name string) error) error {
	return fs.WalkDir(f.FS(), filepath.ToSlash(start), func(name string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil && name == start:
			return err
		case err != nil:
			return nil // One unreadable folder does not spoil the search.
		case entry.IsDir() && name != start && matchesAny(entry.Name(), skippedFolders):
			return fs.SkipDir
		case !entry.Type().IsRegular() || isSecretPath(name):
			return nil
		}
		return visit(name)
	})
}
