package orchestrator

import (
	"context"
	"fmt"
	"strings"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/tools"
)

// UndoAnswer puts the files that an answer changed back to how they were. Files that something
// else changed later stay as they are.
func (r *Runner) UndoAnswer(ctx context.Context, threadID, answerID string) error {
	return r.WhileIdle(threadID, func() error {
		backups, err := r.Store.FileBackups(ctx, threadID, answerID)
		if err != nil {
			return err
		}
		ctx = context.WithoutCancel(ctx) // From here on, files change.
		outcomes := map[int64]domain.UndoOutcome{}
		var restored []string
		for _, backup := range backups {
			effect, err := tools.Undo(backup)
			if err != nil {
				r.Logger.Warn("file was not undone", "thread_id", threadID, "error", err)
			}
			outcomes[backup.ID] = domain.UndoKept
			if err == nil && effect.Changes() {
				outcomes[backup.ID] = domain.UndoRestored
				restored = append(restored, backup.Path)
			}
		}
		if len(restored) == 0 {
			return fmt.Errorf("%w: no file can go back", domain.ErrConflict)
		}
		if err := r.Store.FinishUndo(ctx, outcomes); err != nil {
			return err
		}
		// Without an agent, the event is something the user did, and the agents read it too.
		return r.appendMessage(ctx, domain.Message{
			ThreadID: threadID, Role: domain.RoleEvent, Status: domain.StatusComplete, Content: "Changes undone in " + strings.Join(restored, ", "),
		})
	})
}
