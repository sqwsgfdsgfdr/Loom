package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"loom/internal/db"
	"loom/internal/server"
	"loom/internal/service"
	"loom/internal/store"
)

func main() {
	// 监听 Ctrl+C (SIGINT) 和终止信号 (SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatalf("loom exited with error: %v", err)
	}
}

func run(ctx context.Context) error {
	dbPath := os.Getenv("LOOM_DB_PATH")
	if dbPath == "" {
		var err error
		dbPath, err = db.DefaultPath()
		if err != nil {
			return fmt.Errorf("resolve default db path: %w", err)
		}
	}

	database, err := db.Open(ctx, dbPath)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	// 函数退出时（且必定在 httpServer.Shutdown 完成后）再关闭数据库连接
	defer func() {
		if closeErr := database.Close(); closeErr != nil {
			log.Printf("close database failed: %v", closeErr)
		} else {
			log.Println("database closed cleanly.")
		}
	}()
	log.Printf("SQLite database ready at %s", dbPath)

	st := store.New(database)
	svc := service.New(st)
	srv := server.New(svc)
	httpServer := &http.Server{
		Addr:              "127.0.0.1:7788",
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	// 在独立协程中启动服务，主协程专心等待退出信号或启动错误
	errCh := make(chan error, 1)
	go func() {
		log.Printf("Loom backend listening on http://%s", httpServer.Addr)
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("server error: %w", err)
		}
		return nil
	case <-ctx.Done():
		log.Println("shutting down Loom backend...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
		log.Println("Loom backend stopped cleanly.")
		return nil
	}
}