package pty

import (
	"errors"
	"fmt"
	"sync"
	"time"
)

const (
	defaultCols       = 120
	defaultRows       = 30
	subscriberBufSize = 64
	drainGracePeriod  = 150 * time.Millisecond
)

var (
	ErrSessionClosed = errors.New("pty session already closed")
	ErrInvalidSize   = errors.New("terminal cols and rows must be positive")
)

// ptyProcess 抽象底层操作系统伪终端（Windows ConPTY / Unix PTY），便于单元测试注入模拟流
type ptyProcess interface {
	Read(p []byte) (int, error)
	Write(p []byte) (int, error)
	Resize(cols, rows int) error
	Wait() (int, error)
	Kill() error
	Close() error
}

// StartOptions 描述启动一个 PTY 会话所需的参数
type StartOptions struct {
	ID         string
	Command    string
	Args       []string
	Dir        string
	Env        []string
	Cols       int
	Rows       int
	BufferSize int
	OnExit     func(sessionID string, exitCode int)
}

// Session 管理单个运行中的伪终端进程、行车记录仪缓冲与多观众实时扇出广播
type Session struct {
	id     string
	proc   ptyProcess
	onExit func(sessionID string, exitCode int)

	mu          sync.Mutex
	ring        *RingBuffer
	subscribers map[uint64]chan []byte
	nextSubID   uint64
	closed      bool
	exitCode    int

	readDone  chan struct{}
	done      chan struct{}
	closeOnce sync.Once
}

func newSession(id string, proc ptyProcess, bufSize int, onExit func(string, int)) *Session {
	s := &Session{
		id:          id,
		proc:        proc,
		onExit:      onExit,
		ring:        NewRingBuffer(bufSize),
		subscribers: make(map[uint64]chan []byte),
		readDone:    make(chan struct{}),
		done:        make(chan struct{}),
	}

	go s.readLoop()
	go s.waitLoop()
	return s
}

func (s *Session) ID() string {
	return s.id
}

// readLoop 是唯一的 PTY 输出读者：不断读字节 -> 拷贝防覆盖 -> 写入行车记录仪 -> 非阻塞广播给全部观众
func (s *Session) readLoop() {
	defer close(s.readDone)

	buf := make([]byte, 4096)
	for {
		n, err := s.proc.Read(buf)
		if n > 0 {
			// 必须拷贝一份独立切片！否则下一轮 Read 会覆写 buf，导致已经发进观众 Channel 的内容串台乱码
			chunk := make([]byte, n)
			copy(chunk, buf[:n])

			s.mu.Lock()
			s.ring.Write(chunk)
			for _, ch := range s.subscribers {
				// 慢消费者保护：如果某个前端标签页卡死导致快递箱(64)满了，直接跳过防拖死后台 AI 进程
				select {
				case ch <- chunk:
				default:
				}
			}
			s.mu.Unlock()
		}
		if err != nil {
			return
		}
	}
}

// waitLoop 等待子进程结束，给输出管道留出极短的冲刷窗口，再关闭全部观众 Channel 并触发退出回调
func (s *Session) waitLoop() {
	exitCode, _ := s.proc.Wait()

	// 给 Windows ConPTY 留一小段冲刷尾部输出的窗口，随后强制关闭句柄确保 readLoop 绝不僵死
	select {
	case <-s.readDone:
	case <-time.After(drainGracePeriod):
		_ = s.proc.Close()
		<-s.readDone
	}
	_ = s.proc.Close()

	s.mu.Lock()
	s.closed = true
	s.exitCode = exitCode
	for id, ch := range s.subscribers {
		close(ch)
		delete(s.subscribers, id)
	}
	s.mu.Unlock()

	close(s.done)

	// 重要：在释放内部互斥锁之后再执行外部回调，避免回调反查 Session/Manager 引发死锁
	if s.onExit != nil {
		s.onExit(s.id, exitCode)
	}
}

// Subscribe 在同一把写锁内原子完成「获取历史回放快照 + 注册实时订阅通道」，保证 0 丢字、0 重复字
func (s *Session) Subscribe() (snapshot []byte, stream <-chan []byte, unsubscribe func(), exited bool, exitCode int) {
	s.mu.Lock()
	snapshot = s.ring.Snapshot()
	if s.closed {
		code := s.exitCode
		s.mu.Unlock()
		return snapshot, nil, func() {}, true, code
	}

	s.nextSubID++
	subID := s.nextSubID
	ch := make(chan []byte, subscriberBufSize)
	s.subscribers[subID] = ch
	s.mu.Unlock()

	var unsubOnce sync.Once
	unsubscribe = func() {
		unsubOnce.Do(func() {
			s.mu.Lock()
			if existing, ok := s.subscribers[subID]; ok {
				delete(s.subscribers, subID)
				close(existing)
			}
			s.mu.Unlock()
		})
	}

	return snapshot, ch, unsubscribe, false, 0
}

// Snapshot 线程安全地读取最近终端输出（可用于 Phase 4 Handoff 交接包生成）
func (s *Session) Snapshot() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ring.Snapshot()
}

// Status 返回会话当前是否已退出及退出码
func (s *Session) Status() (exited bool, exitCode int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closed, s.exitCode
}

// Write 将用户键盘输入写入伪终端
func (s *Session) Write(data []byte) error {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return ErrSessionClosed
	}

	_, err := s.proc.Write(data)
	return err
}

// Resize 调整伪终端行列尺寸，让终端内的 CLI 工具自动重新排版
func (s *Session) Resize(cols, rows int) error {
	if cols <= 0 || rows <= 0 {
		return fmt.Errorf("%w: cols=%d rows=%d", ErrInvalidSize, cols, rows)
	}

	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return ErrSessionClosed
	}

	return s.proc.Resize(cols, rows)
}

// Kill 主动终止子进程并释放底层 PTY 句柄（可安全重复调用）
func (s *Session) Kill() error {
	var killErr error
	s.closeOnce.Do(func() {
		killErr = s.proc.Kill()
		_ = s.proc.Close()
	})
	return killErr
}

// Wait 阻塞直到会话彻底退出且所有内部协程清理完毕
func (s *Session) Wait() {
	<-s.done
}

// Done 返回一个在会话彻底结束时关闭的只读通道，便于配合 select 超时等待
func (s *Session) Done() <-chan struct{} {
	return s.done
}
