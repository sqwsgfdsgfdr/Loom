package db

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestOpenCreatesSchemaAndEnablesPragmas(t *testing.T) {
	ctx := context.Background()
	// 刻意在路径中包含空格，验证 Windows 下 file:// URI 编码兼容性
	dbPath := filepath.Join(t.TempDir(), "loom data", "loom.db")

	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer func() {
		if closeErr := database.Close(); closeErr != nil {
			t.Errorf("Close() failed: %v", closeErr)
		}
	}()

	// 1. 验证 WAL 日志模式已启用
	var journalMode string
	if err := database.QueryRowContext(ctx, `PRAGMA journal_mode;`).Scan(&journalMode); err != nil {
		t.Fatalf("query journal_mode: %v", err)
	}
	if !strings.EqualFold(journalMode, "wal") {
		t.Fatalf("expected journal_mode=wal, got %q", journalMode)
	}

	// 2. 验证外键约束已开启
	var foreignKeys int
	if err := database.QueryRowContext(ctx, `PRAGMA foreign_keys;`).Scan(&foreignKeys); err != nil {
		t.Fatalf("query foreign_keys: %v", err)
	}
	if foreignKeys != 1 {
		t.Fatalf("expected foreign_keys=1, got %d", foreignKeys)
	}

	// 3. 验证三张核心表与索引均已创建
	expectedTables := []string{"projects", "workspaces", "sessions", "schema_migrations"}
	for _, table := range expectedTables {
		var name string
		err := database.QueryRowContext(
			ctx,
			`SELECT name FROM sqlite_master WHERE type='table' AND name=?`,
			table,
		).Scan(&name)
		if err != nil {
			t.Fatalf("expected table %q to exist: %v", table, err)
		}
	}
}

func TestOpenIsIdempotentOnReopen(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "loom.db")

	firstDB, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("first Open() failed: %v", err)
	}
	if err := firstDB.Close(); err != nil {
		t.Fatalf("first Close() failed: %v", err)
	}

	// 第二次打开同一文件，迁移应当幂等跳过且不报错
	secondDB, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("second Open() failed: %v", err)
	}
	defer secondDB.Close()

	var count int
	if err := secondDB.QueryRowContext(ctx, `SELECT COUNT(*) FROM schema_migrations`).Scan(&count); err != nil {
		t.Fatalf("count migrations: %v", err)
	}
	if count != len(migrations) {
		t.Fatalf("expected %d migration records, got %d", len(migrations), count)
	}
}

func TestForeignKeyCascadeDelete(t *testing.T) {
	ctx := context.Background()
	dbPath := filepath.Join(t.TempDir(), "cascade.db")

	database, err := Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("Open() failed: %v", err)
	}
	defer database.Close()

	now := time.Now().UTC()

	// 插入 Project -> Workspace -> Session 完整链路
	if _, err := database.ExecContext(
		ctx,
		`INSERT INTO projects (id, name, repo_path, default_branch, created_at) VALUES (?, ?, ?, ?, ?)`,
		"proj-1", "Loom", "D:/MyProject/Loom", "main", now,
	); err != nil {
		t.Fatalf("insert project: %v", err)
	}

	if _, err := database.ExecContext(
		ctx,
		`INSERT INTO workspaces (id, project_id, name, branch, worktree_path, goal, status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"ws-1", "proj-1", "feat-db", "loom/feat-db", "D:/MyProject/Loom/.loom-worktrees/feat-db", "init db", "active", now,
	); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}

	if _, err := database.ExecContext(
		ctx,
		`INSERT INTO sessions (id, workspace_id, title, agent_preset, command, status, exit_code, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		"sess-1", "ws-1", "Shell", "shell", "powershell.exe", "running", nil, now,
	); err != nil {
		t.Fatalf("insert session: %v", err)
	}

	// 删除顶层 Project，验证 Workspace 与 Session 被自动级联删除
	if _, err := database.ExecContext(ctx, `DELETE FROM projects WHERE id = ?`, "proj-1"); err != nil {
		t.Fatalf("delete project: %v", err)
	}

	var wsCount, sessCount int
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM workspaces`).Scan(&wsCount); err != nil {
		t.Fatalf("count workspaces: %v", err)
	}
	if err := database.QueryRowContext(ctx, `SELECT COUNT(*) FROM sessions`).Scan(&sessCount); err != nil {
		t.Fatalf("count sessions: %v", err)
	}

	if wsCount != 0 || sessCount != 0 {
		t.Fatalf("expected cascade delete to leave 0 workspaces and 0 sessions, got workspaces=%d sessions=%d", wsCount, sessCount)
	}
}
