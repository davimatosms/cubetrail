package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const (
	threadColumns  = "id, agent_id, title, summary, summarized_until, created_at, updated_at, todos, plan_mode, coalesce(parent_id, ''), coalesce(project_id, '')"
	messageColumns = "position, id, thread_id, role, agent_id, content, tool_calls, tool_call_id, status, provider, model, tokens_in, tokens_out, cached_tokens, created_at, provider_state, linked_thread_id"
)

// CreateThread saves a new conversation. The agent must exist.
func (s *Store) CreateThread(ctx context.Context, thread domain.Thread) error {
	return s.inTransaction(ctx, func(tx *sql.Tx) error { return insertThread(ctx, tx, thread) })
}

func insertThread(ctx context.Context, tx *sql.Tx, thread domain.Thread) error {
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM agents WHERE id = ?)", thread.AgentID).Scan(&exists); err != nil {
		return fmt.Errorf("create conversation: %w", err)
	}
	if !exists {
		return fmt.Errorf("conversation agent: %w", domain.ErrNotFound)
	}
	todos, err := encodeTodos(thread.Todos)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO threads (id, agent_id, title, summary, summarized_until, created_at, updated_at, todos, plan_mode, parent_id, project_id) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, nullif(?, ''), nullif(?, ''))",
		thread.ID, thread.AgentID, thread.Title, thread.Summary, thread.SummarizedUntil, thread.CreatedAt.UnixMilli(), thread.UpdatedAt.UnixMilli(), todos, thread.PlanMode, thread.ParentID, thread.ProjectID)
	if err != nil {
		return fmt.Errorf("create conversation: %w", err)
	}
	return nil
}

// Thread returns one conversation by ID.
func (s *Store) Thread(ctx context.Context, id string) (domain.Thread, error) {
	threads, err := s.queryThreads(ctx, "WHERE id = ?", id)
	if err != nil {
		return domain.Thread{}, err
	}
	if len(threads) == 0 {
		return domain.Thread{}, fmt.Errorf("conversation: %w", domain.ErrNotFound)
	}
	return threads[0], nil
}

// Threads returns every conversation, most recently active first, without those of removed projects.
func (s *Store) Threads(ctx context.Context) ([]domain.Thread, error) {
	return s.queryThreads(ctx, "WHERE parent_id IS NULL AND coalesce(project_id, '') NOT IN (SELECT id FROM projects WHERE hidden = 1)")
}

// ThreadsOfProject includes the subtasks.
func (s *Store) ThreadsOfProject(ctx context.Context, projectID string) ([]domain.Thread, error) {
	return s.queryThreads(ctx, "WHERE project_id = ?", projectID)
}

// Subtasks returns the pieces of work that were split from a conversation.
func (s *Store) Subtasks(ctx context.Context, threadID string) ([]domain.Thread, error) {
	return s.queryThreads(ctx, "WHERE parent_id = ?", threadID)
}

// ThreadsOfAgent includes the subtasks, those of the agent and those of its conversations.
func (s *Store) ThreadsOfAgent(ctx context.Context, agentID string) ([]domain.Thread, error) {
	return s.queryThreads(ctx, "WHERE agent_id = ?1 OR parent_id IN (SELECT id FROM threads WHERE agent_id = ?1)", agentID)
}

func (s *Store) queryThreads(ctx context.Context, where string, args ...any) ([]domain.Thread, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+threadColumns+" FROM threads "+where+" ORDER BY updated_at DESC, rowid DESC", args...)
	if err != nil {
		return nil, fmt.Errorf("read conversations: %w", err)
	}
	defer rows.Close()

	threads := []domain.Thread{}
	for rows.Next() {
		var thread domain.Thread
		var createdAt, updatedAt int64
		var todos string
		if err := rows.Scan(&thread.ID, &thread.AgentID, &thread.Title, &thread.Summary, &thread.SummarizedUntil, &createdAt, &updatedAt, &todos, &thread.PlanMode, &thread.ParentID, &thread.ProjectID); err != nil {
			return nil, fmt.Errorf("read conversations: %w", err)
		}
		if err := json.Unmarshal([]byte(todos), &thread.Todos); err != nil {
			return nil, fmt.Errorf("read the steps of a conversation: %w", err)
		}
		thread.CreatedAt, thread.UpdatedAt = time.UnixMilli(createdAt).UTC(), time.UnixMilli(updatedAt).UTC()
		threads = append(threads, thread)
	}
	return threads, rows.Err()
}

// RenameThread changes the title.
func (s *Store) RenameThread(ctx context.Context, id, title string) error {
	result, err := s.db.ExecContext(ctx, "UPDATE threads SET title = ? WHERE id = ?", title, id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("rename conversation: %w", err)
	}
	return nil
}

// SaveSummary records that the summary now covers every message up to the given position.
func (s *Store) SaveSummary(ctx context.Context, threadID, summary string, until int64) error {
	result, err := s.db.ExecContext(ctx, "UPDATE threads SET summary = ?, summarized_until = ? WHERE id = ?", summary, until, threadID)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("save summary: %w", err)
	}
	return nil
}

// SetPlanMode turns the plan mode of a conversation on or off.
func (s *Store) SetPlanMode(ctx context.Context, threadID string, on bool) error {
	result, err := s.db.ExecContext(ctx, "UPDATE threads SET plan_mode = ? WHERE id = ?", on, threadID)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("change plan mode: %w", err)
	}
	return nil
}

// SaveTodos replaces the steps of the work.
func (s *Store) SaveTodos(ctx context.Context, threadID string, todos []domain.Todo) error {
	encoded, err := encodeTodos(todos)
	if err != nil {
		return err
	}
	result, err := s.db.ExecContext(ctx, "UPDATE threads SET todos = ? WHERE id = ?", encoded, threadID)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("save steps: %w", err)
	}
	return nil
}

func encodeTodos(todos []domain.Todo) (string, error) {
	if len(todos) == 0 {
		return "[]", nil
	}
	encoded, err := json.Marshal(todos)
	if err != nil {
		return "", fmt.Errorf("save steps: %w", err)
	}
	return string(encoded), nil
}

// DeleteThread removes the conversation and its messages.
func (s *Store) DeleteThread(ctx context.Context, id string) error {
	result, err := s.db.ExecContext(ctx, "DELETE FROM threads WHERE id = ?", id)
	if err := requireAffectedRow(result, err); err != nil {
		return fmt.Errorf("remove conversation: %w", err)
	}
	return nil
}

// AppendMessage saves a message with the files uploaded for it, and fills its position.
func (s *Store) AppendMessage(ctx context.Context, message domain.Message, attachmentIDs ...string) (domain.Message, error) {
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		if err := insertMessage(ctx, tx, &message); err != nil {
			return err
		}
		if len(attachmentIDs) == 0 {
			return nil
		}
		if err := claimAttachments(ctx, tx, message.ThreadID, message.ID, attachmentIDs); err != nil {
			return err
		}
		attachments, err := attachmentsOf(ctx, tx, message.ThreadID)
		message.Attachments = attachments[message.ID]
		return err
	})
	if err != nil {
		return domain.Message{}, fmt.Errorf("save message: %w", err)
	}
	return message, nil
}

// insertMessage saves the message and fills its position.
func insertMessage(ctx context.Context, tx *sql.Tx, message *domain.Message) error {
	if message.ToolCalls == nil {
		message.ToolCalls = []domain.ToolCall{}
	}
	toolCalls, err := json.Marshal(message.ToolCalls)
	if err != nil {
		return err
	}
	// Updating first also checks that the thread still exists.
	result, err := tx.ExecContext(ctx, "UPDATE threads SET updated_at = ? WHERE id = ?", message.CreatedAt.UnixMilli(), message.ThreadID)
	if err := requireAffectedRow(result, err); err != nil {
		return err
	}
	return tx.QueryRowContext(ctx, "INSERT INTO messages ("+messageColumns+") VALUES (NULL, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) RETURNING position",
		message.ID, message.ThreadID, message.Role, message.AgentID, message.Content, string(toolCalls), message.ToolCallID,
		message.Status, message.Provider, message.Model, message.Usage.TokensIn, message.Usage.TokensOut, message.Usage.CachedTokens,
		message.CreatedAt.UnixMilli(), string(message.ProviderState), message.LinkedThreadID).Scan(&message.Position)
}

// MessagesAfter returns, in order, every message after a position. Use 0 for the whole thread.
func (s *Store) MessagesAfter(ctx context.Context, threadID string, position int64) ([]domain.Message, error) {
	return s.queryMessages(ctx, threadID, "WHERE thread_id = ? AND position > ? ORDER BY position", threadID, position)
}

// MessagesBefore returns, in order, the last messages before a position. Use 0 to start from the end.
func (s *Store) MessagesBefore(ctx context.Context, threadID string, position int64, limit int) ([]domain.Message, error) {
	messages, err := s.queryMessages(ctx, threadID, "WHERE thread_id = ?1 AND (?2 = 0 OR position < ?2) ORDER BY position DESC LIMIT ?3", threadID, position, limit)
	slices.Reverse(messages)
	return messages, err
}

func (s *Store) queryMessages(ctx context.Context, threadID, clauses string, args ...any) ([]domain.Message, error) {
	attachments, err := attachmentsOf(ctx, s.db, threadID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, "SELECT "+messageColumns+" FROM messages "+clauses, args...)
	if err != nil {
		return nil, fmt.Errorf("read messages: %w", err)
	}
	defer rows.Close()

	messages := []domain.Message{}
	for rows.Next() {
		var message domain.Message
		var toolCalls, providerState string
		var createdAt int64
		err := rows.Scan(&message.Position, &message.ID, &message.ThreadID, &message.Role, &message.AgentID, &message.Content, &toolCalls,
			&message.ToolCallID, &message.Status, &message.Provider, &message.Model, &message.Usage.TokensIn, &message.Usage.TokensOut,
			&message.Usage.CachedTokens, &createdAt, &providerState, &message.LinkedThreadID)
		if err != nil {
			return nil, fmt.Errorf("read messages: %w", err)
		}
		if err := json.Unmarshal([]byte(toolCalls), &message.ToolCalls); err != nil {
			return nil, fmt.Errorf("read tools of message %s: %w", message.ID, err)
		}
		message.CreatedAt = time.UnixMilli(createdAt).UTC()
		if providerState != "" {
			message.ProviderState = json.RawMessage(providerState)
		}
		message.Attachments = attachments[message.ID]
		messages = append(messages, message)
	}
	return messages, rows.Err()
}

// ThreadPreview is the beginning of the last thing said in a thread.
type ThreadPreview struct {
	Role domain.MessageRole
	Text string
	// TaskFrom is the agent that gave the latest work. Empty when it was the user.
	TaskFrom string
	// Failed says that the latest work ended in an error.
	Failed bool
}

const previewLength = 120

// ThreadPreviews returns the last message with text of every thread, by thread. The output
// of tools does not count, because it means nothing out of the conversation.
func (s *Store) ThreadPreviews(ctx context.Context) (map[string]ThreadPreview, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT m.thread_id, m.role, substr(m.content, 1, ?),
			coalesce((SELECT agent_id FROM messages WHERE thread_id = m.thread_id
				AND (role = 'user' OR role = 'agent' AND linked_thread_id <> '') ORDER BY position DESC LIMIT 1), ''),
			(SELECT status = 'failed' FROM messages WHERE thread_id = m.thread_id AND role <> 'tool' ORDER BY position DESC LIMIT 1)
		FROM messages m
		WHERE m.position = (SELECT max(position) FROM messages WHERE thread_id = m.thread_id AND role <> 'tool' AND content <> '')`, previewLength)
	if err != nil {
		return nil, fmt.Errorf("read the latest messages: %w", err)
	}
	defer rows.Close()
	previews := map[string]ThreadPreview{}
	for rows.Next() {
		var threadID string
		var preview ThreadPreview
		if err := rows.Scan(&threadID, &preview.Role, &preview.Text, &preview.TaskFrom, &preview.Failed); err != nil {
			return nil, fmt.Errorf("read the last message: %w", err)
		}
		previews[threadID] = preview
	}
	return previews, rows.Err()
}

// LinkedThread returns the latest conversation of an agent that exchanged a task with this one.
func (s *Store) LinkedThread(ctx context.Context, threadID, agentID string) (domain.Thread, error) {
	return s.firstLinked(ctx, `SELECT t.id FROM messages m
		JOIN threads t ON t.id = iif(m.thread_id = ?1, m.linked_thread_id, m.thread_id)
		WHERE m.linked_thread_id <> '' AND (m.thread_id = ?1 OR m.linked_thread_id = ?1) AND t.agent_id = ?2
		ORDER BY m.position DESC LIMIT 1`, threadID, agentID)
}

// TaskOrigin returns the conversation that gave this one its first task.
func (s *Store) TaskOrigin(ctx context.Context, threadID string) (domain.Thread, error) {
	return s.firstLinked(ctx, `SELECT t.id FROM messages m JOIN threads t ON t.id = m.linked_thread_id
		WHERE m.thread_id = ? AND m.role = 'agent' ORDER BY m.position LIMIT 1`, threadID)
}

func (s *Store) firstLinked(ctx context.Context, query string, args ...any) (domain.Thread, error) {
	var id string
	err := s.db.QueryRowContext(ctx, query, args...).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Thread{}, fmt.Errorf("linked conversation: %w", domain.ErrNotFound)
	}
	if err != nil {
		return domain.Thread{}, fmt.Errorf("find linked conversation: %w", err)
	}
	return s.Thread(ctx, id)
}
