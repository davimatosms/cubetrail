package memory

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const (
	actionLogLifetime = 90 * 24 * time.Hour
	maxActionTarget   = 2000
)

// RecordAction adds a line to the log and drops the ones older than 90 days. Secrets are
// removed here, so that no caller forgets.
func (s *Store) RecordAction(ctx context.Context, record domain.ActionRecord) error {
	target := []rune(domain.HideSecrets(record.Target)) // Before cutting: half a secret would not be recognized.
	if len(target) > maxActionTarget {
		target = append(target[:maxActionTarget], '…')
	}
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM action_log WHERE at < ?", record.At.Add(-actionLogLifetime).UnixMilli()); err != nil {
			return err
		}
		_, err := tx.ExecContext(ctx, "INSERT INTO action_log (at, agent_id, agent_name, thread_id, tool, title, target, decision, rule, outcome) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
			record.At.UnixMilli(), record.AgentID, record.AgentName, record.ThreadID, record.Tool, domain.HideSecrets(record.Title), string(target),
			record.Decision, domain.HideSecrets(record.Rule), record.Outcome)
		return err
	})
	if err != nil {
		return fmt.Errorf("record action: %w", err)
	}
	return nil
}

// ActionFilter chooses which part of the log to read.
type ActionFilter struct {
	AgentID string // Empty for all.
	Text    string // Part of the action, the target, the rule or the name of the agent.
	Before  int64  // Position of the last line of the previous page, or zero.
	Limit   int    // Negative for no limit.
}

// Actions returns lines of the log, newest first.
func (s *Store) Actions(ctx context.Context, filter ActionFilter) ([]domain.ActionRecord, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT log.position, log.at, log.agent_id, log.agent_name, log.thread_id, coalesce(thread.agent_id, ''), log.tool, log.title, log.target, log.decision, log.rule, log.outcome
		FROM action_log AS log LEFT JOIN threads AS thread ON thread.id = log.thread_id
		WHERE (?1 = '' OR log.agent_id = ?1) AND (?2 = 0 OR log.position < ?2)
			AND (?3 = '' OR instr(lower(log.agent_name || char(10) || log.tool || char(10) || log.title || char(10) || log.target || char(10) || log.rule), lower(?3)) > 0)
		ORDER BY log.position DESC LIMIT ?4`, filter.AgentID, filter.Before, filter.Text, filter.Limit)
	if err != nil {
		return nil, fmt.Errorf("read action log: %w", err)
	}
	defer rows.Close()
	records := []domain.ActionRecord{}
	for rows.Next() {
		var record domain.ActionRecord
		var at int64
		if err := rows.Scan(&record.Position, &at, &record.AgentID, &record.AgentName, &record.ThreadID, &record.OwnerID, &record.Tool, &record.Title, &record.Target, &record.Decision, &record.Rule, &record.Outcome); err != nil {
			return nil, fmt.Errorf("read action log: %w", err)
		}
		record.At = time.UnixMilli(at).UTC()
		records = append(records, record)
	}
	return records, rows.Err()
}
