package service

import (
	"context"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"

	"loom/internal/git"
	"loom/internal/model"
	"loom/internal/store"
)

var ErrInvalidInput = errors.New("invalid input")

// 任务名会同时作为 .loom-worktrees/<name> 目录名和 loom/<name> 分支后缀，严禁斜杠、空格与前导短横线
var workspaceNamePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`)

// Manager 是业务编排层（"店长"），负责协调 SQLite(store) 与磁盘 Git Worktree(git) 的一致性与失败补偿
type Manager struct {
	store *store.Store
}

func New(st *store.Store) *Manager {
	return &Manager{store: st}
}

func (m *Manager) ListProjects(ctx context.Context) ([]model.Project, error) {
	return m.store.ListProjects(ctx)
}

// ImportProject 校验本地 Git 仓库路径、识别默认主分支并将其纳管到 SQLite
func (m *Manager) ImportProject(ctx context.Context, repoPath string) (model.Project, error) {
	trimmed := strings.TrimSpace(repoPath)
	if trimmed == "" {
		return model.Project{}, fmt.Errorf("%w: repoPath 不能为空", ErrInvalidInput)
	}

	repoRoot, err := git.ValidateRepo(ctx, trimmed)
	if err != nil {
		return model.Project{}, err
	}

	defaultBranch, err := git.DefaultBranch(ctx, repoRoot)
	if err != nil {
		return model.Project{}, err
	}

	project := model.Project{
		ID:            uuid.NewString(),
		Name:          filepath.Base(repoRoot),
		RepoPath:      repoRoot,
		DefaultBranch: defaultBranch,
		CreatedAt:     time.Now().UTC(),
	}

	if err := m.store.CreateProject(ctx, project); err != nil {
		return model.Project{}, err
	}
	return project, nil
}

// DeleteProject 从 Loom 列表移除项目（仅删除账本记录，绝不删除用户磁盘上的原始仓库目录）
func (m *Manager) DeleteProject(ctx context.Context, projectID string) error {
	if strings.TrimSpace(projectID) == "" {
		return fmt.Errorf("%w: projectID 不能为空", ErrInvalidInput)
	}
	return m.store.DeleteProject(ctx, projectID)
}

// ListWorkspaces 返回指定项目下的所有任务工作区（会先确认项目本身存在）
func (m *Manager) ListWorkspaces(ctx context.Context, projectID string) ([]model.Workspace, error) {
	if _, err := m.store.GetProject(ctx, projectID); err != nil {
		return nil, err
	}
	return m.store.ListWorkspacesByProject(ctx, projectID)
}

// CreateWorkspace 先创建磁盘 git worktree 再写 SQLite；若写库失败则执行补偿回滚清理刚建好的目录和分支
func (m *Manager) CreateWorkspace(ctx context.Context, projectID, name, baseBranch, goal string) (model.Workspace, error) {
	cleanName := strings.TrimSpace(name)
	if err := validateWorkspaceName(cleanName); err != nil {
		return model.Workspace{}, err
	}

	project, err := m.store.GetProject(ctx, projectID)
	if err != nil {
		return model.Workspace{}, err
	}

	resolvedBase := strings.TrimSpace(baseBranch)
	if resolvedBase == "" {
		resolvedBase = project.DefaultBranch
	}

	branchName := "loom/" + cleanName
	worktreePath := filepath.Join(project.RepoPath, git.WorktreeDirName, cleanName)

	// 1. 先动磁盘：建真实 Worktree（绝大多数校验失败如分支重名/基分支无效都在此处拦截，不污染 DB）
	if err := git.AddWorktree(ctx, project.RepoPath, worktreePath, branchName, resolvedBase); err != nil {
		return model.Workspace{}, err
	}

	ws := model.Workspace{
		ID:           uuid.NewString(),
		ProjectID:    project.ID,
		Name:         cleanName,
		Branch:       branchName,
		WorktreePath: worktreePath,
		Goal:         strings.TrimSpace(goal),
		Status:       model.WorkspaceStatusActive,
		CreatedAt:    time.Now().UTC(),
	}

	// 2. 再记账本：写入 SQLite
	if err := m.store.CreateWorkspace(ctx, ws); err != nil {
		// 失败补偿（擦屁股）：使用独立超时的背景上下文，防止原 HTTP 请求取消导致清理中断
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if rmErr := git.RemoveWorktree(rollbackCtx, project.RepoPath, worktreePath, true); rmErr != nil {
			log.Printf("compensation failed: remove worktree %s: %v", worktreePath, rmErr)
		}
		if brErr := git.DeleteBranch(rollbackCtx, project.RepoPath, branchName, true); brErr != nil {
			log.Printf("compensation failed: delete branch %s: %v", branchName, brErr)
		}
		return model.Workspace{}, err
	}

	return ws, nil
}

// DeleteWorkspace 先清理磁盘 Worktree（受 force 保护），成功后再删分支和数据库记录
func (m *Manager) DeleteWorkspace(ctx context.Context, workspaceID string, force bool) error {
	ws, err := m.store.GetWorkspace(ctx, workspaceID)
	if err != nil {
		return err
	}

	project, err := m.store.GetProject(ctx, ws.ProjectID)
	if err != nil {
		return err
	}

	// 1. 先删磁盘 Worktree
	if err := git.RemoveWorktree(ctx, project.RepoPath, ws.WorktreePath, force); err != nil {
		if errors.Is(err, git.ErrWorktreeNotFound) {
			// 僵尸目录兜底：用户可能已在资源管理器手动删掉了目录，清理 Git 残留元数据后继续删账本
			if pruneErr := git.PruneWorktrees(ctx, project.RepoPath); pruneErr != nil {
				log.Printf("prune worktrees warning for %s: %v", project.RepoPath, pruneErr)
			}
		} else {
			// 例如 ErrWorktreeDirty 且 force=false：中止删除，保留账本记录等待用户确认
			return err
		}
	}

	// 2. 尽力清理对应的 loom/<name> 分支（分支不存在或未合并时不阻断删除主流程）
	if err := git.DeleteBranch(ctx, project.RepoPath, ws.Branch, force); err != nil {
		log.Printf("delete branch %s skipped/warning: %v", ws.Branch, err)
	}

	// 3. 最后删除 SQLite 账本记录
	return m.store.DeleteWorkspace(ctx, workspaceID)
}

func validateWorkspaceName(name string) error {
	if !workspaceNamePattern.MatchString(name) ||
		strings.Contains(name, "..") ||
		strings.HasSuffix(name, ".") ||
		strings.HasSuffix(name, ".lock") {
		return fmt.Errorf("%w: 任务名仅支持字母、数字、点、下划线和短横线，且不能以短横线开头", ErrInvalidInput)
	}
	return nil
}
