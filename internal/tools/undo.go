package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

const noUndoNote = ". The user cannot undo this change, because the previous content was not saved"

// UndoEffect is what an undo does to a file.
type UndoEffect string

// Effects of an undo. The last two leave the file as it is.
const (
	UndoRestores  UndoEffect = "restore"
	UndoDeletes   UndoEffect = "delete"
	UndoRecreates UndoEffect = "recreate"
	UndoChanged   UndoEffect = "changed" // Something else changed the file after the answer.
	UndoNoCopy    UndoEffect = "no_copy"
)

// Changes reports whether the effect touches the file.
func (e UndoEffect) Changes() bool { return e != UndoChanged && e != UndoNoCopy }

func (s fileState) hash() string {
	if !s.exists {
		return ""
	}
	sum := sha256.Sum256(s.content)
	return hex.EncodeToString(sum[:])
}

// keepBackup saves how a file was, and returns a note for the model when that was not possible.
// The file already changed, so a failure here is not a failure of the tool.
func keepBackup(ctx context.Context, scope Scope, files *workspace.Files, name string, before, after fileState, isReadable bool) string {
	if scope.KeepBackup == nil {
		return ""
	}
	backup := domain.FileBackup{Dir: scope.Dir, Path: name}
	if isReadable && !files.HoldsSecret(name) {
		backup.HasCopy, backup.Content, backup.Mode = true, before.content, before.mode
		backup.BeforeHash, backup.AfterHash = before.hash(), after.hash()
	}
	if err := scope.KeepBackup(context.WithoutCancel(ctx), backup); err != nil {
		return noUndoNote
	}
	return ""
}

// InspectUndo tells what an undo would do to a file now.
func InspectUndo(backup domain.FileBackup) (UndoEffect, error) {
	return withFiles(Scope{Dir: backup.Dir}, func(files *workspace.Files) (UndoEffect, error) { return undoEffect(files, backup), nil })
}

func undoEffect(files *workspace.Files, backup domain.FileBackup) UndoEffect {
	if !backup.HasCopy {
		return UndoNoCopy
	}
	current, err := readContent(files, backup.Path)
	switch {
	case err != nil || backup.Interrupted || current.hash() != backup.AfterHash:
		return UndoChanged
	case backup.BeforeHash == "":
		return UndoDeletes
	case !current.exists:
		return UndoRecreates
	}
	return UndoRestores
}

// Undo puts a file back to how it was, unless something else changed it.
func Undo(backup domain.FileBackup) (UndoEffect, error) {
	return withFiles(Scope{Dir: backup.Dir}, func(files *workspace.Files) (UndoEffect, error) {
		writing.Lock()
		defer writing.Unlock()
		effect := undoEffect(files, backup)
		switch {
		case !effect.Changes():
			return effect, nil
		case effect == UndoDeletes:
			if err := files.Remove(backup.Path); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return effect, fmt.Errorf("delete %s: %w", backup.Path, err)
			}
			return effect, nil
		}
		return effect, saveContent(files, backup.Path, backup.Content, backup.Mode)
	})
}
