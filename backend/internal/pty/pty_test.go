package pty

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// fakePTY 用于脱离 OS 进程、确定性测试并发广播、慢消费者与资源清理逻辑
type fakePTY struct {
	outCh    chan []byte
	inBuf    bytes.Buffer
	inMu     sync.Mutex
	waitCh   chan int
	killed   atomic.Bool
	closed   atomic.Bool
	closeCh  chan struct{}
	once     sync.Once
	lastCols int
	lastRows int
}

func newFakePTY() *fakePTY {
	return &fakePTY{
		outCh:   make(chan []byte, 256),
		waitCh:  make(chan int, 1),
		closeCh: make(chan struct{}),
	}
}

func (f *fakePTY) emit(data string) {
	f.outCh <- []byte(data)
}

func (f *fakePTY) finish(exitCode int) {
	close(f.outCh)
	f.waitCh <- exitCode
}

func (f *fakePTY) Read(p []byte) (int, error) {
	select {
	case chunk, ok := <-f.outCh:
		if !ok {
			return 0, io.EOF
		}
		n := copy(p, chunk)
		return n, nil
	case <-f.closeCh:
		return 0, io.EOF
	}
}

func (f *fakePTY) Write(p []byte) (int, error) {
	f.inMu.Lock()
	defer f.inMu.Unlock()
	return f.inBuf.Write(p)
}

func (f *fakePTY) Resize(cols, rows int) error {
	f.inMu.Lock()
	defer f.inMu.Unlock()
	f.lastCols = cols
	f.lastRows = rows
	return nil
}

func (f *fakePTY) Wait() (int, error) {
	select {
	case code := <-f.waitCh:
		return code, nil
	case <-f.closeCh:
		return -1, nil
	}
}

func (f *fakePTY) Kill() error {
	f.killed.Store(true)
	_ = f.Close()
	return nil
}

func (f *fakePTY) Close() error {
	f.once.Do(func() {
		f.closed.Store(true)
		close(f.closeCh)
	})
	return nil
}

func TestSessionReplayLiveStreamAndOnExit(t *testing.T) {
	fake := newFakePTY()
	exitCh := make(chan int, 1)

	sess := newSession("s1", fake, 1024, func(id string, code int) {
		if id == "s1" {
			exitCh <- code
		}
	})

	// 1. 订阅前先吐出历史数据
	fake.emit("history-line\n")
	// 等待 readLoop 消费进 RingBuffer
	deadline := time.Now().Add(2 * time.Second)
	for string(sess.Snapshot()) != "history-line\n" {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting for history snapshot, got %q", string(sess.Snapshot()))
		}
		time.Sleep(5 * time.Millisecond)
	}

	// 2. 原子订阅：应立刻拿到 history-line，且实时流仅收到之后的 live-line（0 丢字 0 重复）
	snap, stream, unsub, exited, _ := sess.Subscribe()
	defer unsub()
	if exited {
		t.Fatalf("expected session running")
	}
	if string(snap) != "history-line\n" {
		t.Fatalf("expected snapshot 'history-line\\n', got %q", string(snap))
	}

	fake.emit("live-line\n")
	select {
	case chunk := <-stream:
		if string(chunk) != "live-line\n" {
			t.Fatalf("expected 'live-line\\n', got %q", string(chunk))
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for live chunk")
	}

	// 3. 进程退出：订阅通道应自动关闭，且 onExit 收到准确退出码
	fake.finish(42)

	select {
	case _, ok := <-stream:
		if ok {
			t.Fatal("expected subscriber channel to be closed on exit")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for stream close")
	}

	select {
	case code := <-exitCh:
		if code != 42 {
			t.Fatalf("expected exit code 42, got %d", code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for onExit callback")
	}
}

func TestSessionSlowConsumerDoesNotBlockProducer(t *testing.T) {
	fake := newFakePTY()
	sess := newSession("s-slow", fake, 64*1024, nil)

	// 慢观众：订阅后绝不读取 Channel，模拟卡死的浏览器标签页
	_, _, unsubSlow, _, _ := sess.Subscribe()
	defer unsubSlow()

	// 正常观众：持续读取验证流完全不受慢观众阻塞
	_, fastCh, unsubFast, _, _ := sess.Subscribe()
	defer unsubFast()

	const totalChunks = 150 // 远超 subscriberBufSize(64)
	received := make(chan int, 1)
	go func() {
		count := 0
		for range fastCh {
			count++
		}
		received <- count
	}()

	for i := 0; i < totalChunks; i++ {
		fake.emit(fmt.Sprintf("msg-%03d\n", i))
	}
	fake.finish(0)

	select {
	case <-sess.Done():
	case <-time.After(3 * time.Second):
		t.Fatal("slow consumer deadlocked PTY session")
	}

	gotCount := <-received
	if gotCount == 0 {
		t.Fatal("expected fast consumer to receive messages")
	}
	if !strings.Contains(string(sess.Snapshot()), "msg-149") {
		t.Fatalf("expected final message in ring buffer, got tail: %q", string(sess.Snapshot()))
	}
}

func TestManagerLifecycleAndCloseAll(t *testing.T) {
	var created []*fakePTY
	var mu sync.Mutex

	mgr := newManagerWithSpawner(func(opts StartOptions) (ptyProcess, error) {
		f := newFakePTY()
		mu.Lock()
		created = append(created, f)
		mu.Unlock()
		return f, nil
	})

	s1, err := mgr.Start(StartOptions{ID: "sess-1", Command: "shell"})
	if err != nil {
		t.Fatalf("Start sess-1 failed: %v", err)
	}
	if _, err := mgr.Start(StartOptions{ID: "sess-1", Command: "shell"}); !errors.Is(err, ErrSessionExists) {
		t.Fatalf("expected ErrSessionExists, got %v", err)
	}
	if _, err := mgr.Start(StartOptions{ID: "sess-2", Command: "shell"}); err != nil {
		t.Fatalf("Start sess-2 failed: %v", err)
	}

	if got, err := mgr.Get("sess-1"); err != nil || got != s1 {
		t.Fatalf("Get(sess-1) mismatch: %v, %v", got, err)
	}
	if mgr.Count() != 2 {
		t.Fatalf("expected 2 sessions, got %d", mgr.Count())
	}

	mgr.CloseAll(2 * time.Second)
	if mgr.Count() != 0 {
		t.Fatalf("expected 0 sessions after CloseAll, got %d", mgr.Count())
	}
	for i, f := range created {
		if !f.killed.Load() {
			t.Fatalf("expected fake process %d to be killed", i)
		}
	}
}

func TestRealNativePTYInteractiveCommand(t *testing.T) {
	mgr := NewManager()
	defer mgr.CloseAll(3 * time.Second)

	var cmd string
	var args []string
	var input string
	if runtime.GOOS == "windows" {
		cmd = "cmd.exe"
		args = []string{"/Q"}
		input = "echo LOOM_CONPTY_HELLO\r\nexit\r\n"
	} else {
		cmd = "sh"
		input = "echo LOOM_CONPTY_HELLO\nexit\n"
	}

	sess, err := mgr.Start(StartOptions{
		ID:      "real-pty-1",
		Command: cmd,
		Args:    args,
		Dir:     t.TempDir(),
		Cols:    100,
		Rows:    24,
	})
	if err != nil {
		t.Fatalf("Start real PTY failed: %v", err)
	}

	if err := sess.Resize(120, 32); err != nil {
		t.Fatalf("Resize real PTY failed: %v", err)
	}

	if err := sess.Write([]byte(input)); err != nil {
		t.Fatalf("Write to real PTY failed: %v", err)
	}

	select {
	case <-sess.Done():
	case <-time.After(10 * time.Second):
		_ = sess.Kill()
		t.Fatalf("real PTY session timed out; captured output:\n%s", string(sess.Snapshot()))
	}

	output := string(sess.Snapshot())
	if !strings.Contains(output, "LOOM_CONPTY_HELLO") {
		t.Fatalf("expected real PTY output to contain LOOM_CONPTY_HELLO, got:\n%s", output)
	}

	exited, exitCode := sess.Status()
	if !exited || exitCode != 0 {
		t.Fatalf("expected exited=true exitCode=0, got exited=%v exitCode=%d", exited, exitCode)
	}
}
