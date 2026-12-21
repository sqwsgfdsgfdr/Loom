package db

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

// DefaultPath 返回 Loom 默认的 SQLite 数据库文件路径（~/.loom/loom.db）
func DefaultPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home dir: %w", err)
	}
	return filepath.Join(homeDir, ".loom", "loom.db"), nil
}

// Open 打开并初始化 SQLite 数据库：确保目录存在、配置连接池与 PRAGMA、执行幂等迁移
func Open(ctx context.Context, dbPath string) (*sql.DB, error) {
	if strings.TrimSpace(dbPath) == "" {
		return nil, fmt.Errorf("db path must not be empty")
	}

	absPath, err := filepath.Abs(dbPath)
	if err != nil {
		return nil, fmt.Errorf("resolve absolute db path: %w", err)
	}

	if err := os.MkdirAll(filepath.Dir(absPath), 0o755); err != nil {
		return nil, fmt.Errorf("create db directory: %w", err)
	}

	dsn := buildDSN(absPath)
	database, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite driver: %w", err)
	}

	// 单写连接池策略：将多协程写入串行化在 Go 连接池内，根治 SQLITE_BUSY 锁冲突
	database.SetMaxOpenConns(1)
	database.SetMaxIdleConns(1)
	database.SetConnMaxLifetime(0)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := database.PingContext(pingCtx); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	// 再次显式确认关键 PRAGMA 已生效，避免不同平台路径解析差异带来静默失效
	if err := applyPragmas(pingCtx, database); err != nil {
		_ = database.Close()
		return nil, err
	}

	if err := migrate(ctx, database); err != nil {
		_ = database.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return database, nil
}

// buildDSN 构造跨平台安全的 SQLite URI DSN，确保每次新建连接都自动携带关键 PRAGMA
func buildDSN(absPath string) string {
	slashPath := filepath.ToSlash(absPath)
	if !strings.HasPrefix(slashPath, "/") {
		// Windows 盘符路径（如 D:/...）在 file:// URI 中需要前导斜杠
		slashPath = "/" + slashPath
	}

	query := url.Values{}
	query.Add("_pragma", "foreign_keys(1)")
	query.Add("_pragma", "busy_timeout(5000)")
	query.Add("_pragma", "journal_mode(WAL)")

	u := url.URL{
		Scheme:   "file",
		Path:     slashPath,
		RawQuery: query.Encode(),
	}
	return u.String()
}

func applyPragmas(ctx context.Context, database *sql.DB) error {
	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA busy_timeout = 5000;",
		"PRAGMA journal_mode = WAL;",
	}
	for _, stmt := range pragmas {
		if _, err := database.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("exec %q: %w", stmt, err)
		}
	}
	return nil
}
