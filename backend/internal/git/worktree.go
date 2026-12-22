package git

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// WorktreeDirName 存放 Loom 托管 Worktree 的默认隐藏子目录名
const WorktreeDirName = ".loom-worktrees"

// WorktreeInfo 表示 git worktree list --porcelain 解析出的单个工作区状态
type WorktreeInfo struct {
	Path     string `json:"path"`
	Head     string `json:"head"`
	Branch   string `json:"branch"`
	Detached bool   `json:"detached"`
	Bare     bool   `json:"bare"`
	Prunable bool   `json:"prunable"`
}

// AddWorktree 基于 baseBranch 创建新分支 branchName，并检出到独立的 worktreePath 目录
func AddWorktree(ctx context.Context, repoPath, worktreePath, branchName, baseBranch string) error {
	if err := ValidateBranchName(branchName); err != nil {
		return err
	}
	if err := ValidateBranchName(baseBranch); err != nil {
		return fmt.Errorf("%w: %v", ErrInvalidBaseBranch, err)
	}

	absWorktree, err := filepath.Abs(NormalizePath(worktreePath))
	if err != nil {
		return fmt.Errorf("resolve worktree path: %w", err)
	}

	if _, err := os.Stat(absWorktree); err == nil {
		return fmt.Errorf("%w: %s", ErrWorktreeExists, absWorktree)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat worktree path: %w", err)
	}

	// 将 .loom-worktrees/ 写入 .git/info/exclude，防止污染目标仓库 git status
	if err := ensureLocalExclude(ctx, repoPath, WorktreeDirName+"/"); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(absWorktree), 0o755); err != nil {
		return fmt.Errorf("create worktrees parent dir: %w", err)
	}

	_, err = runGit(ctx, repoPath, "worktree", "add", "-b", branchName, absWorktree, baseBranch)
	if err != nil {
		return classifyWorktreeAddError(err)
	}
	return nil
}

// ListWorktrees 返回仓库当前登记的所有 Worktree（含主工作区）
func ListWorktrees(ctx context.Context, repoPath string) ([]WorktreeInfo, error) {
	out, err := runGit(ctx, repoPath, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return parseWorktreePorcelain(out), nil
}

// RemoveWorktree 移除指定路径的 Worktree；force=false 时若存在未提交改动将返回 ErrWorktreeDirty
func RemoveWorktree(ctx context.Context, repoPath, worktreePath string, force bool) error {
	absWorktree, err := filepath.Abs(NormalizePath(worktreePath))
	if err != nil {
		return fmt.Errorf("resolve worktree path: %w", err)
	}

	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, absWorktree)

	_, err = runGit(ctx, repoPath, args...)
	if err != nil {
		return classifyWorktreeRemoveError(err)
	}
	return nil
}

// DeleteBranch 删除指定本地分支；force=true 对应 git branch -D
func DeleteBranch(ctx context.Context, repoPath, branchName string, force bool) error {
	if err := ValidateBranchName(branchName); err != nil {
		return err
	}

	flag := "-d"
	if force {
		flag = "-D"
	}

	_, err := runGit(ctx, repoPath, "branch", flag, branchName)
	return err
}

// PruneWorktrees 清理磁盘目录已被外部手动删除的悬空 Worktree 元数据
func PruneWorktrees(ctx context.Context, repoPath string) error {
	_, err := runGit(ctx, repoPath, "worktree", "prune")
	return err
}

// parseWorktreePorcelain 解析 git worktree list --porcelain 的空行分段格式
func parseWorktreePorcelain(output string) []WorktreeInfo {
	normalized := strings.ReplaceAll(output, "\r\n", "\n")
	lines := strings.Split(normalized, "\n")

	var result []WorktreeInfo
	var current WorktreeInfo
	hasCurrent := false

	flush := func() {
		if hasCurrent && current.Path != "" {
			result = append(result, current)
		}
		current = WorktreeInfo{}
		hasCurrent = false
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}

		switch {
		case strings.HasPrefix(line, "worktree "):
			current.Path = NormalizePath(strings.TrimPrefix(line, "worktree "))
			hasCurrent = true
		case strings.HasPrefix(line, "HEAD "):
			current.Head = strings.TrimSpace(strings.TrimPrefix(line, "HEAD "))
		case strings.HasPrefix(line, "branch "):
			ref := strings.TrimSpace(strings.TrimPrefix(line, "branch "))
			current.Branch = strings.TrimPrefix(ref, "refs/heads/")
		case line == "detached":
			current.Detached = true
		case line == "bare":
			current.Bare = true
		case line == "prunable" || strings.HasPrefix(line, "prunable "):
			current.Prunable = true
		}
	}
	flush()

	return result
}

func classifyWorktreeAddError(err error) error {
	var cmdErr *CommandError
	if errors.As(err, &cmdErr) {
		lower := strings.ToLower(cmdErr.Stderr)
		switch {
		case strings.Contains(lower, "already exists"):
			return fmt.Errorf("%w: %v", ErrBranchExists, err)
		case strings.Contains(lower, "not a valid object name") || strings.Contains(lower, "invalid reference"):
			return fmt.Errorf("%w: %v", ErrInvalidBaseBranch, err)
		}
	}
	return err
}

func classifyWorktreeRemoveError(err error) error {
	var cmdErr *CommandError
	if errors.As(err, &cmdErr) {
		lower := strings.ToLower(cmdErr.Stderr)
		switch {
		case strings.Contains(lower, "contains modified or untracked files"):
			return fmt.Errorf("%w: %v", ErrWorktreeDirty, err)
		case strings.Contains(lower, "is not a working tree"):
			return fmt.Errorf("%w: %v", ErrWorktreeNotFound, err)
		}
	}
	return err
}
