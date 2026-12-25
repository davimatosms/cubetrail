package memory

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const activityTextLimit = 200

// ActivityFilter chooses which part of the history to read.
type ActivityFilter struct {
	AgentID string // Empty for all.
	Period  domain.Period
	// Before continues after the last entry of the previous page. Nil for the first page.
	Before *domain.Activity
	Limit  int
}

func bounds(period domain.Period) (since, until int64) {
	until = math.MaxInt64
	if !period.Since.IsZero() {
		since = period.Since.UnixMilli()
	}
	if !period.Until.IsZero() {
		until = period.Until.UnixMilli()
	}
	return since, until
}

// Activity returns what the agents did, newest first.
func (s *Store) Activity(ctx context.Context, filter ActivityFilter) ([]domain.Activity, error) {
	since, until := bounds(filter.Period)
	beforeAt, beforeID := int64(math.MaxInt64), ""
	if filter.Before != nil {
		beforeAt, beforeID = filter.Before.At.UnixMilli(), filter.Before.ID
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, kind, agent_id, thread_id, text, status, at FROM (
			SELECT id, CASE role WHEN 'agent' THEN 'answer' ELSE 'event' END AS kind, agent_id, thread_id, substr(content, 1, ?1) AS text, status, created_at AS at
			FROM messages WHERE (role = 'event' OR role = 'agent' AND tool_calls = '[]' AND content <> '')
				AND thread_id NOT IN (SELECT id FROM threads WHERE parent_id IS NOT NULL)
		UNION ALL
			SELECT id, 'approval', agent_id, thread_id, title, status, max(created_at, decided_at) FROM approvals WHERE status <> 'pending'
		UNION ALL
			SELECT run.id, 'schedule', thread.agent_id, thread.id, task.title, run.status, run.started_at
			FROM scheduled_runs AS run JOIN scheduled_tasks AS task ON task.id = run.task_id JOIN threads AS thread ON thread.id = task.thread_id
		)
		WHERE (?2 = '' OR agent_id = ?2) AND at >= ?3 AND at < ?4 AND (at, id) < (?5, ?6)
		ORDER BY at DESC, id DESC LIMIT ?7`,
		activityTextLimit, filter.AgentID, since, until, beforeAt, beforeID, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("read activity: %w", err)
	}
	defer rows.Close()
	entries := []domain.Activity{}
	for rows.Next() {
		var entry domain.Activity
		var at int64
		if err := rows.Scan(&entry.ID, &entry.Kind, &entry.AgentID, &entry.ThreadID, &entry.Text, &entry.Status, &at); err != nil {
			return nil, fmt.Errorf("read activity: %w", err)
		}
		entry.At = time.UnixMilli(at).UTC()
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

// Usage adds up the tokens of a period by agent and model, the largest first.
func (s *Store) Usage(ctx context.Context, period domain.Period, agentID string) ([]domain.AgentUsage, error) {
	since, until := bounds(period)
	rows, err := s.db.QueryContext(ctx, `SELECT agent_id, provider, model, sum(tokens_in), sum(tokens_out), sum(cached_tokens)
		FROM usage WHERE created_at >= ?1 AND created_at < ?2 AND (?3 = '' OR agent_id = ?3)
		GROUP BY agent_id, provider, model ORDER BY sum(tokens_in + tokens_out) DESC, agent_id, provider, model`, since, until, agentID)
	if err != nil {
		return nil, fmt.Errorf("read usage: %w", err)
	}
	defer rows.Close()
	usage := []domain.AgentUsage{}
	for rows.Next() {
		var spent domain.AgentUsage
		if err := rows.Scan(&spent.AgentID, &spent.Provider, &spent.Model, &spent.Usage.TokensIn, &spent.Usage.TokensOut, &spent.Usage.CachedTokens); err != nil {
			return nil, fmt.Errorf("read usage: %w", err)
		}
		usage = append(usage, spent)
	}
	return usage, rows.Err()
}

// RecordUsage counts tokens that were not spent on a message.
func (s *Store) RecordUsage(ctx context.Context, spent domain.AgentUsage, at time.Time) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO usage (agent_id, provider, model, tokens_in, tokens_out, cached_tokens, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		spent.AgentID, spent.Provider, spent.Model, spent.Usage.TokensIn, spent.Usage.TokensOut, spent.Usage.CachedTokens, at.UnixMilli())
	if err != nil {
		return fmt.Errorf("record usage: %w", err)
	}
	return nil
}
