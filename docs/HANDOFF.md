# Loom — AI 接力交接文档（HANDOFF）

> 每次切换 AI（如从 Antigravity/Gemini 切到 GPT，或切回）之前，让当前 AI 更新本文件；新 AI 接手时，只需让它先阅读 `docs/SPEC.md`、`docs/TASKS.md` 和本文件即可无损续写。

---

## 1. 当前进度快照

* **当前阶段**：`Phase 1 — 项目管理与 Git Worktree 隔离引擎`
* **当前待执行任务**：`T1.2 Git 基础命令封装（internal/git）`
* **当前分支**：`master`（`T1.1` 已完成并全部通过单元测试）
* **最近一次验证结果**：`go test -v ./...`（`internal/db` 3/3 PASS，0.888s）、`go vet ./...`、`go build ./...` 全部通过

---

## 2. 已完成事项

* [x] 确定项目方向：基于 **Go + Vue 3** 的轻量级多 Agent 开发环境 **Loom（Mini-ADE）**，主打 Worktree 隔离 + Web 多终端 PTY + Diff 审查 + 跨 AI 无缝 Handoff。
* [x] 生成规范文档 `docs/SPEC.md`、`docs/TASKS.md`、`docs/HANDOFF.md`。
* [x] 完成 `T0.1`：建立 `.gitignore`、`backend/`（Go 1.27.3, `module loom`）与 `frontend/`（Vue 3.5 + Vite 8 + TS 6 + Pinia 4 + Tailwind CSS v4）。
* [x] 完成 `T0.2`：实现 Go 原生 HTTP 服务（`127.0.0.1:7788`、统一 JSON 信封、日志中间件、`signal.NotifyContext` 优雅关闭）与 Vue Vite Proxy + 强类型 `fetch` 封装联调。
* [x] 完成 `T1.1`：接入纯 Go SQLite（`modernc.org/sqlite v1.64.0`），实现 `internal/db`（URI DSN + `WAL` + `foreign_keys` + `MaxOpenConns(1)` + 事务化幂等版本迁移）、3 项核心单元测试、挂载至 `cmd/loom/main.go` 优雅关闭链，并沉淀 `docs/decisions/ADR-001-zero-cgo-and-sqlite.md`。

---

## 3. 下一步精确行动

1. 执行 **`T1.2`（Git 基础命令封装 `internal/git`）**：
   * 先对齐设计方案（为何封装 `git` CLI 而非 `go-git`/`libgit2`、安全防命令注入与 `os/exec.CommandContext` 超时控制、Windows 路径规范化与分支名校验、Worktree 生命周期流程）；
   * 确认后由 AI 实现 `internal/git` 并使用 `t.TempDir()` 在真实临时 Git 仓库上跑通 `ValidateRepo`、`DefaultBranch`、`AddWorktree`、`ListWorktrees`、`RemoveWorktree` 集成测试。
2. 随后进入 **`T1.3`**：`internal/store` + 跨资源编排（Worktree 创建与写库失败补偿回滚）+ Project/Workspace REST API。

---

## 4. 环境备忘与已确认决策（避免踩坑）

* **本机环境**：Windows (`windows/amd64`) | Go `1.27.3`（`CGO_ENABLED=0`，`GOPATH=D:\go`，`GOMODCACHE=D:\go\pkg\mod`）| Node `v24.12.0` | Git `2.48.1` | `pnpm` 已安装。
* **Windows PowerShell 注意事项**：直接运行 `npm` 或 `pnpm` 时可能触发 PowerShell 脚本执行策略拦截（`AuthorizationManager check failed`），遇到时统一改用 **`pnpm.cmd`** 或 **`npm.cmd`**。
* **零 CGO 原则**：数据库坚持使用纯 Go 的 `modernc.org/sqlite`，PTY 使用支持 Windows ConPTY 的 `github.com/aymanbagabas/go-pty`，禁止引入需要 GCC/CGO 的依赖。
* **代码风格约定**：
  * 变量与函数使用标准英文，复杂逻辑用简体中文写注释；
  * TypeScript 严禁使用 `any` 和 `@ts-ignore`；另外当前 `tsconfig.app.json` 开启了 `erasableSyntaxOnly: true`（TS 6 规范），**禁止使用 TS `enum`**，统一用字符串字面量联合类型（`type Status = 'active' | 'merged'`）；
  * **协作与学习模式（已更新）**：**AI 主导代码实现 + 用户主导技术理解与架构决策**。每个重要任务按「1. 方案对比 + 图/伪代码 + A/B/C 分级对齐 → 2. AI 落地代码与测试 → 3. 架构复盘 + 核心代码导读 + 思考题 → 4. 按需沉淀 `ARCHITECTURE.md` / `decisions/ADR-*.md` / `learning/*.md`」推进。

---

## 5. 切换 AI 时的开场 Prompt（直接复制发送即可）

```text
请先阅读项目中的 docs/SPEC.md、docs/TASKS.md 和 docs/HANDOFF.md。
严格按照 SPEC 的技术栈和规范（Go 零 CGO、TS 禁用 any、Windows 优先兼容），
从 HANDOFF.md 里的“下一步精确行动”开始，一步一步带着我继续开发，每完成一个小任务后帮我更新 TASKS.md 和 HANDOFF.md。
```
