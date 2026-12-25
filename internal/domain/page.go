package domain

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Limits of a page. The content must fit in the context of the agent that updates it.
const (
	MaxPageTitle   = 80
	MaxPageContent = 100_000
)

// Page is a report in Markdown that the agents keep up to date.
type Page struct {
	ID      string
	Title   string
	Content string
	AgentID string // The last agent that saved it.
	// OwnerID and ThreadID lead to the conversation of the last update. They are empty when
	// it was deleted.
	OwnerID   string
	ThreadID  string
	UpdatedAt time.Time
}

// NewPage checks the text of a page. An empty id makes a new one.
func NewPage(id, title, content, agentID, threadID string, now time.Time) (Page, error) {
	title = strings.Join(strings.Fields(title), " ")
	if title == "" || utf8.RuneCountInString(title) > MaxPageTitle {
		return Page{}, &ValidationError{Field: "title", Message: "enter a title of up to 80 characters"}
	}
	if strings.TrimSpace(content) == "" || len(content) > MaxPageContent {
		return Page{}, &ValidationError{Field: "content", Message: "enter a content of up to 100 KB"}
	}
	if id == "" {
		id = NewID()
	}
	return Page{ID: id, Title: title, Content: content, AgentID: agentID, ThreadID: threadID, UpdatedAt: now}, nil
}
