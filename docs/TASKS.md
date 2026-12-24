# Loom 开发任务清单（TASKS）

> 开发原则：**小步快跑、每步可运行、每步可验收**。每个任务尽量控制在 2~5 个文件的改动范围内，完成后更新勾选状态与 `HANDOFF.md`。

---

## Phase 0：项目脚手架与开发环境打通

- [x] **T0.1 初始化仓库与双端工程骨架**
  - **目标**：初始化 Git 仓库、创建 `.gitignore`、`backend/`（`go mod init loom`）和 `frontend/`（Vite + Vue 3 + TypeScript + Tailwind CSS + Pinia）。
  - **学习重点**：Go Module 规范、标准项目布局（`cmd/` 与 `internal/`）。
  - **验收标准**：`git status` 干净；`backend/` 可执行 `go build ./...`；`frontend/` 可执行 `pnpm.cmd run dev`。

- [x] **T0.2 前后端联调打通（Health Check + Vite Proxy）**
  - **目标**：Go 实现 `GET /api/health` 并监听 `127.0.0.1:7788`（带优雅关闭 `signal.NotifyContext` 与统一 JSON 响应工具）；Vue 配置 Vite 代理并在页面展示后端连接状态与版本号。
  - **学习重点**：Go `net/http` 路由、Graceful Shutdown、JSON 序列化、结构体标签。
  - **验收标准**：启动前后端后，打开前端页面能看到绿色“已连接后端”状态及 Go 返回的 JSON 数据。

---

## Phase 1：项目管理与 Git Worktree 隔离引擎

- [x] **T1.1 SQLite 数据库层与自动建表迁移**
  - **目标**：引入 `modernc.org/sqlite`，实现 `internal/db` 初始化逻辑（开启 `WAL` 模式与外键约束），自动创建 `projects`、`workspaces`、`sessions` 三张表。
  - **学习重点**：`database/sql` 连接池管理、无 CGO 的 Go SQLite 实践。
  - **验收标准**：启动后端后自动生成 `~/.loom/loom.db`（或指定路径），编写单元测试验证建表成功且可重复启动不报错。

- [x] **T1.2 Git 基础命令封装（`internal/git`）**
  - **目标**：封装 `ValidateRepo`（校验目录是否为 Git 仓库）、`DefaultBranch`（识别 main/master）、`AddWorktree`、`RemoveWorktree`、`ListWorktrees`。
  - **学习重点**：`os/exec.CommandContext`、超时控制、Windows 路径规范化（`filepath.Clean`）、错误输出捕获。
  - **验收标准**：通过 `go test ./internal/git/...` 在临时目录自动创建测试 Git 仓库，完成 Worktree 创建、列出与删除全流程测试。

- [x] **T1.3 Project 与 Workspace 编排及后端 REST API**
  - **目标**：实现 `internal/store`、跨资源编排层与 `internal/server` 对应接口：项目的增删查、Workspace 的增删查（新建 Workspace 时先创建磁盘 `git worktree` 再写库，写库失败时补偿清理目录；删除时安全清理 worktree 与记录）。
  - **学习重点**：分层架构（Handler -> Service/编排 -> Store & Git）、跨系统一致性与失败补偿回滚、错误码统一处理。
  - **验收标准**：通过 `curl` 或测试脚本能成功导入一个真实本地 Git 仓库，创建/删除 Worktree，且磁盘上实际出现和消失对应的 worktree 目录与分支。

- [x] **T1.4 Vue 左侧边栏：项目与 Worktree 任务管理 UI**
  - **目标**：搭好三栏主布局骨架；在左侧边栏实现导入本地仓库弹窗、项目列表折叠展开、新建任务（输入任务名与目标）和删除任务功能。
  - **学习重点**：Pinia Store 组织、强类型 TypeScript API 封装、Tailwind 深色三栏布局。
  - **验收标准**：在网页中完整操作“导入仓库 -> 新建任务 -> 切换选中任务 -> 删除任务”，刷新页面状态不丢失。

---

## Phase 2：PTY 伪终端引擎与 WebSocket 实时流（核心里程碑）

- [ ] **T2.1 环形输出缓冲区（RingBuffer）与 PTY 会话管理器**
  - **目标**：实现 `internal/pty`：
    1. 并发安全的 `RingBuffer`（默认缓存最近 256KB 终端输出，用于前端刷新/重连回放）；
    2. 基于 `github.com/aymanbagabas/go-pty` 封装 `Session`（在指定 Worktree 目录启动子进程、支持 `Write` / `Resize` / `Kill` / 广播输出给多个订阅者）；
    3. `Manager` 统一管理所有活跃会话（`sync.RWMutex` + Map）并在程序退出时清理全部子进程。
  - **学习重点**：Go 并发精华（Goroutine、Channel、Mutex、广播模式、优雅防泄露）。
  - **验收标准**：编写单元测试启动 `cmd.exe` 或 `powershell.exe`，写入命令并验证能从订阅 Channel 与 RingBuffer 读到输出，关闭后进程干净退出无残留。

- [ ] **T2.2 Agent 预设配置、启动对账与 Session REST + WebSocket 接口**
  - **目标**：实现 `GET /api/presets`（内置 PowerShell/Shell、Claude Code、Codex、Gemini CLI、自定义命令）、后端启动时的孤儿会话对账（将崩溃残留的 `running` 状态修正为 `exited`）、`POST/GET/DELETE` Session 接口，以及带严格 `CheckOrigin` 安全校验的 `GET /ws/sessions/{id}` WebSocket 处理器（支持回放、实时输入输出、Resize 与退出通知）。
  - **学习重点**：`gorilla/websocket` 读写分离协程、Ping/Pong 心跳、CSWSH 跨站劫持防护（`CheckOrigin`）、重启状态对账。
  - **验收标准**：后端能通过接口启动终端会话，WebSocket 客户端连接后可交互执行命令。

- [ ] **T2.3 Vue 终端组件（`xterm.js`）与多标签页并行交互**
  - **目标**：封装 `TerminalPane.vue`，集成 `@xterm/xterm` + `@xterm/addon-fit` + `ResizeObserver` 自适应宽高；支持在同一 Workspace 下开启多个 Agent 标签页自由切换，刷新网页自动重连并回放历史输出。
  - **学习重点**：Vue 组件生命周期清理（销毁 WS 与 xterm 实例防内存泄漏）、响应式终端尺寸同步。
  - **验收标准**：在浏览器里同时开 2 个终端标签页（例如一个跑 Shell、一个跑真实 CLI Agent），输入流畅、颜色高亮正常、缩放浏览器窗口自动换行适配、刷新页面历史内容不丢。

---

## Phase 3：代码变更审查（Diff Viewer）与快捷 Git 操作

- [ ] **T3.1 后端变更列表、Diff 解析与 Commit / Merge 接口**
  - **目标**：在 `internal/git` 中补充 `Status`（解析 `git status --porcelain=v1`）、`Diff`（支持已修改与未跟踪新文件）、`CommitAll` 和 `MergeToDefault`；暴露对应 REST 接口。
  - **学习重点**：文本协议解析、Git 未跟踪文件的 Diff 处理、冲突检测与友好错误提示。
  - **验收标准**：在某个 Worktree 终端里修改或新建文件后，调用接口能准确返回变更文件列表和标准 Unified Diff。

- [ ] **T3.2 Vue 右侧审查面板（文件树 + Diff 高亮 + 提交/合并）**
  - **目标**：实现右侧变更文件列表（支持手动刷新 + 定时/切回自动刷新）、干净的 Unified Diff 高亮展示组件（红删绿增带行号）、以及 Commit（填写提交信息）和 Merge 按钮。
  - **学习重点**：Diff 文本前端结构化渲染、异步操作 Loading 与错误反馈体验。
  - **验收标准**：在中间终端让 AI（或自己）改几行代码，右侧立即看到变更文件与红绿 Diff，点击 Commit 可直接提交到当前 Worktree 分支。

---

## Phase 4：跨 AI 无缝交接（Handoff）与单文件分发

- [ ] **T4.1 后端 Handoff 上下文打包引擎**
  - **目标**：实现 `internal/handoff`，自动收集当前 Workspace 的 `goal`、分支名、`git status`、`git diff --stat`、截断保护后的关键 Diff、以及关联 Session 的最近终端输出（去除 ANSI 控制转义符），拼装成结构清晰的 Markdown 交接 Prompt。
  - **学习重点**：ANSI 转义字符正则清洗、Token 长度预算截断策略。
  - **验收标准**：调用 `POST /api/workspaces/{id}/handoff` 能生成可读性强、信息密度高、不超长的 Markdown 交接文档。

- [ ] **T4.2 Vue “一键交接（Handoff）”弹窗与接力启动**
  - **目标**：在 UI 中新增“一键 Handoff”按钮，弹出预览与编辑框（可补充自己的备注），支持：
    1. 一键复制交接内容（直接粘贴给网页版 GPT / Gemini）；
    2. 选择另一个 Agent 预设，直接在当前 Worktree 新开一个 Session 并将交接内容作为初始上下文投递过去。
  - **验收标准**：实际演练“在 Session A 改了一半代码 -> 点 Handoff -> 启动 Session B 接手”，流程丝滑可用。

- [ ] **T4.3 单二进制打包与文档完善**
  - **目标**：利用 Go `embed.FS` 打包前端 `dist/` 产物，增加启动参数（`--port`、`--open` 自动打开浏览器），编写项目根目录 `README.md` 与架构图。
  - **学习重点**：`//go:embed` 条件编译（dev 模式与 prod 模式分离）、Go 单文件跨平台发布。
  - **验收标准**：执行构建脚本产出单个 `loom.exe`，复制到任意位置双击即可直接运行完整版 Loom。
