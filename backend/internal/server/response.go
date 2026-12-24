package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"

	"loom/internal/git"
	"loom/internal/service"
	"loom/internal/store"
)

// APIError 表示统一错误响应体中的错误详情
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type dataEnvelope struct {
	Data any `json:"data"`
}

type errorEnvelope struct {
	Error APIError `json:"error"`
}

// writeJSON 统一写出 JSON 响应
// 注意：必须先设置 Header，再调用 WriteHeader，顺序反了 Content-Type 会失效
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeData(w http.ResponseWriter, status int, data any) {
	writeJSON(w, status, dataEnvelope{Data: data})
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorEnvelope{
		Error: APIError{
			Code:    code,
			Message: message,
		},
	})
}

// decodeJSON 统一解析客户端 JSON 请求体，限制最大 1MB 防止恶意大包
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	limited := http.MaxBytesReader(w, r.Body, 1<<20)
	defer limited.Close()

	dec := json.NewDecoder(limited)
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return fmt.Errorf("%w: 请求体不能为空", service.ErrInvalidInput)
		}
		return fmt.Errorf("%w: 请求体 JSON 格式错误", service.ErrInvalidInput)
	}
	return nil
}

// writeServiceError 将底层领域/哨兵错误集中映射为规范的 HTTP 状态码与业务错误码
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "INVALID_INPUT", err.Error())
	case errors.Is(err, git.ErrNotGitRepo):
		writeError(w, http.StatusBadRequest, "INVALID_REPO", "指定路径不是有效的 Git 仓库")
	case errors.Is(err, git.ErrInvalidBranchName):
		writeError(w, http.StatusBadRequest, "INVALID_BRANCH", "分支名称不合法")
	case errors.Is(err, git.ErrInvalidBaseBranch):
		writeError(w, http.StatusBadRequest, "INVALID_BASE_BRANCH", "基础分支不存在或仓库尚无提交记录")
	case errors.Is(err, store.ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "目标资源不存在")
	case errors.Is(err, store.ErrAlreadyExists):
		writeError(w, http.StatusConflict, "ALREADY_EXISTS", "该项目或工作区已存在")
	case errors.Is(err, git.ErrBranchExists):
		writeError(w, http.StatusConflict, "BRANCH_EXISTS", "同名 Git 分支已存在")
	case errors.Is(err, git.ErrWorktreeExists):
		writeError(w, http.StatusConflict, "WORKTREE_EXISTS", "目标 Worktree 目录已存在")
	case errors.Is(err, git.ErrWorktreeDirty):
		writeError(w, http.StatusConflict, "WORKTREE_DIRTY", "工作区存在未提交改动，如需删除请启用强制删除")
	default:
		log.Printf("unhandled internal error: %v", err)
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "服务器内部错误")
	}
}
