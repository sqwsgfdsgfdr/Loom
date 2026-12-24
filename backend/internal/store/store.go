package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"loom/internal/model"
)

var (
	ErrNotFound      = errors.New("record not found")
	ErrAlreadyExists = errors.New("record already exists")
)

// Store 封装 SQLite 数据访问层（仅负责持久化 CRUD，不含 Git 与业务编排逻辑）
type Store struct {
	db *sql.DB
}

func New(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListProjects(ctx context.Context) ([]model.Project, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, name, repo_path, default_branch, created_at
		 FROM projects
		 ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("query projects: %w", err)
	}
	defer rows.Close()

	// 初始化为非 nil 空切片，保证 JSON 序列化输出 [] 而不是 null
	projects := make([]model.Project, 0)
	for rows.Next() {
		var p model.Project
		if err := rows.Scan(&p.ID, &p.Name, &p.RepoPath, &p.DefaultBranch, &p.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan project: %w", err)
		}
		projects = append(projects, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate projects: %w", err)
	}

	return projects, nil
}

func (s *Store) GetProject(ctx context.Context, id string) (model.Project, error) {
	var p model.Project
	err := s.db.QueryRowContext(
		ctx,
		`SELECT id, name, repo_path, default_branch, created_at
		 FROM projects
		 WHERE id = ?`,
		id,
	).Scan(&p.ID, &p.Name, &p.RepoPath, &p.DefaultBranch, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Project{}, fmt.Errorf("%w: project %s", ErrNotFound, id)
	}
	if err != nil {
		return model.Project{}, fmt.Errorf("get project %s: %w", id, err)
	}
	return p, nil
}

func (s *Store) CreateProject(ctx context.Context, p model.Project) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO projects (id, name, repo_path, default_branch, created_at)
		 VALUES (?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.RepoPath, p.DefaultBranch, p.CreatedAt,
	)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return fmt.Errorf("%w: project path %s", ErrAlreadyExists, p.RepoPath)
		}
		return fmt.Errorf("insert project: %w", err)
	}
	return nil
}

func (s *Store) DeleteProject(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete project %s: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted project rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: project %s", ErrNotFound, id)
	}
	return nil
}

func (s *Store) ListWorkspacesByProject(ctx context.Context, projectID string) ([]model.Workspace, error) {
	rows, err := s.db.QueryContext(
		ctx,
		`SELECT id, project_id, name, branch, worktree_path, goal, status, created_at
		 FROM workspaces
		 WHERE project_id = ?
		 ORDER BY created_at DESC`,
		projectID,
	)
	if err != nil {
		return nil, fmt.Errorf("query workspaces for project %s: %w", projectID, err)
	}
	defer rows.Close()

	workspaces := make([]model.Workspace, 0)
	for rows.Next() {
		var ws model.Workspace
		var status string
		if err := rows.Scan(
			&ws.ID,
			&ws.ProjectID,
			&ws.Name,
			&ws.Branch,
			&ws.WorktreePath,
			&ws.Goal,
			&status,
			&ws.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan workspace: %w", err)
		}
		ws.Status = model.WorkspaceStatus(status)
		workspaces = append(workspaces, ws)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate workspaces: %w", err)
	}

	return workspaces, nil
}

func (s *Store) GetWorkspace(ctx context.Context, id string) (model.Workspace, error) {
	var ws model.Workspace
	var status string
	err := s.db.QueryRowContext(
		ctx,
		`SELECT id, project_id, name, branch, worktree_path, goal, status, created_at
		 FROM workspaces
		 WHERE id = ?`,
		id,
	).Scan(
		&ws.ID,
		&ws.ProjectID,
		&ws.Name,
		&ws.Branch,
		&ws.WorktreePath,
		&ws.Goal,
		&status,
		&ws.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Workspace{}, fmt.Errorf("%w: workspace %s", ErrNotFound, id)
	}
	if err != nil {
		return model.Workspace{}, fmt.Errorf("get workspace %s: %w", id, err)
	}
	ws.Status = model.WorkspaceStatus(status)
	return ws, nil
}

func (s *Store) CreateWorkspace(ctx context.Context, ws model.Workspace) error {
	_, err := s.db.ExecContext(
		ctx,
		`INSERT INTO workspaces (id, project_id, name, branch, worktree_path, goal, status, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		ws.ID, ws.ProjectID, ws.Name, ws.Branch, ws.WorktreePath, ws.Goal, string(ws.Status), ws.CreatedAt,
	)
	if err != nil {
		if isUniqueConstraintErr(err) {
			return fmt.Errorf("%w: workspace path %s", ErrAlreadyExists, ws.WorktreePath)
		}
		return fmt.Errorf("insert workspace: %w", err)
	}
	return nil
}

func (s *Store) DeleteWorkspace(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM workspaces WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete workspace %s: %w", id, err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("check deleted workspace rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("%w: workspace %s", ErrNotFound, id)
	}
	return nil
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed")
}
