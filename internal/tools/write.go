package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/davimatosms/cubetrail/internal/diff"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const maxWrittenBytes = 1 << 20

var errChangedMeanwhile = errors.New("the file changed after the request, read it again and redo the change")

// writing makes the check of the current content and the replacement a single step.
var writing sync.Mutex

// FileChange is what the user sees before approving a write.
type FileChange struct {
	Path    string      `json:"path"`
	Created bool        `json:"created"`
	Diff    diff.Result `json:"diff"`
}

// fileState is the content of a file at a given moment.
type fileState struct {
	exists  bool
	content []byte
	mode    fs.FileMode
}

func (s fileState) sameAs(other fileState) bool {
	return s.exists == other.exists && bytes.Equal(s.content, other.content)
}

// readState reads a file that the tools can change, which has to be text.
func readState(files *workspace.Files, name string) (fileState, error) {
	state, err := readContent(files, name)
	if err == nil && (!utf8.Valid(state.content) || bytes.IndexByte(state.content, 0) >= 0) {
		return fileState{}, fmt.Errorf("%s is not a text file", name)
	}
	return state, err
}

func readContent(files *workspace.Files, name string) (fileState, error) {
	info, err := files.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) {
		return fileState{mode: 0o644}, nil
	}
	if err != nil {
		return fileState{}, explainFileError(name, err)
	}
	if !info.Mode().IsRegular() {
		return fileState{}, fmt.Errorf("%s is not a regular file", name) // Includes symbolic links.
	}
	if info.Size() > maxWrittenBytes {
		return fileState{}, fmt.Errorf("%s is too large to be changed", name)
	}
	content, err := files.ReadFile(name)
	if err != nil {
		return fileState{}, explainFileError(name, err)
	}
	return fileState{exists: true, content: content, mode: info.Mode().Perm()}, nil
}

// writeCall builds a call that replaces a file with the text returned by change.
func writeCall(scope Scope, name string, change func(current fileState) (string, error)) (Call, error) {
	return withFiles(scope, func(files *workspace.Files) (Call, error) {
		name, err := files.Relative(name)
		if err != nil {
			return Call{}, err
		}
		current, err := readState(files, name)
		if err != nil {
			return Call{}, err
		}
		updated, err := change(current)
		if err != nil {
			return Call{}, err
		}
		if len(updated) > maxWrittenBytes {
			return Call{}, errors.New("the content can have up to 1 MB")
		}
		if current.exists && updated == string(current.content) {
			return Call{}, errors.New("the file is already like this, nothing would change")
		}
		title := "Change " + name
		if !current.exists {
			title = "Create " + name
		}
		risk := RiskFollowsPolicy
		if files.HoldsSecret(name) {
			risk = RiskAlwaysAsk
		}
		return Call{
			Title: title, Action: domain.ActionWriteFiles, Risk: risk,
			Details: FileChange{Path: name, Created: !current.exists, Diff: diff.Compare(string(current.content), updated)},
			Run: func(ctx context.Context) (string, error) {
				return withFiles(scope, func(files *workspace.Files) (string, error) {
					if err := replaceFile(files, name, current, []byte(updated)); err != nil {
						return "", err
					}
					note := keepBackup(ctx, scope, files, name, current, fileState{exists: true, content: []byte(updated)}, true)
					if !current.exists && updated != "" && isDocument(name) && risk != RiskAlwaysAsk && scope.Attach != nil {
						if err := scope.Attach(ctx, filepath.Base(name), []byte(updated)); err != nil {
							return "Saved: " + name + ", but the user does not see a preview" + note, nil // The file is there, so this is not a failure.
						}
					}
					return "Saved: " + name + note, nil
				})
			},
		}, nil
	})
}

// replaceFile writes a temporary file and renames it, so that nobody sees half a file.
func replaceFile(files *workspace.Files, name string, expected fileState, content []byte) error {
	writing.Lock()
	defer writing.Unlock()
	current, err := readState(files, name)
	if err != nil {
		return err
	}
	if !current.sameAs(expected) {
		return errChangedMeanwhile
	}
	return saveContent(files, name, content, current.mode)
}

func saveContent(files *workspace.Files, name string, content []byte, mode fs.FileMode) error {
	folder := filepath.Dir(name)
	if err := files.MkdirAll(folder, 0o755); err != nil {
		return fmt.Errorf("create folder of %s: %w", name, err)
	}
	temporary := filepath.Join(folder, ".cubetrail-"+domain.NewID())
	if err := writeSynced(files, temporary, content, mode); err != nil {
		return errors.Join(fmt.Errorf("save %s: %w", name, err), files.Remove(temporary))
	}
	if err := files.Rename(temporary, name); err != nil {
		return errors.Join(fmt.Errorf("save %s: %w", name, err), files.Remove(temporary))
	}
	return nil
}

func writeSynced(files *workspace.Files, name string, content []byte, mode fs.FileMode) error {
	file, err := files.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(content)
	// Chmod again because the umask may have removed bits the original file had.
	return errors.Join(writeErr, file.Chmod(mode), file.Sync(), file.Close())
}

// WriteFile creates a file or replaces all of its content.
type WriteFile struct{}

// Spec implements Tool.
func (WriteFile) Spec() Spec {
	return Spec{
		Name:    "fs_write",
		Summary: "Creates a file or replaces all of its content. To change one part, prefer fs_edit",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"path":{"type":"string"},"content":{"type":"string","description":"Full content of the file"}},"required":["path","content"]}`),
		Core: true,
	}
}

// Prepare implements Tool.
func (WriteFile) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Path    string  `json:"path"`
		Content *string `json:"content"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	if arguments.Path == "" || arguments.Content == nil {
		return Call{}, errors.New("enter path and content")
	}
	return writeCall(scope, arguments.Path, func(fileState) (string, error) { return *arguments.Content, nil })
}

// EditFile replaces one excerpt of a file.
type EditFile struct{}

// Spec implements Tool.
func (EditFile) Spec() Spec {
	return Spec{
		Name:    "fs_edit",
		Summary: "Replaces one part of a file. The part must be identical to the file and appear only once",
		Schema: json.RawMessage(`{"type":"object","properties":{
			"path":{"type":"string"},
			"old_text":{"type":"string","description":"Current text, without the line numbers"},
			"new_text":{"type":"string","description":"New text"}},"required":["path","old_text","new_text"]}`),
		Core: true,
	}
}

// Prepare implements Tool.
func (EditFile) Prepare(_ context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		Path    string `json:"path"`
		OldText string `json:"old_text"`
		NewText string `json:"new_text"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	if arguments.Path == "" || arguments.OldText == "" {
		return Call{}, errors.New("enter path and old_text")
	}
	return writeCall(scope, arguments.Path, func(current fileState) (string, error) {
		if !current.exists {
			return "", fmt.Errorf("%s does not exist", arguments.Path)
		}
		switch strings.Count(string(current.content), arguments.OldText) {
		case 0:
			return "", errors.New("old_text was not found, read the file again")
		case 1:
			return strings.Replace(string(current.content), arguments.OldText, arguments.NewText, 1), nil
		default:
			return "", errors.New("old_text appears more than once, include more surrounding lines")
		}
	})
}
