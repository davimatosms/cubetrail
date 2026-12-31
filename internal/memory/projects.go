package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/davimatosms/cubetrail/internal/domain"
)

const projectColumns = "id, dir, memory, created_at"

// Projects returns the projects of the user, oldest first, without the removed ones.
func (s *Store) Projects(ctx context.Context) ([]domain.Project, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+projectColumns+" FROM projects WHERE hidden = 0 ORDER BY created_at, rowid")
	if err != nil {
		return nil, fmt.Errorf("read projects: %w", err)
	}
	defer rows.Close()
	projects := []domain.Project{}
	for rows.Next() {
		project, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}
	return projects, rows.Err()
}

// CurrentProject returns the one the user is looking at. Before any project exists, it has
// no folder and only the memory of the team.
func (s *Store) CurrentProject(ctx context.Context) (domain.Project, error) {
	settings, err := s.Settings(ctx)
	if err != nil {
		return domain.Project{}, err
	}
	if settings.ProjectDir == "" {
		return domain.Project{Memory: SharedSlug}, nil
	}
	return findProject(ctx, s.db, "dir = ?", settings.ProjectDir)
}

// ProjectOf returns the project where a conversation works, whatever the user is looking at.
func (s *Store) ProjectOf(ctx context.Context, thread domain.Thread) (domain.Project, error) {
	if thread.ProjectID == "" {
		return s.CurrentProject(ctx)
	}
	return findProject(ctx, s.db, "id = ?", thread.ProjectID)
}

// SelectProject shows a project to the user, even when its folder is gone.
func (s *Store) SelectProject(ctx context.Context, id string) error {
	return s.changeProject(ctx, id, func(tx *sql.Tx, project domain.Project) error {
		return setCurrentProject(ctx, tx, project.Dir)
	})
}

// MoveProject points a project to the new place of its folder.
func (s *Store) MoveProject(ctx context.Context, id, dir string) error {
	return s.changeProject(ctx, id, func(tx *sql.Tx, project domain.Project) error {
		if project.Dir == dir {
			return nil
		}
		if _, err := findProject(ctx, tx, "dir = ?", dir); err == nil {
			return &domain.ValidationError{Field: "dir", Message: "this folder is already another project"}
		} else if !errors.Is(err, domain.ErrNotFound) {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE projects SET dir = ? WHERE id = ?", dir, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE worktrees SET project_dir = ? WHERE project_dir = ?", dir, project.Dir); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE file_changes SET dir = ? WHERE dir = ?", dir, project.Dir); err != nil {
			return err
		}
		settings, err := readSettings(ctx, tx)
		if err != nil || settings.ProjectDir != project.Dir {
			return err
		}
		return setCurrentProject(ctx, tx, dir)
	})
}

// RemoveProject takes a project out of the list and pauses its schedules. Files, conversations
// and rules stay, and come back when the user adds the folder again.
func (s *Store) RemoveProject(ctx context.Context, id string) error {
	return s.changeProject(ctx, id, func(tx *sql.Tx, project domain.Project) error {
		next, err := findProject(ctx, tx, "hidden = 0 AND id <> ? ORDER BY created_at", id)
		if errors.Is(err, domain.ErrNotFound) {
			return &domain.ValidationError{Field: "id", Message: "add another project before removing the last one"}
		}
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE projects SET hidden = 1 WHERE id = ?", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE scheduled_tasks SET enabled = 0, next_run_at = NULL WHERE thread_id IN (SELECT id FROM threads WHERE project_id = ?)", id); err != nil {
			return err
		}
		settings, err := readSettings(ctx, tx)
		if err != nil || settings.ProjectDir != project.Dir {
			return err
		}
		return setCurrentProject(ctx, tx, next.Dir)
	})
}

func (s *Store) changeProject(ctx context.Context, id string, change func(*sql.Tx, domain.Project) error) error {
	err := s.inTransaction(ctx, func(tx *sql.Tx) error {
		project, err := findProject(ctx, tx, "hidden = 0 AND id = ?", id)
		if err != nil {
			return err
		}
		return change(tx, project)
	})
	if err != nil {
		return fmt.Errorf("change project: %w", err)
	}
	return nil
}

func setCurrentProject(ctx context.Context, tx *sql.Tx, dir string) error {
	settings, err := readSettings(ctx, tx)
	if err != nil {
		return err
	}
	settings.ProjectDir = dir
	return writeSettings(ctx, tx, settings)
}

// ensureProject adds the folder to the projects, or brings it back. The first project takes
// what existed before it: the memory of the team and the conversations.
func ensureProject(ctx context.Context, tx *sql.Tx, dir string) error {
	id := strings.ToLower(domain.NewID())
	_, err := tx.ExecContext(ctx, `INSERT INTO projects (id, dir, memory, created_at)
		VALUES (?1, ?2, iif(EXISTS (SELECT 1 FROM projects WHERE memory = ?3), ?3 || '-' || ?1, ?3), ?4)
		ON CONFLICT (dir) DO UPDATE SET hidden = 0`, id, dir, SharedSlug, time.Now().UnixMilli())
	if err != nil {
		return fmt.Errorf("save project: %w", err)
	}
	if _, err := tx.ExecContext(ctx, "UPDATE threads SET project_id = (SELECT id FROM projects WHERE dir = ?) WHERE project_id IS NULL", dir); err != nil {
		return fmt.Errorf("save project: %w", err)
	}
	return nil
}

func writeSettings(ctx context.Context, tx *sql.Tx, settings domain.Settings) error {
	content, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO settings (id, content) VALUES (1, ?) ON CONFLICT (id) DO UPDATE SET content = excluded.content", string(content))
	return err
}

func findProject(ctx context.Context, db rowQuerier, where string, args ...any) (domain.Project, error) {
	project, err := scanProject(db.QueryRowContext(ctx, "SELECT "+projectColumns+" FROM projects WHERE "+where, args...))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Project{}, fmt.Errorf("project: %w", domain.ErrNotFound)
	}
	return project, err
}

func scanProject(row interface{ Scan(...any) error }) (domain.Project, error) {
	var project domain.Project
	var createdAt int64
	if err := row.Scan(&project.ID, &project.Dir, &project.Memory, &createdAt); err != nil {
		return domain.Project{}, fmt.Errorf("read project: %w", err)
	}
	project.CreatedAt = time.UnixMilli(createdAt).UTC()
	return project, nil
}
