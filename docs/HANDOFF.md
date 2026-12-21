# Loom — AI 接力交接文档（HANDOFF）

> 每次切换 AI（如从 Antigravity/Gemini 切到 GPT，或切回）之前，让当前 AI 更新本文件；新 AI 接手时，只需让它先阅读 `docs/SPEC.md`、`docs/TASKS.md` 和本文件即可无损续写。

---

## 1. 当前进度快照

* **当前阶段**：`Phase 1 — 项目管理与 Git Worktree 隔离引擎`
* **当前待执行任务**：`T1.1 SQLite 数据库层与自动建表迁移`
* **当前分支**：`master`（`T0.2` 代码已验收通过，建议先提交一次 Git）
* **最近一次验证结果**：`T0.2` 全部通过（`go build ./...`、`pnpm.cmd run build`、`/api/health` 实际 HTTP 响应均验证通过）

---

## 2. 已完成事项

* [x] 确定项目方向：基于 **Go + Vue 3** 的轻量级多 Agent 开发环境 **Loom（Mini-ADE）**，主打 Worktree 隔离 + Web 多终端 PTY + Diff 审查 + 跨 AI 无缝 Handoff。
* [x] 生成规范文档 `docs/SPEC.md`、`docs/TASKS.md`、`docs/HANDOFF.md`。
* [x] 完成 `T0.1`：建立 `.gitignore`、`backend/`（Go 1.27.3, `module loom`）与 `frontend/`（Vue 3.5 + Vite 8 + TS 6 + Pinia 4 + Tailwind CSS v4）。
* [x] 完成 `T0.2`：实现 Go 原生 HTTP 服务（`127.0.0.1:7788`、统一 JSON 信封、日志中间件、`signal.NotifyContext` 优雅关闭）与 Vue Vite Proxy + 强类型 `fetch` 封装联调。

---

## 3. 下一步精确行动

1. 执行 **`T1.1`（SQLite 数据库层与自动建表迁移）**：
   * 先与用户对齐技术方案（纯 Go `modernc.org/sqlite`、WAL 模式、外键约束、连接池设置 `MaxOpenConns(1)` 防 `SQLITE_BUSY`、Schema 迁移策略与数据库 ER 图）；
   * 用户确认后，由 AI 引入依赖、实现 `backend/internal/db` 并编写可重复建表单元测试；
   * 复盘核心知识点并更新文档，同时按需沉淀 `ADR-001`（零 CGO 工具链选择）。
2. 随后进入 **`T1.2`**：`internal/git` 基础命令封装（Worktree 创建/列出/删除 + 临时仓库自动化测试）。

---

## 4. 环境备忘与已确认决策（避免踩坑）

* **本机环境**：Windows (`windows/amd64`) | Go `1.27.3` | Node `v24.12.0` | Git `2.48.1` | `pnpm` 已安装。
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
