package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
	"github.com/davimatosms/cubetrail/internal/events"
	"github.com/davimatosms/cubetrail/internal/git"
	"github.com/davimatosms/cubetrail/internal/models"
	"github.com/davimatosms/cubetrail/internal/tools"
)

const (
	maxParallelSubtasks = 4
	maxSubtasksPerTurn  = 12
)

const subtaskInstructions = "This is one part of a larger task, done at the same time as others. You see only this message, and nobody answers questions. Do only this part and end with a complete report, because it is all that the agent who asked will read."

type subtaskRequest struct {
	Title  string `json:"title"`
	Prompt string `json:"prompt"`
	Writes bool   `json:"writes"`

	agent        domain.Agent
	instructions string
}

// splitWork does up to four parts of the work at the same time. A part cannot split again.
type splitWork struct {
	runner     *Runner
	complexity models.Complexity
	settings   domain.Settings
	limits     *guard
}

func (r *Runner) subtaskTools(complexity models.Complexity, settings domain.Settings, limits *guard) []tools.Tool {
	return []tools.Tool{
		splitWork{runner: r, complexity: complexity, settings: settings, limits: limits},
		askAgent{splitWork{runner: r, complexity: complexity, settings: settings, limits: limits}},
		tools.BringChanges{
			Copy: func(ctx context.Context, conversationID, subtaskID string) (string, string, error) {
				return r.subtaskCopy(ctx, conversationID, subtaskID, settings)
			},
			Discard: func(ctx context.Context, subtaskID string) error { return r.Worktrees.Remove(ctx, subtaskID, true) },
		},
	}
}

func (r *Runner) subtaskCopy(ctx context.Context, conversationID, subtaskID string, settings domain.Settings) (title, dir string, err error) {
	thread, err := r.Store.Thread(ctx, subtaskID)
	if err != nil || thread.ParentID != conversationID {
		return "", "", fmt.Errorf("subtask %q: %w", subtaskID, domain.ErrNotFound)
	}
	if _, err := r.Store.Worktree(ctx, thread.ID); err != nil { // Dir would create a new copy.
		return "", "", fmt.Errorf("the subtask %q has no changes to apply: %w", thread.Title, err)
	}
	dir, err = r.Worktrees.Dir(ctx, thread, settings.ProjectDir)
	return thread.Title, dir, err
}

// Spec implements tools.Tool.
func (splitWork) Spec() tools.Spec {
	return tools.Spec{
		Name:        "subtasks_run",
		Summary:     "Does independent parts of the work at the same time",
		Description: "Does up to 4 independent parts of the work at the same time and returns the report of each one. Use it to investigate or change separate places. The parts see nothing of this conversation. By default they only read the project. With writes, a part works in an isolated copy that starts at the last commit, and you bring its changes with subtask_apply",
		Schema: json.RawMessage(`{"type":"object","properties":{"tasks":{"type":"array","minItems":1,"maxItems":4,"items":{"type":"object","properties":{
			"title":{"type":"string","description":"Short, in the user's language"},
			"prompt":{"type":"string","description":"Everything the part needs to know: goal, files, limits and what to report"},
			"writes":{"type":"boolean","description":"The part changes files"}},"required":["title","prompt"]}}},"required":["tasks"]}`),
	}
}

// Prepare implements tools.Tool. What each part does still follows the permissions of the agent.
func (t splitWork) Prepare(_ context.Context, scope tools.Scope, raw json.RawMessage) (tools.Call, error) {
	var arguments struct {
		Tasks []subtaskRequest `json:"tasks"`
	}
	if err := json.Unmarshal(raw, &arguments); err != nil {
		return tools.Call{}, fmt.Errorf("invalid arguments: %w", err)
	}
	if len(arguments.Tasks) == 0 || len(arguments.Tasks) > maxParallelSubtasks {
		return tools.Call{}, fmt.Errorf("send from 1 to %d tasks", maxParallelSubtasks)
	}
	for index, task := range arguments.Tasks {
		title, err := domain.ValidateThreadTitle(task.Title)
		if err != nil {
			return tools.Call{}, err
		}
		arguments.Tasks[index].Title, arguments.Tasks[index].agent, arguments.Tasks[index].instructions = title, scope.Agent, subtaskInstructions
		if strings.TrimSpace(task.Prompt) == "" {
			return tools.Call{}, fmt.Errorf("the task %q has no prompt", title)
		}
		if task.Writes && scope.ReadOnly {
			return tools.Call{}, errReadOnly
		}
		if task.Writes && scope.Dir == "" {
			return tools.Call{}, tools.ErrNoProject
		}
	}
	return tools.Call{Title: "Split the work", Risk: tools.RiskNone, Run: func(ctx context.Context) (string, error) {
		if err := t.limits.beforeSubtasks(len(arguments.Tasks)); err != nil {
			return "", err
		}
		return t.run(ctx, scope, arguments.Tasks)
	}}, nil
}

func (t splitWork) run(ctx context.Context, parent tools.Scope, tasks []subtaskRequest) (string, error) {
	threads := make([]domain.Thread, len(tasks))
	board := make([]events.SubtaskPayload, len(tasks))
	for index, task := range tasks {
		thread, err := domain.NewThread(task.agent.ID, task.Title, time.Now().UTC())
		if err != nil {
			return "", err
		}
		thread.ParentID, thread.ProjectID = parent.ThreadID, parent.Project.ID
		if err := t.runner.Store.CreateThread(ctx, thread); err != nil {
			return "", err
		}
		threads[index] = thread
		board[index] = events.SubtaskPayload{ID: thread.ID, Title: thread.Title, Status: "running"}
	}
	t.runner.showSubtasks(parent.ThreadID, board)
	defer t.runner.showSubtasks(parent.ThreadID, nil)

	reports := make([]string, len(tasks))
	var mu sync.Mutex // Guards board.
	var parts sync.WaitGroup
	for index, task := range tasks {
		parts.Go(func() {
			report, err := t.runPart(ctx, parent, threads[index], task)
			status := "done"
			if err != nil {
				status, report = "failed", strings.TrimSpace(fmt.Sprintf("This part failed: %v\n%s", err, report))
			}
			reports[index] = fmt.Sprintf("## %s (id %s)\n%s", task.Title, threads[index].ID, report)
			mu.Lock()
			defer mu.Unlock()
			board[index].Status = status
			t.runner.showSubtasks(parent.ThreadID, board)
		})
	}
	parts.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return strings.Join(reports, "\n\n"), nil
}

func (t splitWork) runPart(ctx context.Context, parent tools.Scope, thread domain.Thread, task subtaskRequest) (string, error) {
	r := t.runner
	// Reserved so that nothing removes the copy while the part works.
	reserved, finish, err := r.reserve(thread.ID)
	if err != nil {
		return "", err
	}
	defer finish()
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	defer context.AfterFunc(reserved, func() { cancel(context.Cause(reserved)) })()

	scope := tools.Scope{Agent: task.agent, ThreadID: thread.ID, ParentID: parent.ThreadID, Dir: parent.Dir, Project: parent.Project, ReadOnly: parent.ReadOnly || !task.Writes}
	if task.agent.ID != parent.Agent.ID {
		scope.Dir = consultedDir(task.agent, parent.Dir, t.settings.ProjectDir)
	}
	if task.Writes {
		start, err := git.Run(ctx, parent.Dir, "rev-parse", "HEAD")
		if err != nil {
			return "", fmt.Errorf("a part that writes needs a project with git and at least one commit: %w", err)
		}
		if scope.Dir, err = r.Worktrees.DirFrom(ctx, thread, t.settings.ProjectDir, strings.TrimSpace(start)); err != nil {
			return "", err
		}
	}
	selection, err := r.Models.Resolve(ctx, task.agent, t.complexity)
	if err != nil {
		return "", err
	}
	appTools, err := r.Apps.ToolsFor(ctx, task.agent.ID)
	if err != nil {
		return "", err
	}
	skillTools, err := r.skillTools(ctx, scope)
	if err != nil {
		return "", err
	}
	if err := r.appendMessage(ctx, domain.Message{
		ThreadID: thread.ID, Role: domain.RoleUser, Content: task.instructions + "\n\n" + task.Prompt, Status: domain.StatusComplete,
	}); err != nil {
		return "", err
	}
	report, err := r.work(ctx, scope, selection, tools.NewToolbox(slices.Concat(r.Tools, skillTools, appTools)), t.settings, t.limits.fork())
	if !task.Writes {
		return report, err
	}
	changes, copyErr := r.describeCopy(context.WithoutCancel(ctx), thread, scope.Dir, parent.Dir)
	return strings.TrimSpace(report + "\n\n" + changes), errors.Join(err, copyErr)
}

// describeCopy lists what the part changed, and removes a copy without changes.
func (r *Runner) describeCopy(ctx context.Context, thread domain.Thread, copyDir, dir string) (string, error) {
	changes, err := tools.ReadCopyChanges(ctx, copyDir, dir)
	if err != nil {
		return "", err
	}
	if len(changes.Files) == 0 {
		return "[No files changed]", r.Worktrees.Remove(ctx, thread.ID, true)
	}
	var text strings.Builder
	fmt.Fprintf(&text, "[Changed in the isolated copy, not in the project yet. Bring it with subtask_apply, id %s]", thread.ID)
	for _, file := range changes.Files {
		fmt.Fprintf(&text, "\n- %s: %s", file.Change, file.Path)
	}
	return text.String(), nil
}

// Subtasks returns the parts in progress of a conversation.
func (r *Runner) Subtasks(threadID string) []events.SubtaskPayload {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]events.SubtaskPayload{}, r.subtasks[threadID]...)
}

func (r *Runner) showSubtasks(threadID string, board []events.SubtaskPayload) {
	r.mu.Lock()
	if len(board) == 0 {
		delete(r.subtasks, threadID)
	} else {
		r.subtasks[threadID] = slices.Clone(board)
	}
	r.mu.Unlock()
	r.publish(events.SubtasksUpdated, threadID, events.SubtasksUpdatedPayload{Subtasks: r.Subtasks(threadID)})
}
