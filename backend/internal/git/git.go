package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const defaultTimeout = 15 * time.Second

// 哨兵错误：解耦底层 Git stderr 文本与上层业务逻辑/HTTP 状态码映射
var (
	ErrNotGitRepo        = errors.New("not a git repository")
	ErrInvalidBranchName = errors.New("invalid git branch name")
	ErrBranchExists      = errors.New("git branch already exists")
	ErrInvalidBaseBranch = errors.New("invalid base branch or reference")
	ErrWorktreeExists    = errors.New("worktree path already exists")
	ErrWorktreeDirty     = errors.New("worktree contains modified or untracked files")
	ErrWorktreeNotFound  = errors.New("worktree not found")
)

var validBranchPattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._/-]*$`)

// CommandError 封装底层 git CLI 执行失败的上下文，便于日志排查与错误分类
type CommandError struct {
	Args   []string
	Stderr string
	Err    error
}

func (e *CommandError) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("git %s: %v (%s)", strings.Join(e.Args, " "), e.Err, e.Stderr)
	}
	return fmt.Sprintf("git %s: %v", strings.Join(e.Args, " "), e.Err)
}

func (e *CommandError) Unwrap() error {
	return e.Err
}

// NormalizePath 统一将 Git 输出的斜杠路径转换为当前操作系统的规范路径（解决 Windows 正反斜杠差异）
func NormalizePath(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return ""
	}
	return filepath.Clean(filepath.FromSlash(trimmed))
}

// ValidateBranchName 校验分支名合法性，同时阻断 "-" 开头参数注入与非法 Git ref 字符
func ValidateBranchName(branch string) error {
	if branch == "" || len(branch) > 128 {
		return fmt.Errorf("%w: %q", ErrInvalidBranchName, branch)
	}
	if !validBranchPattern.MatchString(branch) {
		return fmt.Errorf("%w: %q", ErrInvalidBranchName, branch)
	}
	if strings.Contains(branch, "..") ||
		strings.Contains(branch, "//") ||
		strings.Contains(branch, "/.") ||
		strings.HasSuffix(branch, "/") ||
		strings.HasSuffix(branch, ".") ||
		strings.HasSuffix(branch, ".lock") {
		return fmt.Errorf("%w: %q", ErrInvalidBranchName, branch)
	}
	return nil
}

// runGit 以无 Shell 方式安全执行 git 命令，默认附带超时控制与防交互卡死环境变量
func runGit(ctx context.Context, dir string, args ...string) (string, error) {
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, defaultTimeout)
		defer cancel()
	}

	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	// 禁用交互式密码提示防止进程挂起；强制英文错误输出以便可靠解析
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "LC_ALL=C")

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", &CommandError{
			Args:   args,
			Stderr: strings.TrimSpace(stderr.String()),
			Err:    err,
		}
	}

	return stdout.String(), nil
}

// ValidateRepo 校验给定目录是否位于有效的 Git 仓库内，并返回规范化后的仓库根目录绝对路径
func ValidateRepo(ctx context.Context, dir string) (string, error) {
	cleaned := NormalizePath(dir)
	if cleaned == "" {
		return "", fmt.Errorf("%w: empty path", ErrNotGitRepo)
	}

	info, err := os.Stat(cleaned)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNotGitRepo, err)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("%w: path is not a directory", ErrNotGitRepo)
	}

	out, err := runGit(ctx, cleaned, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrNotGitRepo, err)
	}

	root := NormalizePath(out)
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return root, nil
	}
	return absRoot, nil
}

// DefaultBranch 探测仓库默认主分支，采用多级降级策略以兼容无远程 origin 的纯本地仓库
func DefaultBranch(ctx context.Context, repoPath string) (string, error) {
	// 1. 优先读取远程 origin/HEAD
	if out, err := runGit(ctx, repoPath, "symbolic-ref", "--short", "refs/remotes/origin/HEAD"); err == nil {
		branch := strings.TrimSpace(out)
		branch = strings.TrimPrefix(branch, "origin/")
		if branch != "" {
			return branch, nil
		}
	}

	// 2. 检查常见本地主分支 main / master
	for _, candidate := range []string{"main", "master"} {
		if _, err := runGit(ctx, repoPath, "show-ref", "--verify", "--quiet", "refs/heads/"+candidate); err == nil {
			return candidate, nil
		}
	}

	// 3. 回退到当前检出分支
	if out, err := runGit(ctx, repoPath, "branch", "--show-current"); err == nil {
		if branch := strings.TrimSpace(out); branch != "" {
			return branch, nil
		}
	}

	// 4. 兼容刚 git init 尚无任何 commit 的仓库（unborn HEAD）
	if out, err := runGit(ctx, repoPath, "symbolic-ref", "--short", "HEAD"); err == nil {
		if branch := strings.TrimSpace(out); branch != "" {
			return branch, nil
		}
	}

	return "", fmt.Errorf("unable to determine default branch for %s", repoPath)
}

// ensureLocalExclude 幂等地向目标仓库 .git/info/exclude 写入本地忽略规则，避免污染仓库 .gitignore
func ensureLocalExclude(ctx context.Context, repoPath, pattern string) error {
	out, err := runGit(ctx, repoPath, "rev-parse", "--git-common-dir")
	if err != nil {
		return fmt.Errorf("resolve git common dir: %w", err)
	}

	commonDir := NormalizePath(out)
	if !filepath.IsAbs(commonDir) {
		commonDir = filepath.Join(repoPath, commonDir)
	}

	excludePath := filepath.Join(commonDir, "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(excludePath), 0o755); err != nil {
		return fmt.Errorf("create git info dir: %w", err)
	}

	existing, err := os.ReadFile(excludePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read git exclude file: %w", err)
	}

	for _, line := range strings.Split(strings.ReplaceAll(string(existing), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == pattern {
			return nil
		}
	}

	var buf bytes.Buffer
	buf.Write(existing)
	if len(existing) > 0 && existing[len(existing)-1] != '\n' {
		buf.WriteByte('\n')
	}
	buf.WriteString("# Loom managed worktrees\n")
	buf.WriteString(pattern)
	buf.WriteByte('\n')

	if err := os.WriteFile(excludePath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("write git exclude file: %w", err)
	}
	return nil
}
