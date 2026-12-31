package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const approvalColumns = "id, thread_id, agent_id, tool_call_id, tool_name, title, details, status, created_at, rule_connection_id, rule_pattern, comment, rule_kind, concern"

// CreateApproval saves a pending request.
func (s *Store) CreateApproval(ctx context.Context, approval domain.Approval) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO approvals ("+approvalColumns+") VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		approval.ID, approval.ThreadID, approval.AgentID, approval.ToolCallID, approval.ToolName, approval.Title,
		string(approval.Details), approval.Status, approval.CreatedAt.UnixMilli(), approval.Rule.ConnectionID, approval.Rule.Text, approval.Comment, approval.Rule.Kind, approval.Concern)
	if err != nil {
		return fmt.Errorf("save approval request: %w", err)
	}
	return nil
}

// ResolveApproval records the first decision. Later ones get domain.ErrConflict, which
// guarantees that a request is never both approved and rejected. When the answer is for always, the
// rule of the request is saved in the same step.
func (s *Store) ResolveApproval(ctx context.Context, id string, answer domain.ApprovalAnswer) (domain.Approval, error) {
	var approval domain.Approval
	err := s.inTransaction(ctx, func(tx *sql.Tx) (err error) {
		approval, err = resolvePendingApproval(ctx, tx, id, answer)
		if err != nil || !answer.Always {
			return err
		}
		if !approval.CanAlwaysAllow {
			return &domain.ValidationError{Field: "always", Message: "this request can only be approved once"}
		}
		var projectID string
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(project_id, '') FROM threads WHERE id = ?", approval.ThreadID).Scan(&projectID); err != nil {
			return fmt.Errorf("find the project of the request: %w", err)
		}
		return insertPermissionRule(ctx, tx, domain.PermissionRule{
			ID: domain.NewID(), ProjectID: projectID, AgentID: approval.AgentID, ConnectionID: approval.Rule.ConnectionID, Kind: approval.Rule.Kind, Pattern: approval.Rule.Text,
			Effect: domain.RuleAllow, CreatedAt: time.Now().UTC(),
		})
	})
	if err != nil {
		return domain.Approval{}, err
	}
	return approval, nil
}

func resolvePendingApproval(ctx context.Context, tx *sql.Tx, id string, answer domain.ApprovalAnswer) (domain.Approval, error) {
	var details any // Null keeps the ones of the request.
	if answer.Details != nil {
		details = string(answer.Details)
	}
	row := tx.QueryRowContext(ctx, "UPDATE approvals SET status = ?, decided_at = ?, comment = ?, details = coalesce(?, details) WHERE id = ? AND status = 'pending' RETURNING "+approvalColumns,
		answer.Decision, time.Now().UnixMilli(), answer.Comment, details, id)
	approval, err := scanApproval(row)
	if !errors.Is(err, sql.ErrNoRows) {
		return approval, err
	}
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM approvals WHERE id = ?)", id).Scan(&exists); err != nil {
		return domain.Approval{}, fmt.Errorf("read approval request: %w", err)
	}
	if exists {
		return domain.Approval{}, fmt.Errorf("this request was already answered: %w", domain.ErrConflict)
	}
	return domain.Approval{}, fmt.Errorf("approval request: %w", domain.ErrNotFound)
}

// ExpirePendingApprovals closes the requests left by a previous run of the app. Their
// turns no longer exist, so approving them would do nothing.
func (s *Store) ExpirePendingApprovals(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "UPDATE approvals SET status = 'expired', decided_at = ? WHERE status = 'pending'", time.Now().UnixMilli())
	if err != nil {
		return fmt.Errorf("expire old requests: %w", err)
	}
	return nil
}

// PendingApprovals returns the requests waiting for the user, oldest first.
func (s *Store) PendingApprovals(ctx context.Context) ([]domain.Approval, error) {
	return s.queryApprovals(ctx, "WHERE status = 'pending'")
}

// ThreadApprovals returns every request of a conversation, oldest first.
func (s *Store) ThreadApprovals(ctx context.Context, threadID string) ([]domain.Approval, error) {
	return s.queryApprovals(ctx, "WHERE thread_id = ?", threadID)
}

func (s *Store) queryApprovals(ctx context.Context, where string, args ...any) ([]domain.Approval, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+approvalColumns+" FROM approvals "+where+" ORDER BY created_at, rowid", args...)
	if err != nil {
		return nil, fmt.Errorf("read approval requests: %w", err)
	}
	defer rows.Close()
	approvals := []domain.Approval{}
	for rows.Next() {
		approval, err := scanApproval(rows)
		if err != nil {
			return nil, err
		}
		approvals = append(approvals, approval)
	}
	return approvals, rows.Err()
}

func scanApproval(row interface{ Scan(...any) error }) (domain.Approval, error) {
	var approval domain.Approval
	var details string
	var createdAt int64
	err := row.Scan(&approval.ID, &approval.ThreadID, &approval.AgentID, &approval.ToolCallID, &approval.ToolName, &approval.Title,
		&details, &approval.Status, &createdAt, &approval.Rule.ConnectionID, &approval.Rule.Text, &approval.Comment, &approval.Rule.Kind, &approval.Concern)
	if err != nil {
		return domain.Approval{}, fmt.Errorf("read approval request: %w", err)
	}
	approval.Details, approval.CreatedAt = []byte(details), time.UnixMilli(createdAt).UTC()
	approval.CanAlwaysAllow = approval.Rule.Text != ""
	return approval, nil
}
