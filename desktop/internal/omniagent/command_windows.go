//go:build windows

package omniagent

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const powerShellEncoding = `[Console]::OutputEncoding=[System.Text.UTF8Encoding]::new($false); $OutputEncoding=[Console]::OutputEncoding; `
const powerShellExitFooter = "\n$ok = $?\n$code = $LASTEXITCODE\nif ($code) { exit $code }\nif (-not $ok) { exit 1 }\n"

func powerShellBinary() string {
	if root := strings.TrimSpace(os.Getenv("SystemRoot")); root != "" {
		path := filepath.Join(root, "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	return "powershell.exe"
}

func newShellCommand(ctx context.Context, command string) *exec.Cmd {
	script := powerShellEncoding + command + powerShellExitFooter
	cmd := exec.CommandContext(ctx, powerShellBinary(),
		"-NoLogo", "-NoProfile", "-NonInteractive", "-InputFormat", "None", "-ExecutionPolicy", "Bypass", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return os.ErrProcessDone
		}
		if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run(); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}
	cmd.WaitDelay = 2 * time.Second
	return cmd
}
