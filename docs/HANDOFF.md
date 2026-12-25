# Loom — AI 接力交接文档（HANDOFF）

> 每次切换 AI（如从 Antigravity/Gemini 切到 GPT，或切回）之前，让当前 AI 更新本文件；新 AI 接手时，只需让它先阅读 `docs/SPEC.md`、`docs/TASKS.md` 和本文件即可无损续写。

---

## 1. 当前进度快照

* **当前阶段**：`Phase 2 — PTY 伪终端引擎与 WebSocket 实时流（核心里程碑）`
* **当前待执行任务**：`T2.2 Agent 预设配置、启动对账与 Session REST + WebSocket 接口`
* **当前分支**：`master`（`T2.1` 已全部完成并通过真实 Windows ConPTY 集成测试）
* **最近一次验证结果**：`internal/pty` 8/8 PASS（含真实 Windows ConPTY 交互测试 0.23s），全量后端 `go test ./...` / `go vet` / `go build` 均通过

---

## 2. 已完成事项

* [x] 确定项目方向：基于 **Go + Vue 3** 的轻量级多 Agent 开发环境 **Loom（Mini-ADE）**，主打 Worktree 隔离 + Web 多终端 PTY + Diff 审查 + 跨 AI 无缝 Handoff。
* [x] 生成规范文档 `docs/SPEC.md`、`docs/TASKS.md`、`docs/HANDOFF.md`。
* [x] 完成 `T0.1`：建立 `.gitignore`、`backend/`（Go 1.27.3, `module loom`）与 `frontend/`（Vue 3.5 + Vite 8 + TS 6 + Pinia 4 + Tailwind CSS v4）。
* [x] 完成 `T0.2`：实现 Go 原生 HTTP 服务（`127.0.0.1:7788`、统一 JSON 信封、日志中间件、`signal.NotifyContext` 优雅关闭）与 Vue Vite Proxy + 强类型 `fetch` 封装联调。
* [x] 完成 `T1.1`：接入纯 Go SQLite（`modernc.org/sqlite v1.64.0`），实现 `internal/db`（URI DSN + `WAL` + `foreign_keys` + `MaxOpenConns(1)` + 事务化幂等版本迁移）、3 项核心单元测试、挂载至 `cmd/loom/main.go` 优雅关闭链，并沉淀 `docs/decisions/ADR-001-zero-cgo-and-sqlite.md`。
* [x] 完成 `T1.2`：实现 `internal/git`（安全无 Shell 命令执行器、防参数注入分支校验、`.git/info/exclude` 局部忽略、`ValidateRepo`、`DefaultBranch`、`AddWorktree`、`ListWorktrees`、`RemoveWorktree`、`DeleteBranch`、`PruneWorktrees`）、真实临时仓库集成测试，并沉淀 `docs/decisions/ADR-002-git-worktree-and-cli.md`。
* [x] 完成 `T1.3`：建立三层架构 `internal/model`、`internal/store`、`internal/service`（含新建 Worktree 写库失败补偿回滚、删除脏工作区拦截与僵尸目录自愈）与 `internal/server` 6 个 REST 接口，补齐 `httptest` 全链路集成测试，并沉淀 `docs/decisions/ADR-003-cross-resource-consistency.md`。
* [x] 完成 `T1.4`（**Phase 1 完工**）：搭建 Vue 3 三栏 ADE 主布局、Pinia `useWorkspaceStore`（带 `localStorage` 选中记忆）、导入本地仓库 / 新建 Worktree / `WORKTREE_DIRTY` 二次确认强删弹窗，并沉淀初版 `docs/ARCHITECTURE.md`。
* [x] 完成 `T2.1`：引入 `github.com/aymanbagabas/go-pty v0.2.3`，实现 `internal/pty`（256KB `RingBuffer`、`Session` 原子订阅 + 非阻塞扇出广播 + 切片防覆盖拷贝、`Manager` 读写锁总管与 `CloseAll`、Windows ConPTY 适配与 `exec.LookPath` 路径解析），跑通 8 项单元与真实 ConPTY 测试，沉淀 `ADR-004` 与 `docs/learning/go-pty-concurrency.md`。

---

## 3. 下一步精确行动

1. 执行 **`T2.2`（Agent 预设配置、启动对账与 Session REST + WebSocket 接口）**：
   * 先用「大白话比喻 + 时序图 + 伪代码」向用户对齐方案：Agent 预设列表（PowerShell / Claude Code / Codex / Gemini CLI / 自定义）、后端重启时的**孤儿会话对账**（把崩溃残留的 `running` 标为 `exited`）、删除 Workspace 前**先杀光关联 PTY 再删目录**（防 Windows 文件锁）、`gorilla/websocket` 读写分离双协程泵 + Ping/Pong 心跳 + **严格 `CheckOrigin` 防跨站 WebSocket 劫持（CSWSH）**；
   * 确认后引入 `github.com/gorilla/websocket`，实现 `internal/config`、扩展 `store`/`service`/`server` 并挂载 `ptyManager.CloseAll()` 到 `main.go` 优雅关闭链，补齐 WebSocket 集成测试与 `ADR-005`。
2. 随后进入 **`T2.3`**：Vue 集成 `@xterm/xterm` + `@xterm/addon-fit` 实现多标签实时交互终端，完成 **Phase 2**！

---

## 4. 环境备忘与已确认决策（避免踩坑）

* **本机环境**：Windows (`windows/amd64`) | Go `1.27.3`（`CGO_ENABLED=0`，`GOPATH=D:\go`，`GOMODCACHE=D:\go\pkg\mod`）| Node `v24.12.0` | Git `2.48.1` | `pnpm` 已安装。
* **Windows PowerShell 注意事项**：直接运行 `npm` 或 `pnpm` 时可能触发 PowerShell 脚本执行策略拦截（`AuthorizationManager check failed`），遇到时统一改用 **`pnpm.cmd`** 或 **`npm.cmd`**。
* **零 CGO 原则**：数据库坚持使用纯 Go 的 `modernc.org/sqlite`，PTY 使用支持 Windows ConPTY 的 `github.com/aymanbagabas/go-pty`，禁止引入需要 GCC/CGO 的依赖。
* **代码风格约定**：
  * 变量与函数使用标准英文，复杂逻辑用简体中文写注释；
  * TypeScript 严禁使用 `any` 和 `@ts-ignore`；另外当前 `tsconfig.app.json` 开启了 `erasableSyntaxOnly: true`（TS 6 规范），**禁止使用 TS `enum`**，统一用字符串字面量联合类型（`type Status = 'active' | 'merged'`）；
  * **协作与学习模式（已更新）**：**AI 主导代码实现 + 用户主导技术理解与架构决策**。讲解风格坚持 **「大白话比喻 + 必要架构图」**（初学者友好视角，少堆黑话）；提供给用户的 **Git Commit 信息一律使用中文**。每个重要任务按「1. 方案对比 + 图/伪代码 + A/B/C 分级对齐 → 2. AI 落地代码与测试 → 3. 架构复盘 + 核心代码导读 + 思考题 → 4. 按需沉淀 `ARCHITECTURE.md` / `decisions/ADR-*.md` / `learning/*.md`」推进。

---

## 5. 切换 AI 时的开场 Prompt（直接复制发送即可）

```text
请先阅读项目中的 docs/SPEC.md、docs/TASKS.md 和 docs/HANDOFF.md。
严格按照 SPEC 的技术栈和规范（Go 零 CGO、TS 禁用 any、Windows 优先兼容），
从 HANDOFF.md 里的“下一步精确行动”开始，一步一步带着我继续开发，每完成一个小任务后帮我更新 TASKS.md 和 HANDOFF.md。
```
