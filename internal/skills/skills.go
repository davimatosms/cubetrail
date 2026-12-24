// Package skills keeps the guides that teach agents how to do certain tasks. Each one is a
// folder with a SKILL.md, the format other coding agents already read.
package skills

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const (
	guideName      = "SKILL.md"
	maxName        = 64
	maxDescription = 1024
	maxSteps       = 64 << 10
)

// projectFolders are the ones other coding agents already use.
var projectFolders = []string{".claude/skills", ".agents/skills"}

// Skill is one guide.
type Skill struct {
	Name        string
	Description string // When to use it.
	Steps       string
	Origin      string // The folder of the project. Empty for the ones of the user.
}

// Library finds the skills of the user and of the project.
type Library struct {
	store *memory.Store
	dir   string
	mu    sync.Mutex // Held while the files of the user change.
}

// Open returns the library that keeps the skills of the user in dir.
func Open(store *memory.Store, dir string) (*Library, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("prepare the folder of skills: %w", err)
	}
	return &Library{store: store, dir: dir}, nil
}

// All returns the skills of the user and then the ones of the project, each sorted by name.
// The user's wins when both have the same name. Without projectDir there are only the user's.
func (l *Library) All(ctx context.Context, projectDir string) ([]Skill, error) {
	own, err := workspace.OpenFiles(l.dir)
	if err != nil {
		return nil, err
	}
	defer own.Close()
	found := readFolder(own, ".", "")
	if projectDir == "" {
		return found, nil
	}
	project, _, err := workspace.OpenRepository(ctx, projectDir)
	if errors.Is(err, fs.ErrNotExist) {
		return found, nil // The folder was moved, which the settings already tell.
	}
	if err != nil {
		return nil, err
	}
	defer project.Close()

	var shared []Skill
	for _, folder := range projectFolders {
		for _, skill := range readFolder(project, folder, folder) {
			isSame := func(other Skill) bool { return other.Name == skill.Name }
			if !slices.ContainsFunc(found, isSame) && !slices.ContainsFunc(shared, isSame) {
				shared = append(shared, skill)
			}
		}
	}
	slices.SortFunc(shared, func(a, b Skill) int { return cmp.Compare(a.Name, b.Name) })
	return append(found, shared...), nil
}

// For returns the skills that an agent may use while it works in dir.
func (l *Library) For(ctx context.Context, agentID, dir string) ([]Skill, error) {
	all, err := l.All(ctx, dir)
	if err != nil {
		return nil, err
	}
	disabled, err := l.store.DisabledSkills(ctx)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(skill Skill) bool { return slices.Contains(disabled[skill.Name], agentID) }), nil
}

// Create saves a new skill of the user.
func (l *Library) Create(skill Skill) error {
	if err := skill.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	err := os.Mkdir(filepath.Join(l.dir, skill.Name), 0o700)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("skill %q: %w", skill.Name, domain.ErrConflict)
	}
	if err != nil {
		return fmt.Errorf("save skill: %w", err)
	}
	return l.write(skill)
}

// Update replaces the text of a skill of the user.
func (l *Library) Update(skill Skill) error {
	if err := skill.Validate(); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.requireOwn(skill.Name); err != nil {
		return err
	}
	return l.write(skill)
}

// Delete removes the folder of a skill of the user and forgets who could use it.
func (l *Library) Delete(ctx context.Context, name string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if err := l.requireOwn(name); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(l.dir, name)); err != nil {
		return fmt.Errorf("delete skill: %w", err)
	}
	return l.store.DisableSkill(ctx, name, nil)
}

// requireOwn also keeps names such as ".." away from the disk.
func (l *Library) requireOwn(name string) error {
	if name != "" && domain.Slugify(name) == name {
		if _, err := os.Stat(filepath.Join(l.dir, name, guideName)); err == nil {
			return nil
		}
	}
	return fmt.Errorf("skill %q: %w", name, domain.ErrNotFound)
}

// write must run with the lock held. Readers see either the old or the new text.
// shortcut: fields of the header other than name and description are lost, until a skill of the user needs them.
func (l *Library) write(skill Skill) error {
	description, err := json.Marshal(oneLine(skill.Description)) // Also valid YAML.
	if err != nil {
		return fmt.Errorf("save skill: %w", err)
	}
	file := filepath.Join(l.dir, skill.Name, guideName)
	text := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n\n%s\n", skill.Name, description, strings.TrimSpace(skill.Steps))
	if err := os.WriteFile(file+".tmp", []byte(text), 0o600); err != nil {
		return fmt.Errorf("save skill: %w", err)
	}
	if err := os.Rename(file+".tmp", file); err != nil {
		return fmt.Errorf("save skill: %w", err)
	}
	return nil
}

// Validate checks what a skill of the user needs.
func (skill Skill) Validate() error {
	fail := func(field, message string) error { return &domain.ValidationError{Field: field, Message: message} }
	switch {
	case skill.Name == "" || domain.Slugify(skill.Name) != skill.Name || len(skill.Name) > maxName:
		return fail("name", "use up to 64 lowercase letters, numbers and hyphens, such as release-notes")
	case strings.TrimSpace(skill.Description) == "":
		return fail("description", "tell when to use it")
	case utf8.RuneCountInString(skill.Description) > maxDescription:
		return fail("description", "use up to 1024 characters")
	case strings.TrimSpace(skill.Steps) == "":
		return fail("steps", "write the steps")
	case len(skill.Steps) > maxSteps:
		return fail("steps", "the text can have up to 64 KB")
	}
	return nil
}

// readFolder skips what is not a skill, so one bad folder does not hide the others.
func readFolder(files *workspace.Files, folder, origin string) []Skill {
	entries, err := fs.ReadDir(files.FS(), folder)
	if err != nil {
		return nil
	}
	skills := []Skill{}
	for _, entry := range entries {
		text, err := files.ReadGuidance(filepath.FromSlash(path.Join(folder, entry.Name(), guideName)))
		if err != nil || text == "" {
			continue
		}
		description, steps := parse(text)
		skills = append(skills, Skill{Name: oneLine(entry.Name()), Description: description, Steps: steps, Origin: origin})
	}
	return skills
}

// parse reads the description from the header and returns what follows it.
// shortcut: it understands only text values, quoted or not, on one or more lines. Use a YAML library if other fields matter.
func parse(text string) (description, steps string) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	rest, hasHeader := strings.CutPrefix(text, "---\n")
	header, body, isClosed := strings.Cut(rest, "\n---")
	if !hasHeader || !isClosed {
		return "", text
	}
	isDescription := false
	var value []string
	for line := range strings.SplitSeq(header, "\n") {
		if strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") {
			if isDescription {
				value = append(value, line)
			}
			continue
		}
		var first string
		if first, isDescription = strings.CutPrefix(line, "description:"); isDescription {
			value = []string{first}
		}
	}
	return unquote(oneLine(strings.Join(value, " "))), strings.TrimSpace(strings.TrimLeft(body, "-"))
}

func unquote(value string) string {
	for _, block := range []string{">-", "|-", ">+", "|+", ">", "|"} {
		if text, isBlock := strings.CutPrefix(value, block+" "); isBlock {
			return text
		}
	}
	var decoded string
	if json.Unmarshal([]byte(value), &decoded) == nil {
		return decoded
	}
	if len(value) > 1 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	}
	return value
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }
