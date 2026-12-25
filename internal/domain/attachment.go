package domain

import (
	"bytes"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	// MaxAttachmentBytes is the limit of one file.
	MaxAttachmentBytes = 10 << 20
	// MaxAttachments is how many files a message can have.
	MaxAttachments = 10

	maxAttachmentName = 200

	// MediaTypePDF and MediaTypeText are the accepted types that are not images.
	MediaTypePDF  = "application/pdf"
	MediaTypeText = "text/plain"
)

// imageTypes are the ones every provider with vision accepts.
var imageTypes = []string{"image/png", "image/jpeg", "image/gif", "image/webp"}

// Attachment describes a file sent by the user.
type Attachment struct {
	ID        string    `json:"id"`
	ThreadID  string    `json:"-"`
	Name      string    `json:"name"`
	MediaType string    `json:"media_type"`
	Size      int       `json:"size"`
	CreatedAt time.Time `json:"-"`
}

// CreatedFile is a file that an agent showed, and the conversation where it is.
type CreatedFile struct {
	Attachment
	Position int64 // Grows with time.
	AgentID  string
	// OwnerID and ConversationID lead to the conversation that the user opens, also when a
	// subtask or a guest made the file.
	OwnerID        string
	ConversationID string
}

// IsImage says whether the file is a picture.
func (a Attachment) IsImage() bool { return slices.Contains(imageTypes, a.MediaType) }

// NewAttachment validates a file. The type comes from the content, never from its name.
func NewAttachment(threadID, name string, content []byte, now time.Time) (Attachment, error) {
	name = strings.TrimSpace(strings.Map(func(char rune) rune {
		if unicode.IsControl(char) {
			return -1
		}
		return char
	}, filepath.Base(strings.ToValidUTF8(name, ""))))
	switch {
	case name == "" || name == "." || utf8.RuneCountInString(name) > maxAttachmentName:
		return Attachment{}, invalid("name", "the file needs a name with up to 200 characters")
	case len(content) == 0:
		return Attachment{}, invalid("content", name+" is empty")
	case len(content) > MaxAttachmentBytes:
		return Attachment{}, invalid("content", name+" is larger than 10 MB")
	}
	mediaType := http.DetectContentType(content)
	switch {
	case slices.Contains(imageTypes, mediaType), mediaType == MediaTypePDF:
	case utf8.Valid(content) && !bytes.ContainsRune(content, 0):
		mediaType = MediaTypeText
	default:
		return Attachment{}, invalid("content", name+" can't be read. Send images, PDF or text")
	}
	return Attachment{ID: NewID(), ThreadID: threadID, Name: name, MediaType: mediaType, Size: len(content), CreatedAt: now}, nil
}
