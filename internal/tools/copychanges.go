package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

// CopyChanges is what a subtask did in its isolated copy.
type CopyChanges struct {
	Files      []CommittedFile
	HasSecrets bool
	patch      string
}

// ReadCopyChanges compares the copy, commits included, with the point where it left the
// folder of the conversation. Files ignored by git are not part of it.
func ReadCopyChanges(ctx context.Context, copyDir, dir string) (CopyChanges, error) {
	head, err := git.Run(ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		return CopyChanges{}, err
	}
	base, err := git.Run(ctx, copyDir, "merge-base", "HEAD", strings.TrimSpace(head))
	if err != nil {
		return CopyChanges{}, err
	}
	for _, args := range [][]string{{"reset", "--soft", strings.TrimSpace(base)}, {"add", "--all", "--", "."}} {
		if _, err := git.Run(ctx, copyDir, args...); err != nil {
			return CopyChanges{}, err
		}
	}
	patch, err := git.Run(ctx, copyDir, "diff", "--cached", "--binary", "--relative", "--no-renames", "--no-color", "--no-ext-diff", "--no-textconv", "--src-prefix=a/", "--dst-prefix=b/", "HEAD")
	if err != nil || patch == "" {
		return CopyChanges{}, err
	}
	return withFiles(Scope{Dir: copyDir}, func(files *workspace.Files) (CopyChanges, error) {
		changed, err := changedFiles(ctx, copyDir, files, []string{"."})
		return CopyChanges{
			Files: changed, patch: patch,
			HasSecrets: slices.ContainsFunc(changed, func(file CommittedFile) bool { return files.HoldsSecret(file.Path) }),
		}, err
	})
}

// BringChangesDetails is what the user sees before the work of a subtask enters the project.
type BringChangesDetails struct {
	Subtask string          `json:"subtask"`
	Files   []CommittedFile `json:"files"`
}

// BringChanges applies to the folder of the conversation what a subtask did in its copy.
type BringChanges struct {
	// Copy returns the title of the subtask and the folder of its copy.
	Copy func(ctx context.Context, conversationID, subtaskID string) (title, dir string, err error)
	// Discard deletes the copy, whose changes are already in the project.
	Discard func(ctx context.Context, subtaskID string) error
}

// Spec implements Tool.
func (BringChanges) Spec() Spec {
	return Spec{
		Name:        "subtask_apply",
		Summary:     "Applies to the project what a subtask changed in its isolated copy",
		Description: "Applies to the project what a subtask with writes changed in its isolated copy, without a commit. Nothing is applied when it conflicts with the project",
		Schema:      json.RawMessage(`{"type":"object","properties":{"id":{"type":"string","description":"The id in the report of the subtask"}},"required":["id"]}`),
	}
}

// Prepare implements Tool.
func (t BringChanges) Prepare(ctx context.Context, scope Scope, raw json.RawMessage) (Call, error) {
	arguments, err := decodeArguments[struct {
		ID string `json:"id"`
	}](raw)
	if err != nil {
		return Call{}, err
	}
	if scope.Dir == "" {
		return Call{}, ErrNoProject
	}
	title, copyDir, err := t.Copy(ctx, scope.ThreadID, arguments.ID)
	if err != nil {
		return Call{}, err
	}
	changes, err := ReadCopyChanges(ctx, copyDir, scope.Dir)
	if err != nil {
		return Call{}, err
	}
	if len(changes.Files) == 0 {
		return Call{}, fmt.Errorf("the subtask %q changed nothing", title)
	}
	risk := RiskFollowsPolicy
	if changes.HasSecrets {
		risk = RiskAlwaysAsk
	}
	return Call{
		Title: fmt.Sprintf("Apply the changes of %q", title), Action: domain.ActionWriteFiles, Risk: risk,
		Details: BringChangesDetails{Subtask: title, Files: changes.Files},
		Run: func(ctx context.Context) (string, error) {
			writing.Lock()
			defer writing.Unlock()
			before, err := readAll(scope, changes.Files)
			if err != nil {
				return "", err
			}
			if _, err := git.RunWithInput(ctx, scope.Dir, changes.patch, "apply", "--whitespace=nowarn", "-"); err != nil {
				return "", fmt.Errorf("nothing was applied, because it does not fit the current files. The copy is still in %s: %w", copyDir, err)
			}
			result := fmt.Sprintf("Applied %d files", len(changes.Files)) + keepBackups(ctx, scope, changes.Files, before) + "."
			if err := t.Discard(ctx, arguments.ID); err != nil {
				result += " The copy could not be removed: " + err.Error()
			}
			return result, nil
		},
	}, nil
}

type readFile struct {
	fileState
	isReadable bool
}

// readAll reads the files as they are now. The ones that are not regular or too large have no copy.
func readAll(scope Scope, changed []CommittedFile) ([]readFile, error) {
	return withFiles(scope, func(files *workspace.Files) ([]readFile, error) {
		states := make([]readFile, len(changed))
		for i, file := range changed {
			state, err := readContent(files, file.Path)
			states[i] = readFile{state, err == nil}
		}
		return states, nil
	})
}

func keepBackups(ctx context.Context, scope Scope, changed []CommittedFile, before []readFile) string {
	after, err := readAll(scope, changed)
	if err != nil {
		return noUndoNote
	}
	note, err := withFiles(scope, func(files *workspace.Files) (note string, _ error) {
		for i, file := range changed {
			if failed := keepBackup(ctx, scope, files, file.Path, before[i].fileState, after[i].fileState, before[i].isReadable && after[i].isReadable); failed != "" {
				note = failed
			}
		}
		return note, nil
	})
	if err != nil {
		return noUndoNote
	}
	return note
}
