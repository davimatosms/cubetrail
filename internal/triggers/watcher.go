// Package triggers finds out whether what a task watches has changed.
package triggers

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/apps"
	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/memory"
	"github.com/davimatosms/cubetrail/internal/workspace"
)

// Watcher reads what the triggers watch.
type Watcher struct {
	Store *memory.Store
	Apps  *apps.Manager
}

// Fingerprint returns a short text that changes when what the task watches changes.
func (w Watcher) Fingerprint(ctx context.Context, task domain.ScheduledTask) (string, error) {
	var content string
	var err error
	switch task.Trigger.Kind {
	case domain.TriggerProject:
		content, err = w.project(ctx)
	case domain.TriggerApp:
		content, err = w.Apps.Read(ctx, task.AgentID, task.Trigger)
	default:
		err = fmt.Errorf("unknown trigger %q", task.Trigger.Kind)
	}
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:]), nil
}

// project describes the last commit and what changed after it.
// shortcut: a change inside a file that git does not track yet is not seen, hash those files if that matters.
func (w Watcher) project(ctx context.Context) (string, error) {
	settings, err := w.Store.Settings(ctx)
	if err != nil {
		return "", err
	}
	if settings.ProjectDir == "" || !workspace.IsGitRepository(settings.ProjectDir) {
		return "", errors.New("the project folder must be a Git repository")
	}
	var content string
	for _, args := range [][]string{
		{"rev-parse", "HEAD"},
		{"diff", "HEAD", "--no-ext-diff", "--no-textconv", "--full-index"},
		{"ls-files", "--others", "--exclude-standard", "-z"},
	} {
		output, err := git.Run(ctx, settings.ProjectDir, args...)
		if err != nil {
			return "", err
		}
		content += output + "\x00"
	}
	return content, nil
}
