# ADR-003：三层职责解耦与跨系统（磁盘 + SQLite）一致性补偿策略

* **状态**：已采纳（2026-12-24）
* **关联任务**：`T1.3`

## 背景

创建或删除 Loom 的任务工作区（Workspace）会同时修改两个独立系统：**文件系统 / Git Worktree** 与 **SQLite 数据库**。SQLite 的事务机制（`tx.Rollback`）无法回滚宿主机磁盘上的目录和 Git 分支；若直接把 Git 与 SQL 调用混写在 HTTP Handler 里，既难以测试，又容易产生“数据库有记录但目录不存在”或“目录残留但界面消失”的脏状态。

## 决策方案

1. **严格三层分层**：
   * `internal/server`：仅负责 HTTP 协议解析、参数提取与哨兵错误 → HTTP 状态码映射；
   * `internal/service`：唯一的跨资源编排层，掌控磁盘与数据库的执行顺序和失败补偿；
   * `internal/store` & `internal/git`：各自专注单一数据源，互不依赖。
2. **新建 Workspace：先磁盘，后账本，失败补偿回滚**：
   * 99% 的业务失败（分支重名、基分支无效、空仓库）发生在 `git.AddWorktree`，先动磁盘可避免无效写入 DB；
   * 若磁盘创建成功但 SQLite 写入失败，使用独立超时上下文（`context.Background()` + 10s，不受原 HTTP 请求取消影响）执行补偿清理 `RemoveWorktree(force=true)` 与 `DeleteBranch(force=true)`。
3. **删除 Workspace：先磁盘，后账本，兼顾防误删与僵尸目录恢复**：
   * 默认 `force=false`；遇到未提交改动返回 `409 WORKTREE_DIRTY` 并保留数据库记录，供前端触发用户二次确认；
   * 若目标目录已被用户在外部手动删除（`ErrWorktreeNotFound`），自动执行 `git worktree prune` 清理残留引用并照常删除数据库记录，防止出现无法删除的僵尸任务。
4. **移除 Project 红线**：
   * `DELETE /api/projects/{id}` 仅删除 SQLite 元数据，**严禁删除用户磁盘上的原始 Git 仓库**。
