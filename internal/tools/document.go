package tools

import (
	"errors"
	"strings"

	"github.com/davimatosms/cubetrail/internal/workspace"
)

var (
	// ErrDocumentExists means that saving would replace a text that the user did not agree to lose.
	ErrDocumentExists = errors.New("the project already has this file")
	// ErrInvalidDocument means that the text is empty or too large.
	ErrInvalidDocument = errors.New("the text must have between 1 byte and 1 MB")
)

// SaveDocument writes a text that the user reviewed in the folder dir. It only replaces a file
// with another content when replace is true.
func SaveDocument(dir, name, content string, replace bool) error {
	if strings.TrimSpace(content) == "" || len(content) > maxWrittenBytes {
		return ErrInvalidDocument
	}
	_, err := withFiles(Scope{Dir: dir}, func(files *workspace.Files) (struct{}, error) {
		current, err := readState(files, name)
		if err != nil {
			return struct{}{}, err
		}
		if current.exists && string(current.content) == content {
			return struct{}{}, nil
		}
		if current.exists && !replace {
			return struct{}{}, ErrDocumentExists
		}
		return struct{}{}, replaceFile(files, name, current, []byte(content))
	})
	return err
}
