package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// Settings returns the user's preferences. Options added by a new version start with
// their default value.
func (s *Store) Settings(ctx context.Context) (domain.Settings, error) {
	return readSettings(ctx, s.db)
}

// UpdateSettings applies a change to the current preferences in one transaction, so that
// two simultaneous changes do not undo each other.
func (s *Store) UpdateSettings(ctx context.Context, change func(*domain.Settings) error) (domain.Settings, error) {
	var settings domain.Settings
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		var err error
		if settings, err = readSettings(ctx, tx); err != nil {
			return err
		}
		if err := change(&settings); err != nil {
			return err
		}
		content, err := json.Marshal(settings)
		if err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO settings (id, content) VALUES (1, ?) ON CONFLICT (id) DO UPDATE SET content = excluded.content", string(content))
		return err
	})
	if err != nil {
		return domain.Settings{}, fmt.Errorf("salvar configurações: %w", err)
	}
	return settings, nil
}

type rowQuerier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func readSettings(ctx context.Context, db rowQuerier) (domain.Settings, error) {
	settings := domain.DefaultSettings()
	var content string
	err := db.QueryRowContext(ctx, "SELECT content FROM settings WHERE id = 1").Scan(&content)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, nil
	}
	if err != nil {
		return domain.Settings{}, fmt.Errorf("ler configurações: %w", err)
	}
	if err := json.Unmarshal([]byte(content), &settings); err != nil {
		return domain.Settings{}, fmt.Errorf("ler configurações: %w", err)
	}
	return settings, nil
}
