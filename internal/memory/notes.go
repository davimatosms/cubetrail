package memory

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// SharedSlug is where the memory of the whole team is kept for the first project. The other
// projects add their ID to it. No agent can have a slug like these.
const SharedSlug = "_shared"

const (
	notePrefix  = "- "
	topicPrefix = "## "
)

// SaveNote adds a note to the memory of an agent, or of the team, under a topic when there
// is one. With replaces, the new note takes the place of the old one.
func (s *IdentityStore) SaveNote(slug, topic, note, replaces string) error {
	return s.changeMemory(slug, func(lines []string) ([]string, error) {
		if replaces != "" {
			var err error
			if lines, err = removeNote(lines, replaces); err != nil {
				return nil, err
			}
		}
		return addNote(lines, topic, note), nil
	})
}

// ForgetNote removes a note from the memory of an agent, or of the team.
func (s *IdentityStore) ForgetNote(slug, note string) error {
	return s.changeMemory(slug, func(lines []string) ([]string, error) { return removeNote(lines, note) })
}

func (s *IdentityStore) changeMemory(slug string, change func([]string) ([]string, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.Read(slug, MemoryFile)
	if err != nil {
		return err
	}
	var lines []string
	if current = strings.TrimSpace(current); current != "" {
		lines = strings.Split(current, "\n")
	}
	if lines, err = change(lines); err != nil {
		return err
	}
	content := strings.TrimSpace(strings.Join(lines, "\n"))
	if content != "" {
		content += "\n"
	}
	return s.write(slug, MemoryFile, content)
}

// addNote puts the note at the end of its topic, which starts at a "## " line. Notes
// without a topic come before all topics.
func addNote(lines []string, topic, note string) []string {
	line := notePrefix + note
	if slices.Contains(lines, line) {
		return lines
	}
	start := 0
	if topic != "" {
		heading := slices.IndexFunc(lines, func(line string) bool {
			name, isTopic := strings.CutPrefix(line, topicPrefix)
			return isTopic && strings.EqualFold(strings.TrimSpace(name), topic)
		})
		if heading < 0 {
			return append(lines, "", topicPrefix+topic, "", line)
		}
		start = heading + 1
	}
	end := topicEnd(lines, start)
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	added := []string{line}
	if end == start && start > 0 {
		added = []string{"", line}
	}
	if end == 0 && len(lines) > 0 && lines[0] != "" {
		added = []string{line, ""}
	}
	return slices.Insert(lines, end, added...)
}

// removeNote accepts part of the note, as long as it matches only one.
func removeNote(lines []string, note string) ([]string, error) {
	note = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(note), notePrefix))
	found := -1
	for index, line := range lines {
		text, isNote := strings.CutPrefix(strings.ToLower(strings.TrimSpace(line)), notePrefix)
		if isNote && text == note {
			found = index
			break
		}
		if isNote && strings.Contains(text, note) {
			if found >= 0 {
				return nil, errors.New("more than one note matches, send the whole note")
			}
			found = index
		}
	}
	if found < 0 {
		return nil, fmt.Errorf("this memory has no note like %q. Copy the note as it is written, and use shared only for the memory of the whole team", note)
	}
	lines = slices.Delete(lines, found, found+1)

	// A topic without notes would only take space.
	heading := found - 1
	for heading >= 0 && strings.TrimSpace(lines[heading]) == "" {
		heading--
	}
	if heading >= 0 && strings.HasPrefix(lines[heading], topicPrefix) {
		if end := topicEnd(lines, heading+1); strings.TrimSpace(strings.Join(lines[heading+1:end], "")) == "" {
			lines = slices.Delete(lines, heading, end)
		}
	}
	return lines, nil
}

func topicEnd(lines []string, start int) int {
	for index := start; index < len(lines); index++ {
		if strings.HasPrefix(lines[index], topicPrefix) {
			return index
		}
	}
	return len(lines)
}
