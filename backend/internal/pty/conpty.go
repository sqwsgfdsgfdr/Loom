package pty

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"

	gopty "github.com/aymanbagabas/go-pty"
)

// nativePTY 封装 github.com/aymanbagabas/go-pty（Windows 下使用 ConPTY，Unix 下使用原生 PTY）
type nativePTY struct {
	ptmx      gopty.Pty
	cmd       *gopty.Cmd
	closeOnce sync.Once
	closeErr  error
}

func spawnNativePTY(opts StartOptions) (ptyProcess, error) {
	ptmx, err := gopty.New()
	if err != nil {
		return nil, fmt.Errorf("create pty: %w", err)
	}

	if err := ptmx.Resize(opts.Cols, opts.Rows); err != nil {
		_ = ptmx.Close()
		return nil, fmt.Errorf("set initial pty size (%dx%d): %w", opts.Cols, opts.Rows, err)
	}

	// go-pty 的 Command 不会自动搜索 PATH；若传入纯命令名（如 powershell.exe / claude），
	// 且同时设置了 cmd.Dir，需先通过 exec.LookPath 解析出绝对路径
	resolvedCmd := opts.Command
	if !filepath.IsAbs(resolvedCmd) && filepath.Base(resolvedCmd) == resolvedCmd {
		lp, err := exec.LookPath(resolvedCmd)
		if err != nil {
			_ = ptmx.Close()
			return nil, fmt.Errorf("lookup command %q in PATH: %w", opts.Command, err)
		}
		resolvedCmd = lp
	}

	cmd := ptmx.Command(resolvedCmd, opts.Args...)
	if opts.Dir != "" {
		cmd.Dir = opts.Dir
	}
	if len(opts.Env) > 0 {
		cmd.Env = append(os.Environ(), opts.Env...)
	}

	if err := cmd.Start(); err != nil {
		_ = ptmx.Close()
		return nil, fmt.Errorf("start command %q in pty: %w", opts.Command, err)
	}

	return &nativePTY{
		ptmx: ptmx,
		cmd:  cmd,
	}, nil
}

func (n *nativePTY) Read(p []byte) (int, error) {
	return n.ptmx.Read(p)
}

func (n *nativePTY) Write(p []byte) (int, error) {
	return n.ptmx.Write(p)
}

func (n *nativePTY) Resize(cols, rows int) error {
	return n.ptmx.Resize(cols, rows)
}

func (n *nativePTY) Wait() (int, error) {
	err := n.cmd.Wait()
	if n.cmd.ProcessState != nil {
		return n.cmd.ProcessState.ExitCode(), err
	}
	if err != nil {
		return -1, err
	}
	return 0, nil
}

func (n *nativePTY) Kill() error {
	if n.cmd != nil && n.cmd.Process != nil {
		return n.cmd.Process.Kill()
	}
	return nil
}

// Close 用 sync.Once 保护底层 Win32 ClosePseudoConsole 句柄，防止重复关闭触发未定义行为
func (n *nativePTY) Close() error {
	n.closeOnce.Do(func() {
		n.closeErr = n.ptmx.Close()
	})
	return n.closeErr
}
