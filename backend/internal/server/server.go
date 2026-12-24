package server

import (
	"log"
	"net/http"
	"runtime"
	"time"

	"loom/internal/service"
)

const Version = "0.1.0-dev"

type Server struct {
	mux *http.ServeMux
	svc *service.Manager
}

type healthResponse struct {
	Status    string `json:"status"`
	Version   string `json:"version"`
	OS        string `json:"os"`
	Arch      string `json:"arch"`
	GoVersion string `json:"goVersion"`
}

func New(svc *service.Manager) *Server {
	s := &Server{
		mux: http.NewServeMux(),
		svc: svc,
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)

	// 项目管理
	s.mux.HandleFunc("GET /api/projects", s.handleListProjects)
	s.mux.HandleFunc("POST /api/projects", s.handleImportProject)
	s.mux.HandleFunc("DELETE /api/projects/{id}", s.handleDeleteProject)

	// Workspace (Worktree) 管理
	s.mux.HandleFunc("GET /api/projects/{id}/workspaces", s.handleListWorkspaces)
	s.mux.HandleFunc("POST /api/projects/{id}/workspaces", s.handleCreateWorkspace)
	s.mux.HandleFunc("DELETE /api/workspaces/{id}", s.handleDeleteWorkspace)
}

// Handler 返回挂载了通用中间件的根路由处理器
func (s *Server) Handler() http.Handler {
	return loggingMiddleware(s.mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeData(w, http.StatusOK, healthResponse{
		Status:    "ok",
		Version:   Version,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		GoVersion: runtime.Version(),
	})
}

// loggingMiddleware 记录每个请求的方法、路径和耗时
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s (%s)", r.Method, r.URL.Path, time.Since(start).Round(time.Microsecond))
	})
}
