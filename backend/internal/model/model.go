package model

import "time"

// Project 表示被 Loom 纳管的本地 Git 仓库
type Project struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	RepoPath      string    `json:"repoPath"`
	DefaultBranch string    `json:"defaultBranch"`
	CreatedAt     time.Time `json:"createdAt"`
}

// WorkspaceStatus 表示任务工作区的生命周期状态
type WorkspaceStatus string

const (
	WorkspaceStatusActive   WorkspaceStatus = "active"
	WorkspaceStatusMerged   WorkspaceStatus = "merged"
	WorkspaceStatusArchived WorkspaceStatus = "archived"
)

// Workspace 表示绑定到独立 git worktree 的并行开发任务
type Workspace struct {
	ID           string          `json:"id"`
	ProjectID    string          `json:"projectId"`
	Name         string          `json:"name"`
	Branch       string          `json:"branch"`
	WorktreePath string          `json:"worktreePath"`
	Goal         string          `json:"goal"`
	Status       WorkspaceStatus `json:"status"`
	CreatedAt    time.Time       `json:"createdAt"`
}

// SessionStatus 表示终端/Agent 进程会话的运行状态
type SessionStatus string

const (
	SessionStatusRunning SessionStatus = "running"
	SessionStatusExited  SessionStatus = "exited"
)

// Session 表示运行在某个 Workspace 目录下的 PTY 终端或 CLI Agent 会话
type Session struct {
	ID          string        `json:"id"`
	WorkspaceID string        `json:"workspaceId"`
	Title       string        `json:"title"`
	AgentPreset string        `json:"agentPreset"`
	Command     string        `json:"command"`
	Status      SessionStatus `json:"status"`
	ExitCode    *int          `json:"exitCode"`
	CreatedAt   time.Time     `json:"createdAt"`
}
