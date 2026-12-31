package memory

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// SnippetPart is a piece of the text around what was found.
type SnippetPart struct {
	Text    string `json:"text"`
	IsMatch bool   `json:"is_match"`
}

// FoundMessage is a message that contains every word of a search.
type FoundMessage struct {
	Position  int64              `json:"position"`
	ThreadID  string             `json:"thread_id"`
	Role      domain.MessageRole `json:"role"`
	Snippet   []SnippetPart      `json:"snippet"`
	CreatedAt time.Time          `json:"created_at"`
}

// These characters mark the matches. They cannot be typed, and a text that has them only gets a wrong highlight.
const matchStart, matchEnd = "\x02", "\x03"

// SearchMessages returns the latest messages that contain every word, or the beginning of it.
func (s *Store) SearchMessages(ctx context.Context, text string, limit int) ([]FoundMessage, error) {
	found := []FoundMessage{}
	query := searchQuery(text)
	if query == "" {
		return found, nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT m.position, m.thread_id, m.role, m.created_at, snippet(message_search, 0, ?, ?, '…', 16)
		FROM message_search JOIN messages m ON m.position = message_search.rowid
		WHERE message_search MATCH ? AND m.thread_id NOT IN (SELECT id FROM threads WHERE parent_id IS NOT NULL OR project_id IN (SELECT id FROM projects WHERE hidden = 1)) ORDER BY message_search.rowid DESC LIMIT ?`, matchStart, matchEnd, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search messages: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var message FoundMessage
		var createdAt int64
		var snippet string
		if err := rows.Scan(&message.Position, &message.ThreadID, &message.Role, &createdAt, &snippet); err != nil {
			return nil, fmt.Errorf("search messages: %w", err)
		}
		message.CreatedAt, message.Snippet = time.UnixMilli(createdAt).UTC(), splitSnippet(snippet)
		found = append(found, message)
	}
	return found, rows.Err()
}

// searchQuery quotes each word, so nothing the user types is read as a command of the search.
func searchQuery(text string) string {
	words := strings.FieldsFunc(text, func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsNumber(char) && !unicode.IsMark(char)
	})
	for index, word := range words {
		words[index] = `"` + word + `"*`
	}
	return strings.Join(words, " ")
}

func splitSnippet(snippet string) []SnippetPart {
	var parts []SnippetPart
	for index, piece := range strings.Split(snippet, matchStart) {
		match, rest, found := strings.Cut(piece, matchEnd)
		if index == 0 || !found {
			match, rest = "", piece
		}
		if match != "" {
			parts = append(parts, SnippetPart{Text: match, IsMatch: true})
		}
		if rest != "" {
			parts = append(parts, SnippetPart{Text: rest})
		}
	}
	return parts
}
