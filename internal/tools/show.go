package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

// documentTypes are the files that people read, unlike source code.
var documentTypes = []string{".md", ".markdown", ".html", ".htm"}

func isDocument(name string) bool {
	return slices.Contains(documentTypes, strings.ToLower(filepath.Ext(name)))
}

// ShowFile puts a copy of a file in the conversation and in the library.
type ShowFile struct{}

// Spec implements Tool.
func (ShowFile) Spec() Spec {
	return Spec{
		Name:    "file_show",
		Summary: "Shows the user a file",
		Description: "Shows the user a copy of a project file in the conversation, with a preview: image, PDF, Markdown, HTML or text, up to 10 MB. " +
			"Use it for results made by a command, and after changing a document. New Markdown and HTML files made with fs_write already appear",
		Schema: json.RawMessage(`{"type":"object","properties":{"path":{"type":"string","description":"Path from the project folder"}},"required":["path"]}`),
	}
}

// Prepare implements Tool.
func (ShowFile) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Path string `json:"path"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	if arguments.Path == "" {
		return Call{}, errors.New("enter path")
	}
	return readCall(scope, "Show", arguments.Path, func(ctx context.Context, files *workspace.Files, name string) (string, error) {
		content, err := readForShowing(files, name)
		if err != nil {
			return "", err
		}
		if err := scope.Attach(ctx, filepath.Base(name), content); err != nil {
			return "", err
		}
		return "The user sees " + name + " in the conversation.", nil
	})
}

func readForShowing(files *workspace.Files, name string) ([]byte, error) {
	info, err := files.Stat(name)
	if err != nil {
		return nil, explainFileError(name, err)
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("%s is not a regular file", name)
	}
	file, err := files.Open(name)
	if err != nil {
		return nil, explainFileError(name, err)
	}
	defer file.Close()
	// One more byte than the limit is enough for Attach to refuse the file.
	content, err := io.ReadAll(io.LimitReader(file, domain.MaxAttachmentBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	return content, nil
}
