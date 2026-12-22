# ADR-002：采用 Git Worktree 实现任务隔离并封装系统 Git CLI

* **状态**：已采纳（2026-12-22）
* **关联任务**：`T1.2`

## 背景

Loom 的核心定位是在同一本地代码仓库中并行运行多个 CLI 编码 Agent（Claude Code、Codex、Gemini CLI 等），同时保持极低启动延迟、共享本机工具链登录态，且互不污染工作区文件与 Git 分支。

## 备选方案

1. **方案 A：每个任务独立 `git clone`**
   * 缺点：占用多倍磁盘空间，且各克隆仓库分支相互割裂，合并代码需要来回 push/fetch。
2. **方案 B：每个任务起一个 Docker 容器**
   * 缺点：环境配置重、启动慢，且本机已认证的 CLI Agent 凭据与语言工具链难以直接复用。
3. **方案 C：使用 `go-git` 或 `git2go`（`libgit2`）操作仓库**
   * 缺点：`go-git` 对 `git worktree` 支持不完整；`git2go` 强依赖 CGO 违反 `ADR-001`。
4. **方案 D（已选）：`git worktree` 隔离 + `os/exec.CommandContext` 封装本机 `git` CLI**
   * 优点：多个工作区共享单一 `.git` 对象库，毫秒级创建、提交历史互通、天然支持系统 Git 配置；无 CGO 依赖。
   * 缺点：依赖用户 PATH 中存在 `git`；同分支不可被多个 worktree 重复检出；Windows 下若有存活终端进程占用 worktree 目录会导致删除失败。

## 关键工程约定

* 所有 `git` 命令通过 `exec.CommandContext` 数组传参（严禁经过 Shell 拼接），统一设置 `GIT_TERMINAL_PROMPT=0` 与 `LC_ALL=C`，并由 `ValidateBranchName` 阻断 `-` 开头参数注入。
* Worktree 默认存放于 `<repo>/.loom-worktrees/<name>`，创建时自动幂等写入 `<repo>/.git/info/exclude`，确保不污染目标项目的 `.gitignore` 与 `git status`。
* 面向 Phase 2：删除 Workspace 时必须严格遵循「先终止关联 PTY 进程，再调用 `RemoveWorktree`」的顺序，避免 Windows 文件锁冲突。
