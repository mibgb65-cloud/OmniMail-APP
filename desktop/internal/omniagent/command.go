package omniagent

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func commandWorkDir(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", ErrScope
		}
		return home, nil
	}
	clean := filepath.Clean(strings.TrimSpace(raw))
	if !filepath.IsAbs(clean) {
		return "", ErrScope
	}
	info, err := os.Stat(clean)
	if err != nil || !info.IsDir() {
		return "", ErrScope
	}
	return clean, nil
}

func commandPermission(a arguments) (string, error) {
	cwd, err := commandWorkDir(a.Cwd)
	if err != nil {
		return "", err
	}
	timeout := a.TimeoutSeconds
	if timeout == 0 {
		timeout = 30
	}
	return fmt.Sprintf("在本机执行命令（%s · 非交互 · 超时 %d 秒）\n工作目录：%s\n命令：%s\n命令以当前用户权限运行，可能读取或修改本机文件。",
		shellName(), timeout, cwd, clip(strings.TrimSpace(a.Command), 3000)), nil
}

func (i invocation) runCommand(ctx context.Context) (string, error) {
	if !i.settings.OmniAdvancedPermissions {
		return "", ErrScope
	}
	cwd, err := commandWorkDir(i.args.Cwd)
	if err != nil {
		return "", err
	}
	timeout := time.Duration(i.args.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := newShellCommand(runCtx, i.args.Command)
	cmd.Dir = cwd
	cmd.Env = shellCommandEnv()
	out := &commandOutput{limit: 32 << 10}
	cmd.Stdout, cmd.Stderr = out, out
	if err := cmd.Start(); err != nil {
		return "", err
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	timedOut := runCtx.Err() == context.DeadlineExceeded
	exitCode := 0
	if waitErr != nil && !timedOut {
		var exitErr *exec.ExitError
		if !errors.As(waitErr, &exitErr) {
			return "", waitErr
		}
		exitCode = exitErr.ExitCode()
	}
	if timedOut {
		exitCode = -1
	}
	var b strings.Builder
	fmt.Fprintf(&b, "工作目录：%s\n退出码：%d\n", cwd, exitCode)
	if timedOut {
		fmt.Fprintf(&b, "命令超时（%d 秒），已终止。\n", int(timeout/time.Second))
	}
	if out.Truncated() {
		b.WriteString("输出（已截断）：\n")
	} else {
		b.WriteString("输出：\n")
	}
	output := out.String()
	if strings.TrimSpace(output) == "" {
		b.WriteString("（无输出）")
	} else {
		b.WriteString(output)
	}
	return b.String(), nil
}

type commandOutput struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (w *commandOutput) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	remaining := w.limit - w.buf.Len()
	if remaining <= 0 {
		w.truncated = true
		return len(p), nil
	}
	n := min(remaining, len(p))
	_, _ = w.buf.Write(p[:n])
	if n < len(p) {
		w.truncated = true
	}
	return len(p), nil
}

func (w *commandOutput) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
}

func (w *commandOutput) Truncated() bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.truncated
}
