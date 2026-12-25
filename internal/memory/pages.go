package memory

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const selectPages = `SELECT page.id, page.title, page.content, page.agent_id, coalesce(thread.agent_id, ''), coalesce(thread.id, ''), page.updated_at
	FROM pages AS page LEFT JOIN threads AS thread ON thread.id = page.thread_id`

// Pages returns every page, the last updated first.
func (s *Store) Pages(ctx context.Context) ([]domain.Page, error) {
	rows, err := s.db.QueryContext(ctx, selectPages+" ORDER BY page.updated_at DESC, page.id")
	if err != nil {
		return nil, fmt.Errorf("read pages: %w", err)
	}
	defer rows.Close()
	pages := []domain.Page{}
	for rows.Next() {
		page, err := scanPage(rows.Scan)
		if err != nil {
			return nil, err
		}
		pages = append(pages, page)
	}
	return pages, rows.Err()
}

// Page returns one page.
func (s *Store) Page(ctx context.Context, id string) (domain.Page, error) {
	page, err := scanPage(s.db.QueryRowContext(ctx, selectPages+" WHERE page.id = ?", id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Page{}, domain.ErrNotFound
	}
	return page, err
}

func scanPage(scan func(...any) error) (domain.Page, error) {
	var page domain.Page
	var at int64
	if err := scan(&page.ID, &page.Title, &page.Content, &page.AgentID, &page.OwnerID, &page.ThreadID, &at); err != nil {
		return domain.Page{}, fmt.Errorf("read page: %w", err)
	}
	page.UpdatedAt = time.UnixMilli(at).UTC()
	return page, nil
}

// CreatePage saves a new page.
func (s *Store) CreatePage(ctx context.Context, page domain.Page) error {
	_, err := s.db.ExecContext(ctx, "INSERT INTO pages (id, title, content, agent_id, thread_id, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		page.ID, page.Title, page.Content, page.AgentID, page.ThreadID, page.UpdatedAt.UnixMilli())
	if err != nil {
		return fmt.Errorf("create page: %w", err)
	}
	return nil
}

// UpdatePage replaces a page, unless the user deleted it.
func (s *Store) UpdatePage(ctx context.Context, page domain.Page) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "UPDATE pages SET title = ?, content = ?, agent_id = ?, thread_id = ?, updated_at = ? WHERE id = ?",
		page.Title, page.Content, page.AgentID, page.ThreadID, page.UpdatedAt.UnixMilli(), page.ID))
}

// DeletePage removes a page for good.
func (s *Store) DeletePage(ctx context.Context, id string) error {
	return requireAffectedRow(s.db.ExecContext(ctx, "DELETE FROM pages WHERE id = ?", id))
}
