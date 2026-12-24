package memory

import (
	"context"
	"database/sql"
	"fmt"
)

// DisabledSkills returns, by name of the skill, the agents that must not use it.
func (s *Store) DisabledSkills(ctx context.Context) (map[string][]string, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT skill, agent_id FROM disabled_skills ORDER BY skill, agent_id")
	if err != nil {
		return nil, fmt.Errorf("read who can use the skills: %w", err)
	}
	defer rows.Close()

	disabled := map[string][]string{}
	for rows.Next() {
		var skill, agentID string
		if err := rows.Scan(&skill, &agentID); err != nil {
			return nil, fmt.Errorf("read who can use the skills: %w", err)
		}
		disabled[skill] = append(disabled[skill], agentID)
	}
	return disabled, rows.Err()
}

// DisableSkill replaces the list of agents that must not use a skill.
func (s *Store) DisableSkill(ctx context.Context, skill string, agentIDs []string) error {
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, "DELETE FROM disabled_skills WHERE skill = ?", skill); err != nil {
			return err
		}
		for _, agentID := range agentIDs {
			if _, err := tx.ExecContext(ctx, "INSERT INTO disabled_skills (agent_id, skill) VALUES (?, ?)", agentID, skill); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("choose who can use the skill: %w", err)
	}
	return nil
}
