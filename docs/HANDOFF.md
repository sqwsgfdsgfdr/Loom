# Loom — AI 接力交接文档（HANDOFF）

> 每次切换 AI（如从 Antigravity/Gemini 切到 GPT，或切回）之前，让当前 AI 更新本文件；新 AI 接手时，只需让它先阅读 `docs/SPEC.md`、`docs/TASKS.md` 和本文件即可无损续写。

---

## 1. 当前进度快照

* **当前阶段**：`Phase 0 — 项目脚手架与开发环境打通`
* **当前待执行任务**：`T0.2 前后端联调打通（Health Check + Vite Proxy）`
* **当前分支**：`master` / 初始提交 `7292b77`（`T0.1` 骨架文件已就绪待提交）
* **最近一次验证结果**：`T0.1` 全部通过（`go run ./cmd/loom`、`go build ./...`、`pnpm.cmd run build` 均成功）

---

## 2. 已完成事项

* [x] 确定项目方向：基于 **Go + Vue 3** 的轻量级多 Agent 开发环境 **Loom（Mini-ADE）**，主打 Worktree 隔离 + Web 多终端 PTY + Diff 审查 + 跨 AI 无缝 Handoff。
* [x] 生成规范文档 `docs/SPEC.md`、`docs/TASKS.md`、`docs/HANDOFF.md`。
* [x] 完成 `T0.1`：建立 `.gitignore`、`backend/`（Go 1.27.3, `module loom`）与 `frontend/`（Vue 3.5 + Vite 8 + TS 6 + Pinia 4 + Tailwind CSS v4）。

---

## 3. 下一步精确行动

1. 执行 **`T0.2`**：
   * 后端新增 `internal/server/response.go`（统一 `data` / `error` JSON 响应工具）与 `internal/server/server.go`（挂载 `GET /api/health` 与请求日志中间件）；
   * 修改 `backend/cmd/loom/main.go` 启动 `127.0.0.1:7788` 并通过 `signal.NotifyContext` 实现优雅关闭；
   * 前端在 `frontend/vite.config.ts` 配置 `/api` 和 `/ws` 代理；新增 `src/types/api.ts`、`src/api/client.ts`，在 `App.vue` 调用 `/api/health` 展示连接状态。
2. 随后进入 **`Phase 1 / T1.1`**：接入纯 Go SQLite（`modernc.org/sqlite`）建表迁移。

---

## 4. 环境备忘与已确认决策（避免踩坑）

* **本机环境**：Windows (`windows/amd64`) | Go `1.27.3` | Node `v24.12.0` | Git `2.48.1` | `pnpm` 已安装。
* **Windows PowerShell 注意事项**：直接运行 `npm` 或 `pnpm` 时可能触发 PowerShell 脚本执行策略拦截（`AuthorizationManager check failed`），遇到时统一改用 **`pnpm.cmd`** 或 **`npm.cmd`**。
* **零 CGO 原则**：数据库坚持使用纯 Go 的 `modernc.org/sqlite`，PTY 使用支持 Windows ConPTY 的 `github.com/aymanbagabas/go-pty`，禁止引入需要 GCC/CGO 的依赖。
* **代码风格约定**：
  * 变量与函数使用标准英文，复杂逻辑用简体中文写注释；
  * TypeScript 严禁使用 `any` 和 `@ts-ignore`；另外当前 `tsconfig.app.json` 开启了 `erasableSyntaxOnly: true`（TS 6 规范），**禁止使用 TS `enum`**，统一用字符串字面量联合类型（`type Status = 'active' | 'merged'`）；
  * 教学式推进：手把手带写模式，每一步先讲清设计思路和关键知识点，由用户亲手编写并验证，AI 负责 Review 和同步进度文档。

---

## 5. 切换 AI 时的开场 Prompt（直接复制发送即可）

```text
请先阅读项目中的 docs/SPEC.md、docs/TASKS.md 和 docs/HANDOFF.md。
严格按照 SPEC 的技术栈和规范（Go 零 CGO、TS 禁用 any、Windows 优先兼容），
从 HANDOFF.md 里的“下一步精确行动”开始，一步一步带着我继续开发，每完成一个小任务后帮我更新 TASKS.md 和 HANDOFF.md。
```
