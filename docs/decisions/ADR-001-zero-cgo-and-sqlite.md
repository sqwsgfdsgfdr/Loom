# ADR-001：采用零 CGO 工具链与单写连接池 SQLite 持久化

* **状态**：已采纳（2026-12-21）
* **关联任务**：`T1.1`

## 背景

Loom 是一个本地优先（Local-First）的个人多 Agent 控制面，优先运行在 Windows (`windows/amd64`) 上，最终需打包为单个可执行文件分发。持久化层需要存储 `projects`、`workspaces`、`sessions` 三张核心关系表，且在 Phase 2 引入 PTY 后台进程后，会出现 HTTP 请求协程与后台 PTY 退出回调协程并发读写数据库的场景。

## 备选方案

1. **方案 A：`github.com/mattn/go-sqlite3`（CGO）+ 默认连接池**
   * 优点：原生 C 版 SQLite 性能最高。
   * 缺点：Windows 下强制依赖 MinGW/GCC 和 `CGO_ENABLED=1`，极大提高环境配置与交叉编译成本；默认多连接池在并发写入时易触发 `SQLITE_BUSY`。
2. **方案 B：引入 ORM（GORM / Ent）**
   * 优点：CRUD 样板少。
   * 缺点：对 3 张表而言过重，且容易掩盖 SQLite PRAGMA、外键级联与连接池等底层行为，不利于系统性学习 Go 数据库工程。
3. **方案 C（已选）：`modernc.org/sqlite`（纯 Go，零 CGO）+ 标准库 `database/sql` + `WAL` / `busy_timeout` / `MaxOpenConns(1)` + 内置事务版本迁移**
   * 优点：纯 `go build` 零外置编译器依赖；`MaxOpenConns(1)` 配合 `WAL` 与 `busy_timeout=5000` 在 Go 连接池层把并发写串行化，根治 `SQLITE_BUSY`；显式 `foreign_keys=ON` 保证 `ON DELETE CASCADE` 生效；约 40 行内置 `schema_migrations` 支持未来平滑演进。
   * 缺点：高并发多核只读吞吐低于多连接池；极小概率的 CGO 性能优势被放弃。

## 决策结果与演进空间

* 在 `backend/internal/db` 中固化方案 C，所有连接均通过 URI DSN 注入 `_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)` 并做显式探活确认。
* 若未来 Loom 从单机工具演进为多用户高并发服务端，可将连接池拆分为「多连接只读池 + 单连接写入池」，或保持 `internal/store` 接口不变而替换底层数据库为 PostgreSQL。
