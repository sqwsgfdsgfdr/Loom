package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"loom/internal/db"
	"loom/internal/model"
	"loom/internal/service"
	"loom/internal/store"
)

func setupTestServer(t *testing.T) *Server {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	database, err := db.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("db.Open() failed: %v", err)
	}
	t.Cleanup(func() {
		_ = database.Close()
	})

	st := store.New(database)
	svc := service.New(st)
	return New(svc)
}

func makeTreeWritable(dir string) {
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		_ = os.Chmod(path, 0o700)
		return nil
	})
}

func initTestGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// Windows 下 Git 对象文件带只读属性，测试结束前先解锁以保证 TempDir 正常清理
	t.Cleanup(func() {
		makeTreeWritable(dir)
	})

	run := func(args ...string) {
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}

	run("init", "-b", "main")
	run("config", "user.name", "Loom Test")
	run("config", "user.email", "loom@example.com")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Demo\n"), 0o644); err != nil {
		t.Fatalf("write README: %v", err)
	}
	run("add", "README.md")
	run("commit", "-m", "initial commit")
	return dir
}

func doJSONRequest(t *testing.T, handler http.Handler, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}
	req := httptest.NewRequest(method, target, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func decodeData[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var env struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal response data failed: %v\nbody=%s", err, rec.Body.String())
	}
	return env.Data
}

func decodeError(t *testing.T, rec *httptest.ResponseRecorder) APIError {
	t.Helper()
	var env struct {
		Error APIError `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal error response failed: %v\nbody=%s", err, rec.Body.String())
	}
	return env.Error
}

func TestProjectAndWorkspaceAPILifecycle(t *testing.T) {
	srv := setupTestServer(t)
	handler := srv.Handler()
	repoDir := initTestGitRepo(t)

	// 1. 初始列表必须返回 [] 而不是 null
	rec := doJSONRequest(t, handler, http.MethodGet, "/api/projects", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /api/projects status=%d, body=%s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Fatalf("expected empty JSON array [], got %s", rec.Body.String())
	}

	// 2. 导入非 Git 目录应返回 400 INVALID_REPO
	nonGitDir := t.TempDir()
	rec = doJSONRequest(t, handler, http.MethodPost, "/api/projects", map[string]string{"repoPath": nonGitDir})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for non-git dir, got %d: %s", rec.Code, rec.Body.String())
	}
	if apiErr := decodeError(t, rec); apiErr.Code != "INVALID_REPO" {
		t.Fatalf("expected INVALID_REPO, got %+v", apiErr)
	}

	// 3. 正常导入真实 Git 仓库 -> 201 Created
	rec = doJSONRequest(t, handler, http.MethodPost, "/api/projects", map[string]string{"repoPath": repoDir})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on import, got %d: %s", rec.Code, rec.Body.String())
	}
	project := decodeData[model.Project](t, rec)
	if project.ID == "" || project.DefaultBranch != "main" {
		t.Fatalf("unexpected imported project: %+v", project)
	}

	// 4. 重复导入同一仓库 -> 409 ALREADY_EXISTS
	rec = doJSONRequest(t, handler, http.MethodPost, "/api/projects", map[string]string{"repoPath": repoDir})
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 on duplicate project, got %d: %s", rec.Code, rec.Body.String())
	}
	if apiErr := decodeError(t, rec); apiErr.Code != "ALREADY_EXISTS" {
		t.Fatalf("expected ALREADY_EXISTS, got %+v", apiErr)
	}

	// 5. 非法任务名（尝试参数注入）-> 400 INVALID_INPUT
	rec = doJSONRequest(t, handler, http.MethodPost, "/api/projects/"+project.ID+"/workspaces", map[string]string{
		"name": "--force",
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid workspace name, got %d: %s", rec.Code, rec.Body.String())
	}

	// 6. 新建 Workspace -> 201 Created，并验证磁盘上真实创建了 worktree 目录
	rec = doJSONRequest(t, handler, http.MethodPost, "/api/projects/"+project.ID+"/workspaces", map[string]string{
		"name": "feat-auth",
		"goal": "实现登录模块",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create workspace, got %d: %s", rec.Code, rec.Body.String())
	}
	ws := decodeData[model.Workspace](t, rec)
	if ws.Branch != "loom/feat-auth" || ws.Status != model.WorkspaceStatusActive {
		t.Fatalf("unexpected workspace: %+v", ws)
	}
	if _, err := os.Stat(ws.WorktreePath); err != nil {
		t.Fatalf("expected worktree dir %s to exist on disk: %v", ws.WorktreePath, err)
	}

	// 7. 列出项目下 Workspace
	rec = doJSONRequest(t, handler, http.MethodGet, "/api/projects/"+project.ID+"/workspaces", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET workspaces failed: %d %s", rec.Code, rec.Body.String())
	}
	workspaces := decodeData[[]model.Workspace](t, rec)
	if len(workspaces) != 1 || workspaces[0].ID != ws.ID {
		t.Fatalf("unexpected workspaces list: %+v", workspaces)
	}

	// 8. 往工作区写入未提交脏文件 -> 默认非强制删除必须返回 409 WORKTREE_DIRTY，且账本记录保留
	if err := os.WriteFile(filepath.Join(ws.WorktreePath, "wip.txt"), []byte("draft"), 0o644); err != nil {
		t.Fatalf("write dirty file: %v", err)
	}
	rec = doJSONRequest(t, handler, http.MethodDelete, "/api/workspaces/"+ws.ID, nil)
	if rec.Code != http.StatusConflict {
		t.Fatalf("expected 409 WORKTREE_DIRTY, got %d: %s", rec.Code, rec.Body.String())
	}
	if apiErr := decodeError(t, rec); apiErr.Code != "WORKTREE_DIRTY" {
		t.Fatalf("expected WORKTREE_DIRTY, got %+v", apiErr)
	}

	// 9. 使用 force=true 强制删除 -> 200 OK，磁盘目录与数据库记录一并消失
	rec = doJSONRequest(t, handler, http.MethodDelete, "/api/workspaces/"+ws.ID+"?force=true", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on force delete workspace, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(ws.WorktreePath); !os.IsNotExist(err) {
		t.Fatalf("expected worktree dir to be removed, err=%v", err)
	}

	// 10. 移除项目 -> 200 OK，但用户原始仓库目录必须完好无损
	rec = doJSONRequest(t, handler, http.MethodDelete, "/api/projects/"+project.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete project, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(repoDir, "README.md")); err != nil {
		t.Fatalf("original repo must NEVER be deleted: %v", err)
	}

	// 11. 查询已删除项目的 Workspace -> 404 NOT_FOUND
	rec = doJSONRequest(t, handler, http.MethodGet, "/api/projects/"+project.ID+"/workspaces", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for deleted project, got %d: %s", rec.Code, rec.Body.String())
	}
}

func TestDeleteWorkspaceRecoversWhenDirManuallyRemoved(t *testing.T) {
	srv := setupTestServer(t)
	handler := srv.Handler()
	repoDir := initTestGitRepo(t)

	rec := doJSONRequest(t, handler, http.MethodPost, "/api/projects", map[string]string{"repoPath": repoDir})
	if rec.Code != http.StatusCreated {
		t.Fatalf("import project failed: %d %s", rec.Code, rec.Body.String())
	}
	project := decodeData[model.Project](t, rec)

	rec = doJSONRequest(t, handler, http.MethodPost, "/api/projects/"+project.ID+"/workspaces", map[string]string{
		"name": "zombie-task",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create workspace failed: %d %s", rec.Code, rec.Body.String())
	}
	ws := decodeData[model.Workspace](t, rec)

	// 模拟用户自己在资源管理器手动删掉了 worktree 目录
	makeTreeWritable(ws.WorktreePath)
	if err := os.RemoveAll(ws.WorktreePath); err != nil {
		t.Fatalf("manually remove worktree dir: %v", err)
	}

	// 此时在 Loom 里点删除仍应成功（自动 prune 并清掉账本记录，不卡成僵尸任务）
	rec = doJSONRequest(t, handler, http.MethodDelete, "/api/workspaces/"+ws.ID, nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 recovering zombie workspace, got %d: %s", rec.Code, rec.Body.String())
	}
}
