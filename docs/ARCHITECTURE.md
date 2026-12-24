# Loom 实际系统架构（ARCHITECTURE）

> 本文档记录 Loom **已落地代码**的实际模块边界、运行时数据流与关键工程约束，随每个 Phase 完工增量更新。规范定义见 [SPEC.md](./SPEC.md)，关键设计取舍见 `decisions/ADR-*.md`。

---

## 1. 当前已落地全景（截至 Phase 1 完工）

```mermaid
flowchart TD
    subgraph Frontend["前端 Vue 3 + TypeScript + Pinia (frontend/src)"]
        App["App.vue (三栏 ADE 主布局 + 顶部状态栏)"]
        Sidebar["Sidebar.vue + 3 个交互弹窗"]
        Pinia["stores/workspace.ts (Pinia 共享白板 + localStorage 选中记忆)"]
        Client["api/client.ts (强类型 fetch + ApiClientError)"]
    end

    subgraph Proxy["Vite Dev Proxy (:5173 -> 127.0.0.1:7788)"]
        P["同源转发 /api/* 与 /ws/*"]
    end

    subgraph Backend["Go 后端控制面 (backend/)"]
        Main["cmd/loom/main.go<br/>(signal.NotifyContext 优雅启停总线)"]
        Server["internal/server<br/>(路由 / 日志中间件 / 错误码映射)"]
        Service["internal/service<br/>(跨资源编排 + 失败补偿回滚 + 僵尸目录自愈)"]
        Store["internal/store<br/>(SQLite CRUD)"]
        Git["internal/git<br/>(安全无 Shell 命令执行器 + Worktree 引擎)"]
        DB["internal/db<br/>(modernc/sqlite WAL + 事务版本迁移)"]
    end

    subgraph Host["本机底层资源"]
        SQLite[("~/.loom/loom.db")]
        Worktrees[("<repo>/.loom-worktrees/<name>")]
    end

    App --> Sidebar
    App --> Pinia
    Sidebar --> Pinia
    Pinia --> Client
    Client --> P --> Server
    Main -. "管控启停顺序" .-> Server
    Main -. "Shutdown 后关闭" .-> DB
    Server --> Service
    Service --> Store --> DB --> SQLite
    Service --> Git --> Worktrees
```

---

## 2. 已落地模块职责速查

### 2.1 Go 后端（`backend/`）
* `cmd/loom/main.go`：拆出 `run(ctx) error`，确保无论是正常 `Ctrl+C` 还是启动报错，严格按 **「先停 HTTP 流量 → 再关闭 SQLite」** 的顺序执行清理。
* `internal/db`：零 CGO 纯 Go SQLite（`modernc.org/sqlite`），通过 URI DSN + 显式探活开启 `WAL`、`foreign_keys=ON`、`busy_timeout=5000`，以 `MaxOpenConns(1)` 消除并发写锁冲突，并内置 `schema_migrations` 事务迁移（见 [ADR-001](./decisions/ADR-001-zero-cgo-and-sqlite.md)）。
* `internal/git`：通过唯一出口 `runGit` 以无 Shell 数组传参调用本机 `git`（附 15s 超时、`GIT_TERMINAL_PROMPT=0`、`LC_ALL=C`），并自动将 `.loom-worktrees/` 写入目标仓库 `.git/info/exclude` 防止污染 `git status`（见 [ADR-002](./decisions/ADR-002-git-worktree-and-cli.md)）。
* `internal/model` & `internal/store`：领域结构体与 SQLite 纯 CRUD，确保空集合序列化为 `[]` 而非 `null`。
* `internal/service`：协调磁盘 Worktree 与 SQLite 的一致性——新建先磁盘后账本（写库失败用独立 10s 上下文补偿清理目录与分支）；删除先磁盘后账本（遇脏目录返回 `ErrWorktreeDirty` 保护，遇已手动删除的目录自动 `prune` 防止僵尸任务，见 [ADR-003](./decisions/ADR-003-cross-resource-consistency.md)）。
* `internal/server`：原生 Go 1.22+ 路由、`loggingMiddleware`、`decodeJSON`（1MB 上限）及集中式 `writeServiceError` 错误码映射。

### 2.2 Vue 前端（`frontend/`）
* `src/types/api.ts` & `src/api/client.ts`：与 Go JSON 严格对齐的强类型契约，无 `any`、无 TS `enum`（兼容 TS 6 `erasableSyntaxOnly`）。
* `src/stores/workspace.ts`：三栏组件共享的 Pinia Store，负责并行拉取项目与任务、记忆 `activeWorkspaceId` 到 `localStorage`，以及所有增删查状态同步。
* `src/components/` & `src/App.vue`：三栏暗色 ADE 布局；左侧栏支持导入仓库、新建 Worktree、以及基于 `WORKTREE_DIRTY` 错误码触发 `ForceDeleteModal` 二次确认强制删除。

---

## 3. 待接入架构（Phase 2 ~ Phase 4 预留挂点）

1. **Phase 2（PTY 伪终端与 WebSocket 实时流）**：
   * 后端新增 `internal/pty`（`RingBuffer` + `go-pty` ConPTY + 广播订阅）并在 `main.go` 优雅关闭链中挂载 `ptyManager.CloseAll()`；
   * 前端在 `App.vue` 中间主工作区替换为多标签 `TerminalPane.vue`（`@xterm/xterm`）。
2. **Phase 3（Diff 审查与 Git 操作）**：
   * 扩展 `internal/git`（`Status` / `Diff` / `Commit` / `Merge`），并在 `App.vue` 右侧栏接入变更文件树与红绿 Diff 视图。
3. **Phase 4（跨 AI Handoff 与单文件分发）**：
   * 新增 `internal/handoff` 上下文打包器与前端一键交接弹窗；通过 Go `//go:embed` 将 `frontend/dist` 打包进单个 `loom.exe`。
