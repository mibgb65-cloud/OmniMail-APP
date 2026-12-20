//go:build windows

package mcpbridge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"omnimail/internal/agentharness"
)

func TestIsolatedPluginCLI(t *testing.T) {
	if os.Getenv("OMNIMAIL_TEST_PLUGIN_CLI") == "child" {
		if err := isolatedPluginCLI(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	if os.Getenv("OMNIMAIL_TEST_PLUGIN_CLI") != "1" {
		t.Skip("需要本机 Codex 和 Claude Code")
	}
	root := filepath.Join(t.TempDir(), "local plugin test")
	for _, p := range []string{"codex", "claude", "AppData", "Local"} {
		if err := os.MkdirAll(filepath.Join(root, p), 0700); err != nil {
			t.Fatal(err)
		}
	}
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "-test.run=^TestIsolatedPluginCLI$")
	cmd.Dir = root
	cmd.Env = []string{"OMNIMAIL_TEST_PLUGIN_CLI=child", "CODEX_HOME=" + filepath.Join(root, "codex"), "CLAUDE_CONFIG_DIR=" + filepath.Join(root, "claude"), "HOME=" + root, "USERPROFILE=" + root, "APPDATA=" + filepath.Join(root, "AppData"), "LOCALAPPDATA=" + filepath.Join(root, "Local"), "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1"}
	for _, k := range []string{"SystemRoot", "SystemDrive", "WINDIR", "Path", "PATHEXT", "TMP", "TEMP", "USERname", "COMSPEC", "ProgramFiles", "ProgramData"} {
		cmd.Env = append(cmd.Env, k+"="+os.Getenv(k))
	}
	data, err := fixtureCommand(cmd)
	if err != nil {
		t.Fatal(err, string(data))
	}
	t.Log(string(data))
}

func isolatedPluginCLI() error {
	ctx, cancel := context.WithTimeout(context.Background(), 70*time.Second)
	defer cancel()
	cwd, _ := os.Getwd()
	if os.Getenv("CODEX_HOME") != filepath.Join(cwd, "codex") || os.Getenv("CLAUDE_CONFIG_DIR") != filepath.Join(cwd, "claude") {
		return fmt.Errorf("测试目录隔离失败")
	}
	key, port, sess, cleanup, err := testMailbox(cwd)
	if err != nil {
		return err
	}
	defer cleanup()
	id := key.Client.ID
	launch, err := Prepare(sess.DB, sess.Meta.ID, id, key.PlainToken, port)
	if err != nil {
		return err
	}
	if !HasSavedConnection(id) {
		return fmt.Errorf("未找到受保护的连接")
	}
	if _, err = Prepare(sess.DB, "different", id, "", port); err == nil {
		return fmt.Errorf("允许其他工作空间复用授权")
	}
	if _, err = Prepare(sess.DB, sess.Meta.ID, id, "", port); err != nil {
		return fmt.Errorf("未能复用原有连接: %w", err)
	}
	fmt.Println("Local connection reimport passed")
	self, err := os.Executable()
	if err != nil {
		return err
	}
	launch.Command = filepath.Join(cwd, "OmniMail fixture.exe")
	if err = os.Link(self, launch.Command); err != nil {
		return err
	}
	dir, name, err := WritePlugin(id, launch)
	if err != nil {
		return err
	}
	if err := agentharness.InstallCodexPlugin(ctx, dir, name); err != nil {
		return err
	}
	fmt.Println("Codex marketplace + plugin add passed")
	contents, err := os.ReadFile(filepath.Join(cwd, "codex", "config.toml"))
	if err != nil || !bytes.Contains(contents, []byte(name)) || bytes.Contains(contents, []byte(key.PlainToken)) {
		return fmt.Errorf("Codex 插件配置未生效")
	}
	if err := agentharness.InstallCodexPlugin(ctx, dir, name); err != nil {
		return fmt.Errorf("Codex repeat install: %w", err)
	}
	fmt.Println("Codex repeat import passed")
	name, _, _ = strings.Cut(name, "@")
	payload, _ := json.Marshal(launch)
	if err = agentharness.InstallClaudeMCP(ctx, name, payload); err != nil {
		return err
	}
	cfg, err := os.ReadFile(filepath.Join(cwd, "claude", ".claude.json"))
	if err != nil || !bytes.Contains(cfg, []byte(name)) || bytes.Contains(cfg, []byte(key.PlainToken)) {
		return fmt.Errorf("Claude 配置未生效")
	}
	fmt.Println("Claude Code add-json passed")
	if err := checkCodexDiscovery(ctx, name); err != nil {
		return err
	}
	probe := exec.CommandContext(ctx, "claude", "mcp", "get", name)
	info, err := probe.Output()
	if err != nil || !bytes.Contains(info, []byte("Connected")) {
		return fmt.Errorf("Claude MCP 未连接，退出状态 %v", err)
	}
	fmt.Println("Claude MCP connected")
	if err = SyncPort(id, 42892); err != nil {
		return err
	}
	if saved, err := loadConnection(id); err != nil || saved.Port != 42892 || saved.Token != key.PlainToken {
		return fmt.Errorf("端口更新失败")
	}
	if err := Forget(id); err != nil {
		return err
	}
	if _, err = Prepare(sess.DB, sess.Meta.ID, id, "", port); err == nil || HasSavedConnection(id) {
		return fmt.Errorf("撤销后仍可读")
	}
	return nil
}
