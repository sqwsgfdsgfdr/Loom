# Loom — 轻量级多 Agent 开发环境（Mini-ADE）架构规范

> 本文档是 **Loom** 项目的唯一架构事实来源（Single Source of Truth）。无论是人类开发者还是不同 AI 助手（Gemini / GPT 等）接手开发，都必须严格遵守本规范。

---

## 1. 项目定位与核心理念

**Loom** 是一个本地优先（Local-First）的轻量级 **ADE（Agentic Development Environment）**，灵感来自 T3 Code 与 Orca，用 **Go + Vue 3** 构建。

它的核心目标不是替代传统代码编辑器，而是提供一个**多 AI 编码 Agent 调度控制面**：
1. **Worktree 并行隔离**：每个开发任务自动分配独立的 `git worktree` 分支，多个 CLI Agent（Claude Code、Codex、Gemini CLI、OpenCode 或普通终端）并行修改代码互不冲突。
2. **Web 多终端编排**：通过 Go 后端管理真实 PTY（伪终端），在浏览器中同时监控、交互多个 Agent 终端会话。
3. **统一代码审查（Diff Review）**：集中查看每个 Worktree 的文件变更与 Diff，支持快速提交与合并。
4. **特色功能 —— 跨 AI 无缝交接（Handoff）**：当某个 AI 额度耗尽或卡壳时，一键汇总当前 Worktree 的任务状态、Git Diff 与终端近期日志，生成结构化交接包，无缝切给另一个 AI 续写。

---

## 2. 运行环境与技术栈约定

### 2.1 当前本地开发基准环境
* **OS**：Windows (`windows/amd64`)，代码需保持跨平台兼容（Windows 优先确保可用）
* **Go**：`1.27.x`（标准库优先，**严禁引入需要 CGO / GCC 的依赖**）
* **Node.js**：`24.x`，包管理器优先使用 `pnpm`（Windows PowerShell 下如遇执行策略拦截，使用 `pnpm.cmd` / `npm.cmd`）
* **Git**：`2.48+`（已加入系统 PATH）

### 2.2 后端技术栈（`backend/`）
* **HTTP 路由**：Go 标准库 `net/http`（利用 Go 1.22+ 方法与路径参数路由 `GET /api/projects/{id}`，不引入重型 Web 框架，便于学习原生 Go）
* **WebSocket**：`github.com/gorilla/websocket`
* **数据库**：纯 Go 实现的 SQLite 驱动 `modernc.org/sqlite` + 标准库 `database/sql`（零 CGO，数据文件默认存放在 `~/.loom/loom.db`）
* **PTY 伪终端**：`github.com/aymanbagabas/go-pty`（支持 Windows ConPTY 与 Unix PTY），必须封装在 `internal/pty` 抽象接口之后
* **Git 操作**：通过 `internal/git` 封装 `os/exec` 调用本机 `git` CLI，统一处理超时（`context.Context`）与编码
* **生产打包**：使用 Go `embed.FS` 将前端静态资源打包进单个 `loom.exe` 二进制文件

### 2.3 前端技术栈（`frontend/`）
* **框架**：Vue 3（`<script setup lang="ts">` Composition API）+ Vite + TypeScript（严格模式）
* **状态管理**：Pinia
* **样式**：Tailwind CSS（深色 IDE/ADE 风格为主）
* **终端组件**：`@xterm/xterm` + `@xterm/addon-fit` + `@xterm/addon-web-links`
* **代码规范硬性约束**：
  * **禁止使用 `any` 和 `@ts-ignore`**，所有接口请求、响应、WebSocket 消息均需定义明确的 TypeScript 类型。
  * 变量与函数名使用标准英文，复杂逻辑注释使用简体中文。
  * **不保留向后兼容包袱**：MVP 阶段重构数据结构或接口时直接破旧立新，保持代码极简干净。

---

## 3. 目录结构规划

```text
Loom/
├── docs/
│   ├── SPEC.md                 # 本架构规范文档
│   ├── TASKS.md                # 分阶段开发任务清单与验收标准
│   └── HANDOFF.md              # 双 AI 接力状态同步文档
├── backend/
│   ├── go.mod
│   ├── go.sum
│   ├── cmd/
│   │   └── loom/
│   │       └── main.go         # 程序入口（启动 HTTP/WS 服务、初始化 DB、挂载静态资源）
│   └── internal/
│       ├── config/             # 配置加载（端口、数据目录、Agent 预设）
│       ├── db/                 # SQLite 连接初始化与 Schema 迁移
│       ├── model/              # 核心领域模型（Project, Workspace, Session, Handoff）
│       ├── store/              # 数据访问层（CRUD 封装）
│       ├── git/                # Git 命令封装（worktree, status, diff, commit, merge）
│       ├── pty/                # PTY 会话生命周期管理 + 环形输出缓冲区（RingBuffer）
│       ├── handoff/            # 跨 AI 上下文交接包生成器
│       └── server/             # HTTP REST API + WebSocket 处理器 + 中间件
├── frontend/
│   ├── package.json
│   ├── tsconfig.json
│   ├── vite.config.ts          # 开发期代理 /api 和 /ws 到 Go 后端 (127.0.0.1:7788)
│   └── src/
│       ├── main.ts
│       ├── App.vue
│       ├── types/              # 统一 TypeScript 接口与 WS 协议类型
│       ├── api/                # REST API 封装（fetch）
│       ├── stores/             # Pinia 状态管理（projects, workspaces, sessions）
│       ├── components/         # UI 组件（Sidebar, TerminalPane, DiffViewer, HandoffModal）
│       └── layouts/            # 三栏 ADE 主布局
└── .gitignore
```

---

## 4. 核心领域模型（SQLite Schema）

核心层级关系：**Project（本地 Git 仓库）** `1 -> N` **Workspace（独立 Worktree 任务）** `1 -> N` **Session（运行在该目录的终端/Agent 进程）**。

### 4.1 `projects` 表
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | TEXT PK | UUID / 短随机 ID |
| `name` | TEXT NOT NULL | 项目显示名称（默认取目录名） |
| `repo_path` | TEXT NOT NULL UNIQUE | 本地 Git 仓库绝对路径 |
| `default_branch` | TEXT NOT NULL | 默认主分支名（如 `main` / `master`） |
| `created_at` | DATETIME NOT NULL | 创建时间 |

### 4.2 `workspaces` 表
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | TEXT PK | Workspace 唯一 ID |
| `project_id` | TEXT NOT NULL FK | 所属项目 ID（级联删除） |
| `name` | TEXT NOT NULL | 任务名称（如 `feat-auth`） |
| `branch` | TEXT NOT NULL | 对应的 Git 分支名（如 `loom/feat-auth`） |
| `worktree_path` | TEXT NOT NULL UNIQUE | Worktree 本地绝对路径（默认放在 `<repo>/.loom-worktrees/<name>`） |
| `goal` | TEXT NOT NULL DEFAULT '' | 该任务的目标描述（供 Handoff 交接使用） |
| `status` | TEXT NOT NULL | `active` / `merged` / `archived` |
| `created_at` | DATETIME NOT NULL | 创建时间 |

### 4.3 `sessions` 表
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | TEXT PK | 会话 ID |
| `workspace_id` | TEXT NOT NULL FK | 所属 Workspace ID |
| `title` | TEXT NOT NULL | 标签页标题（如 `Claude Code` / `Codex` / `Shell`） |
| `agent_preset` | TEXT NOT NULL | 预设标识（`shell` / `claude` / `codex` / `gemini` / `custom`） |
| `command` | TEXT NOT NULL | 实际启动命令 |
| `status` | TEXT NOT NULL | `running` / `exited` |
| `exit_code` | INTEGER | 进程退出码（运行中为 NULL） |
| `created_at` | DATETIME NOT NULL | 创建时间 |

---

## 5. API 与 WebSocket 通信协议

后端默认监听：`http://127.0.0.1:7788`（仅绑定回环地址，保证本地安全）。

### 5.1 统一 JSON 响应格式
```json
// 成功
{ "data": { ... } }

// 失败
{ "error": { "code": "INVALID_REPO", "message": "指定路径不是有效的 Git 仓库" } }
```

### 5.2 REST API 清单
* **系统**
  * `GET /api/health` — 健康检查（返回版本与系统信息）
  * `GET /api/presets` — 获取可用的 Agent 启动命令预设列表
* **项目管理**
  * `GET /api/projects` — 列出所有已导入项目
  * `POST /api/projects` — 导入本地 Git 仓库 `{ "repoPath": "D:/..." }`
  * `DELETE /api/projects/{id}` — 从 Loom 移除项目（不删除磁盘原仓库）
* **Workspace（Worktree）管理**
  * `GET /api/projects/{id}/workspaces` — 获取项目下所有 Worktree 任务
  * `POST /api/projects/{id}/workspaces` — 新建任务并自动创建 `git worktree` `{ "name": "...", "baseBranch": "main", "goal": "..." }`
  * `DELETE /api/workspaces/{id}` — 删除任务并安全清理对应的 `git worktree`
* **Git 审查与操作**
  * `GET /api/workspaces/{id}/changes` — 获取当前 Worktree 的变更文件列表（新增/修改/删除/未跟踪）
  * `GET /api/workspaces/{id}/diff?file=<path>` — 获取指定文件（或全量）的 Unified Diff
  * `POST /api/workspaces/{id}/commit` — 暂存并提交变更 `{ "message": "..." }`
  * `POST /api/workspaces/{id}/merge` — 将当前任务分支合并回主分支
* **终端 / Agent 会话管理**
  * `GET /api/workspaces/{id}/sessions` — 列出该 Workspace 下的会话
  * `POST /api/workspaces/{id}/sessions` — 在该 Worktree 目录中启动一个新的 PTY 会话 `{ "preset": "claude", "title": "...", "cols": 120, "rows": 30, "initialInput": "..." }`
  * `DELETE /api/sessions/{id}` — 终止并销毁会话
* **跨 AI 交接（Handoff）**
  * `POST /api/workspaces/{id}/handoff` — 生成当前 Worktree 的 Markdown 交接包 `{ "sessionId": "...", "notes": "..." }`

### 5.3 WebSocket 终端协议（`/ws/sessions/{id}`）
采用 JSON 文本帧封装控制消息与终端数据，避免前后端二进制解析歧义：
* **客户端 -> 服务端**：
  * 键盘输入：`{ "type": "input", "data": "ls -la\r" }`
  * 窗口缩放：`{ "type": "resize", "cols": 120, "rows": 36 }`
* **服务端 -> 客户端**：
  * 历史回放（连接建立时立即发送 RingBuffer 缓冲内容）：`{ "type": "replay", "data": "..." }`
  * 实时输出：`{ "type": "output", "data": "..." }`
  * 进程退出通知：`{ "type": "exit", "exitCode": 0 }`

---

## 6. UI 界面布局（三栏式 ADE）

```text
+--------------------+--------------------------------------+----------------------+
| 左侧：项目与任务    | 中间：多标签 PTY 终端区 (xterm.js)     | 右侧：变更与审查区     |
|                    |                                      |                      |
| [ + 导入项目 ]      | [Claude Code] [Codex] [Shell] [ + ]  | 变更文件 (3)         |
|                    | ------------------------------------ |  M internal/pty/...  |
| ▼ Loom             | $ claude                             |  A src/App.vue       |
|   ● feat-pty       | > 正在实现 RingBuffer...              |                      |
|   ○ feat-diff      |                                      | [ Diff 视图预览 ]     |
|   [ + 新建任务 ]    |                                      |                      |
|                    | ------------------------------------ | [ 一键 Handoff 交接 ] |
|                    | 状态: Running | 分支: loom/feat-pty   | [ Commit ] [ Merge ] |
+--------------------+--------------------------------------+----------------------+
```

---

## 7. 非目标（MVP 阶段刻意不做）
为避免范围蔓延（Scope Creep），以下功能在 MVP 阶段明确**不做**：
* ❌ 内置代码编辑器（Monaco）—— 修改细节直接点“在 VS Code 中打开”即可。
* ❌ 用户登录、多租户鉴权、云端同步 —— 纯本地开发工具，零配置开箱即用。
* ❌ 自己封装 LLM API 聊天框 —— 直接复用你本机已登录的 CLI Agent（Claude Code / Codex / Gemini CLI 等），避免重复造轮子。
