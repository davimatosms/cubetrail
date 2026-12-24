package memory

import (
	"embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/davimatosms/cubetrail/internal/domain"
)

//go:embed souls/*.md
var defaultSouls embed.FS

const maxIdentityBytes = 32 << 10

// IdentityFile is one of the documents that shape an agent.
type IdentityFile string

const (
	SoulFile   IdentityFile = "SOUL.md"   // Instructions written by the user.
	MemoryFile IdentityFile = "MEMORY.md" // What the agent learned.
)

// IdentityStore keeps the identity files of each agent in <root>/<slug>/.
// os.Root keeps every access inside the folder, even through symbolic links.
type IdentityStore struct {
	root *os.Root
	mu   sync.Mutex // Serializes writes, so that updates do not overwrite each other.
}

// OpenIdentityStore creates the folder when needed.
func OpenIdentityStore(path string) (*IdentityStore, error) {
	if err := os.MkdirAll(path, 0o700); err != nil {
		return nil, fmt.Errorf("create agents folder: %w", err)
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, fmt.Errorf("open agents folder: %w", err)
	}
	return &IdentityStore{root: root}, nil
}

// RenameInitialTeam moves the folders of agents that migration 0011 gave an English slug,
// so that edited instructions and memories follow them.
func (s *IdentityStore) RenameInitialTeam(agents []domain.Agent) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, agent := range agents {
		isRenamed := agent.ID == "arquiteto" && agent.Slug == "architect" || agent.ID == "revisor" && agent.Slug == "reviewer"
		if !isRenamed {
			continue
		}
		if _, err := s.root.Stat(agent.Slug); !errors.Is(err, fs.ErrNotExist) {
			continue // Already moved.
		}
		if err := s.root.Rename(agent.ID, agent.Slug); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("rename agent folder: %w", err)
		}
	}
	return nil
}

// Close releases the folder.
func (s *IdentityStore) Close() error { return s.root.Close() }

// Read returns the content of a file. A missing SOUL.md of the initial team falls back to
// the text that ships with CubeTrail; any other missing file is empty.
func (s *IdentityStore) Read(slug string, file IdentityFile) (string, error) {
	if err := checkSlug(slug); err != nil {
		return "", err
	}
	handle, err := s.root.Open(slug + "/" + string(file))
	if errors.Is(err, fs.ErrNotExist) {
		if file == SoulFile {
			content, _ := defaultSouls.ReadFile("souls/" + slug + ".md") // Absent for custom agents.
			return strings.TrimSpace(string(content)), nil
		}
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", file, err)
	}
	defer handle.Close()
	content, err := io.ReadAll(io.LimitReader(handle, maxIdentityBytes+1))
	if err != nil {
		return "", fmt.Errorf("read %s: %w", file, err)
	}
	// The user may also edit the file outside the app.
	return string(content), validateIdentity(string(content))
}

// Write replaces the content of a file. Readers see either the old or the new text.
func (s *IdentityStore) Write(slug string, file IdentityFile, content string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.write(slug, file, content)
}

// write must run with the lock held.
func (s *IdentityStore) write(slug string, file IdentityFile, content string) error {
	if err := checkSlug(slug); err != nil {
		return err
	}
	if err := validateIdentity(content); err != nil {
		return err
	}
	if err := s.root.MkdirAll(slug, 0o700); err != nil {
		return fmt.Errorf("save %s: %w", file, err)
	}
	path := slug + "/" + string(file)
	temporary := path + ".tmp"
	if err := s.root.WriteFile(temporary, []byte(content), 0o600); err != nil {
		return fmt.Errorf("save %s: %w", file, err)
	}
	if err := s.root.Rename(temporary, path); err != nil {
		return fmt.Errorf("save %s: %w", file, err)
	}
	return nil
}

// AppendMemory adds one note to the end of the agent's memory.
func (s *IdentityStore) AppendMemory(slug, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.Read(slug, MemoryFile)
	if err != nil {
		return err
	}
	if current = strings.TrimRight(current, "\n"); current != "" {
		current += "\n"
	}
	return s.write(slug, MemoryFile, current+"- "+note+"\n")
}

// Remove deletes every identity file of an agent, so that a future agent with the same
// name does not inherit its memory.
func (s *IdentityStore) Remove(slug string) error {
	if err := checkSlug(slug); err != nil {
		return err
	}
	if err := s.root.RemoveAll(slug); err != nil {
		return fmt.Errorf("remove agent files: %w", err)
	}
	return nil
}

func validateIdentity(content string) error {
	if len(content) > maxIdentityBytes {
		return &domain.ValidationError{Field: "content", Message: "the text can have up to 32 KB"}
	}
	if !utf8.ValidString(content) {
		return &domain.ValidationError{Field: "content", Message: "the text must be in UTF-8"}
	}
	return nil
}

func checkSlug(slug string) error {
	if slug == "" || domain.Slugify(slug) != slug {
		return fmt.Errorf("invalid agent identifier: %q", slug)
	}
	return nil
}
