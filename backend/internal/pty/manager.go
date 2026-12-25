package pty

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

var (
	ErrSessionNotFound = errors.New("pty session not found")
	ErrSessionExists   = errors.New("pty session already exists")
)

type processSpawner func(opts StartOptions) (ptyProcess, error)

// Manager 是全局 PTY 会话总管，使用读写锁保护活跃会话注册表，并在程序退出时统一清理子进程防孤儿残留
type Manager struct {
	mu       sync.RWMutex
	sessions map[string]*Session
	spawner  processSpawner
}

func NewManager() *Manager {
	return newManagerWithSpawner(spawnNativePTY)
}

func newManagerWithSpawner(spawner processSpawner) *Manager {
	return &Manager{
		sessions: make(map[string]*Session),
		spawner:  spawner,
	}
}

// Start 启动一个新的 PTY 会话并登记到总管中
func (m *Manager) Start(opts StartOptions) (*Session, error) {
	if strings.TrimSpace(opts.ID) == "" {
		return nil, fmt.Errorf("session ID must not be empty")
	}
	if strings.TrimSpace(opts.Command) == "" {
		return nil, fmt.Errorf("command must not be empty")
	}
	if opts.Cols <= 0 {
		opts.Cols = defaultCols
	}
	if opts.Rows <= 0 {
		opts.Rows = defaultRows
	}
	if opts.BufferSize <= 0 {
		opts.BufferSize = DefaultRingBufferSize
	}

	m.mu.RLock()
	_, exists := m.sessions[opts.ID]
	m.mu.RUnlock()
	if exists {
		return nil, fmt.Errorf("%w: %s", ErrSessionExists, opts.ID)
	}

	proc, err := m.spawner(opts)
	if err != nil {
		return nil, fmt.Errorf("spawn pty process: %w", err)
	}

	sess := newSession(opts.ID, proc, opts.BufferSize, opts.OnExit)

	m.mu.Lock()
	if _, dup := m.sessions[opts.ID]; dup {
		m.mu.Unlock()
		_ = sess.Kill()
		return nil, fmt.Errorf("%w: %s", ErrSessionExists, opts.ID)
	}
	m.sessions[opts.ID] = sess
	m.mu.Unlock()

	return sess, nil
}

// Get 按 ID 查找会话（采用读锁，支持多协程高并发查询）
func (m *Manager) Get(id string) (*Session, error) {
	m.mu.RLock()
	sess, ok := m.sessions[id]
	m.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrSessionNotFound, id)
	}
	return sess, nil
}

// Kill 终止指定会话并从活跃注册表中移除
func (m *Manager) Kill(id string) error {
	m.mu.Lock()
	sess, ok := m.sessions[id]
	if ok {
		delete(m.sessions, id)
	}
	m.mu.Unlock()

	if !ok {
		return fmt.Errorf("%w: %s", ErrSessionNotFound, id)
	}
	return sess.Kill()
}

// Count 返回当前登记在总管中的会话数量
func (m *Manager) Count() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.sessions)
}

// CloseAll 终止并等待所有活跃 PTY 子进程退出（用于 Loom 优雅关机，防止残留孤儿进程）
func (m *Manager) CloseAll(timeout time.Duration) {
	m.mu.Lock()
	all := make([]*Session, 0, len(m.sessions))
	for id, sess := range m.sessions {
		all = append(all, sess)
		delete(m.sessions, id)
	}
	m.mu.Unlock()

	for _, sess := range all {
		_ = sess.Kill()
	}

	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	deadline := time.NewTimer(timeout)
	defer deadline.Stop()

	for _, sess := range all {
		select {
		case <-sess.Done():
		case <-deadline.C:
			return
		}
	}
}
