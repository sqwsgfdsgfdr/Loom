# Loom — AI 接力交接文档（HANDOFF）

> 每次切换 AI（如从 Antigravity/Gemini 切到 GPT，或切回）之前，让当前 AI 更新本文件；新 AI 接手时，只需让它先阅读 `docs/SPEC.md`、`docs/TASKS.md` 和本文件即可无损续写。

---

## 1. 当前进度快照

* **当前阶段**：`Phase 0 — 项目脚手架与开发环境打通`
* **当前待执行任务**：`T0.1 初始化仓库与双端工程骨架`
* **当前分支**：尚未初始化 Git 仓库
* **最近一次验证结果**：已完成本地环境探测，文档已落盘

---

## 2. 已完成事项

* [x] 确定项目方向：基于 **Go + Vue 3** 的轻量级多 Agent 开发环境 **Loom（Mini-ADE）**，主打 Worktree 隔离 + Web 多终端 PTY + Diff 审查 + 跨 AI 无缝 Handoff。
* [x] 生成规范文档 `docs/SPEC.md`、`docs/TASKS.md`、`docs/HANDOFF.md`。

---

## 3. 下一步精确行动

1. 执行 **`T0.1`**：
   * 在 `D:\MyProject\Loom` 下初始化 Git 仓库并创建 `.gitignore`；
   * 创建 `backend/` 并初始化 `go.mod`（模块名 `loom`）；
   * 创建 `frontend/`（Vite + Vue 3 + TypeScript + Tailwind CSS + Pinia）；
   * 指导用户亲自运行验证命令，确认双端空架子可编译、可启动。
2. 随后进入 **`T0.2`**：打通 Go `GET /api/health` 与 Vue Vite Proxy 联调。

---

## 4. 环境备忘与已确认决策（避免踩坑）

* **本机环境**：Windows (`windows/amd64`) | Go `1.27.3` | Node `v24.12.0` | Git `2.48.1` | `pnpm` 已安装。
* **Windows PowerShell 注意事项**：直接运行 `npm` 或 `pnpm` 时可能触发 PowerShell 脚本执行策略拦截（`AuthorizationManager check failed`），遇到时统一改用 **`pnpm.cmd`** 或 **`npm.cmd`**。
* **零 CGO 原则**：数据库坚持使用纯 Go 的 `modernc.org/sqlite`，PTY 使用支持 Windows ConPTY 的 `github.com/aymanbagabas/go-pty`，禁止引入需要 GCC/CGO 的依赖。
* **代码风格约定**：
  * 变量与函数使用标准英文，复杂逻辑用简体中文写注释；
  * TypeScript 严禁使用 `any` 和 `@ts-ignore`；
  * 教学式推进：每一步先讲清设计思路和关键知识点，再动手写代码与验证。

---

## 5. 切换 AI 时的开场 Prompt（直接复制发送即可）

```text
请先阅读项目中的 docs/SPEC.md、docs/TASKS.md 和 docs/HANDOFF.md。
严格按照 SPEC 的技术栈和规范（Go 零 CGO、TS 禁用 any、Windows 优先兼容），
从 HANDOFF.md 里的“下一步精确行动”开始，一步一步带着我继续开发，每完成一个小任务后帮我更新 TASKS.md 和 HANDOFF.md。
```
