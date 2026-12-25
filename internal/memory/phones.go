package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

// Phones returns the paired phones, oldest first.
func (s *Store) Phones(ctx context.Context) ([]domain.Phone, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT id, name, created_at FROM phones ORDER BY created_at, id")
	if err != nil {
		return nil, fmt.Errorf("read phones: %w", err)
	}
	defer rows.Close()
	phones := []domain.Phone{}
	for rows.Next() {
		var phone domain.Phone
		var at int64
		if err := rows.Scan(&phone.ID, &phone.Name, &at); err != nil {
			return nil, fmt.Errorf("read phones: %w", err)
		}
		phone.CreatedAt = time.UnixMilli(at).UTC()
		phones = append(phones, phone)
	}
	return phones, rows.Err()
}

// CreatePhone saves a phone and the hash of its token.
func (s *Store) CreatePhone(ctx context.Context, phone domain.Phone, tokenHash string) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO phones (id, name, token_hash, created_at) VALUES (?, ?, ?, ?)", phone.ID, phone.Name, tokenHash, phone.CreatedAt.UnixMilli())
	if err != nil {
		return fmt.Errorf("save phone: %w", err)
	}
	return nil
}

// PhoneByToken returns the id of the phone, or nothing when no phone has the token.
func (s *Store) PhoneByToken(ctx context.Context, tokenHash string) (string, error) {
	var id string
	err := s.db.QueryRowContext(ctx, "SELECT id FROM phones WHERE token_hash = ?", tokenHash).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("find phone: %w", err)
	}
	return id, nil
}

// DeletePhone removes a phone, which loses its access.
func (s *Store) DeletePhone(ctx context.Context, id string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "DELETE FROM phones WHERE id = ?", id))
}
