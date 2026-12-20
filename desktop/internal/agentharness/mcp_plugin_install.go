package agentharness

import (
	"bytes"
	"context"
	"errors"
	"os"
	"time"
)

func runPluginCommand(ctx context.Context, cli string, payload []byte, args ...string) error {
	bin, err := ResolveTrustedBinary("", cli)
	if err != nil {
		return ErrMissingExecutable
	}
	cmd := BuildCommand(ctx, bin, args...)
	dir, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	cmd.Dir = dir
	cmd.Stdin = bytes.NewReader(payload)
	cmd.WaitDelay = 2 * time.Second
	configureChildProcess(cmd)
	if err = cmd.Start(); err != nil {
		return err
	}
	release := bindProcessGuard(cmd)
	defer release()
	return cmd.Wait()
}

func InstallCodexPlugin(ctx context.Context, dir, plugin string) error {
	if err := runPluginCommand(ctx, "codex", nil, "plugin", "marketplace", "add", dir); err != nil {
		if errors.Is(err, ErrMissingExecutable) {
			return err
		}
		// 同一个市场已注册时仍可重试安装，插件标识与当前连接绑定。
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	if err := runPluginCommand(ctx, "codex", nil, "plugin", "add", plugin, "--json"); err != nil {
		return errors.New("Codex 插件安装失败，请检查 CLI 版本或改用通用配置")
	}
	return nil
}

func InstallClaudeMCP(ctx context.Context, name string, data []byte) error {
	if err := runPluginCommand(ctx, "claude", data, "mcp", "add-json", "--scope", "user", name, "-"); err != nil {
		return errors.New("Claude Code 配置导入失败，请检查 CLI 或改用通用配置")
	}
	return nil
}
