package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// initTestRepo 在临时目录中创建一个包含初始 Commit 的真实 Git 仓库
func initTestRepo(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	dir := t.TempDir()

	// Windows 坑点防护：Git 会把 .git/objects 下的对象文件标记为只读(0444)，
	// 导致 Windows 下 testing.T.TempDir 的 os.RemoveAll 报 Access is denied。
	// t.Cleanup 按 LIFO 后进先出执行，因此此处先解除只读属性，再交给 TempDir 删除目录。
	t.Cleanup(func() {
		_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			_ = os.Chmod(path, 0o700)
			return nil
		})
	})

	if _, err := runGit(ctx, dir, "init", "-b", "main"); err != nil {
		t.Fatalf("git init failed: %v", err)
	}
	if _, err := runGit(ctx, dir, "config", "user.name", "Loom Test"); err != nil {
		t.Fatalf("git config user.name failed: %v", err)
	}
	if _, err := runGit(ctx, dir, "config", "user.email", "loom@example.com"); err != nil {
		t.Fatalf("git config user.email failed: %v", err)
	}

	readmePath := filepath.Join(dir, "README.md")
	if err := os.WriteFile(readmePath, []byte("# Test Repo\n"), 0o644); err != nil {
		t.Fatalf("write README failed: %v", err)
	}
	if _, err := runGit(ctx, dir, "add", "README.md"); err != nil {
		t.Fatalf("git add failed: %v", err)
	}
	if _, err := runGit(ctx, dir, "commit", "-m", "initial commit"); err != nil {
		t.Fatalf("git commit failed: %v", err)
	}

	return dir
}

func TestValidateRepoAndDefaultBranch(t *testing.T) {
	ctx := context.Background()
	repo := initTestRepo(t)

	// 1. 仓库根目录校验通过
	root, err := ValidateRepo(ctx, repo)
	if err != nil {
		t.Fatalf("ValidateRepo(root) failed: %v", err)
	}
	if !strings.EqualFold(root, repo) {
		t.Fatalf("expected repo root %q, got %q", repo, root)
	}

	// 2. 传入子目录也应归一化回仓库根目录
	subDir := filepath.Join(repo, "sub", "dir")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("mkdir subdir: %v", err)
	}
	subRoot, err := ValidateRepo(ctx, subDir)
	if err != nil {
		t.Fatalf("ValidateRepo(subdir) failed: %v", err)
	}
	if !strings.EqualFold(subRoot, root) {
		t.Fatalf("expected normalized root %q, got %q", root, subRoot)
	}

	// 3. 非 Git 目录必须返回 ErrNotGitRepo
	nonGitDir := t.TempDir()
	if _, err := ValidateRepo(ctx, nonGitDir); !errors.Is(err, ErrNotGitRepo) {
		t.Fatalf("expected ErrNotGitRepo, got %v", err)
	}

	// 4. 无远程 origin 的纯本地仓库应正确探测到 main
	branch, err := DefaultBranch(ctx, root)
	if err != nil {
		t.Fatalf("DefaultBranch() failed: %v", err)
	}
	if branch != "main" {
		t.Fatalf("expected default branch 'main', got %q", branch)
	}
}

func TestValidateBranchName(t *testing.T) {
	cases := []struct {
		name  string
		valid bool
	}{
		{"loom/feat-auth", true},
		{"main", true},
		{"fix_issue.123", true},
		{"", false},
		{"--force", false},
		{"-b", false},
		{"loom/feat..bad", false},
		{"loom//double", false},
		{"loom/.hidden", false},
		{"loom/space name", false},
		{`loom\backslash`, false},
		{"loom/end.lock", false},
		{"loom/trailing/", false},
	}

	for _, tc := range cases {
		err := ValidateBranchName(tc.name)
		if tc.valid && err != nil {
			t.Errorf("expected %q to be valid, got error: %v", tc.name, err)
		}
		if !tc.valid && !errors.Is(err, ErrInvalidBranchName) {
			t.Errorf("expected %q to fail with ErrInvalidBranchName, got: %v", tc.name, err)
		}
	}
}

func TestWorktreeLifecycleAndLocalExclude(t *testing.T) {
	ctx := context.Background()
	repo := initTestRepo(t)

	wtPath := filepath.Join(repo, WorktreeDirName, "feat-auth")
	branchName := "loom/feat-auth"

	// 1. 创建独立 Worktree
	if err := AddWorktree(ctx, repo, wtPath, branchName, "main"); err != nil {
		t.Fatalf("AddWorktree() failed: %v", err)
	}

	// 2. 验证主仓库 git status 干净（.loom-worktrees/ 已被 .git/info/exclude 忽略）
	statusOut, err := runGit(ctx, repo, "status", "--porcelain")
	if err != nil {
		t.Fatalf("git status failed: %v", err)
	}
	if strings.TrimSpace(statusOut) != "" {
		t.Fatalf("expected clean main repo status, got:\n%s", statusOut)
	}

	// 3. 列出所有 Worktree 并核对路径与分支
	worktrees, err := ListWorktrees(ctx, repo)
	if err != nil {
		t.Fatalf("ListWorktrees() failed: %v", err)
	}
	if len(worktrees) != 2 {
		t.Fatalf("expected 2 worktrees, got %d: %+v", len(worktrees), worktrees)
	}

	found := false
	for _, wt := range worktrees {
		if wt.Branch == branchName && strings.EqualFold(wt.Path, wtPath) {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("created worktree not found in ListWorktrees(): %+v", worktrees)
	}

	// 4. 重复创建同名分支应返回 ErrBranchExists
	anotherPath := filepath.Join(repo, WorktreeDirName, "feat-auth-2")
	if err := AddWorktree(ctx, repo, anotherPath, branchName, "main"); !errors.Is(err, ErrBranchExists) {
		t.Fatalf("expected ErrBranchExists, got: %v", err)
	}

	// 5. 在 Worktree 中写入未跟踪脏文件，非强制删除必须被拦截并返回 ErrWorktreeDirty
	dirtyFile := filepath.Join(wtPath, "dirty.txt")
	if err := os.WriteFile(dirtyFile, []byte("uncommitted work"), 0o644); err != nil {
		t.Fatalf("write dirty file: %v", err)
	}
	if err := RemoveWorktree(ctx, repo, wtPath, false); !errors.Is(err, ErrWorktreeDirty) {
		t.Fatalf("expected ErrWorktreeDirty on non-force remove, got: %v", err)
	}

	// 6. 强制删除 Worktree 并清理分支
	if err := RemoveWorktree(ctx, repo, wtPath, true); err != nil {
		t.Fatalf("RemoveWorktree(force=true) failed: %v", err)
	}
	if err := DeleteBranch(ctx, repo, branchName, true); err != nil {
		t.Fatalf("DeleteBranch() failed: %v", err)
	}

	// 7. 确认目录消失且仅剩主工作区
	if _, err := os.Stat(wtPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected worktree dir to be removed, stat err=%v", err)
	}
	remaining, err := ListWorktrees(ctx, repo)
	if err != nil {
		t.Fatalf("ListWorktrees() after remove failed: %v", err)
	}
	if len(remaining) != 1 {
		t.Fatalf("expected 1 remaining worktree, got %d", len(remaining))
	}
}
