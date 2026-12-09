package agentharness

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"omnimail/internal/config"
)

type fakeFileInfo struct {
	name string
	mode os.FileMode
}

func (f fakeFileInfo) Name() string       { return f.name }
func (f fakeFileInfo) Size() int64        { return 128 }
func (f fakeFileInfo) Mode() os.FileMode  { return f.mode }
func (f fakeFileInfo) ModTime() time.Time { return time.Time{} }
func (f fakeFileInfo) IsDir() bool        { return f.mode.IsDir() }
func (f fakeFileInfo) Sys() any           { return nil }

func TestMacOSDockFallbackFindsLocalBinAndPackageManagerCLIs(t *testing.T) {
	fakeHome := "/Users/alice"
	localBin := "/Users/alice/.local/bin"
	brewBin := "/opt/homebrew/bin"
	usrLocalBin := "/usr/local/bin"
	agyAppBin := "/Applications/Antigravity.app/Contents/Resources/app/bin"

	// 同时验证真实文件系统下的 ~/.nvm/versions/node/<ver>/bin 自动按版本号降序扫描
	tempHome := t.TempDir()
	nvmOld := filepath.Join(tempHome, ".nvm", "versions", "node", "v20.11.0", "bin")
	nvmNew := filepath.Join(tempHome, ".nvm", "versions", "node", "v22.14.0", "bin")
	for _, d := range []string{nvmOld, nvmNew} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	nvmDirs := unixTrustedFallbackBinDirs("darwin", tempHome)
	idxNew, idxOld := -1, -1
	for i, d := range nvmDirs {
		if d == filepath.Clean(nvmNew) {
			idxNew = i
		}
		if d == filepath.Clean(nvmOld) {
			idxOld = i
		}
	}
	if idxNew < 0 || idxOld < 0 || idxNew >= idxOld {
		t.Fatalf("nvm 多版本目录必须按较新版本优先排列: idxNew=%d idxOld=%d dirs=%v", idxNew, idxOld, nvmDirs)
	}

	modes := map[string]os.FileMode{
		localBin:                          os.ModeDir | 0o755,
		brewBin:                           os.ModeDir | 0o755,
		usrLocalBin:                       os.ModeDir | 0o755,
		agyAppBin:                         os.ModeDir | 0o755,
		path.Join(localBin, "agy"):        0o755,
		path.Join(localBin, "claude"):     0o755,
		path.Join(brewBin, "codex"):       0o755,
		path.Join(usrLocalBin, "cbc"):     0o755,
		path.Join(agyAppBin, "agy-extra"): 0o755,
		path.Join(localBin, "not_exec"):   0o644,
		path.Join(localBin, "world_w"):    0o777,
		path.Join(localBin, "dir_entry"):  os.ModeDir | 0o755,
	}
	statFn := func(p string) (os.FileInfo, error) {
		key := filepath.ToSlash(p)
		if m, ok := modes[key]; ok {
			return fakeFileInfo{name: path.Base(key), mode: m}, nil
		}
		return nil, os.ErrNotExist
	}

	dirs := unixTrustedFallbackBinDirs("darwin", fakeHome)
	for _, tc := range []struct {
		name string
		want string
	}{
		{"agy", "/Users/alice/.local/bin/agy"},
		{"claude", "/Users/alice/.local/bin/claude"},
		{"codex", "/opt/homebrew/bin/codex"},
		{"cbc", "/usr/local/bin/cbc"},
		{"agy-extra", "/Applications/Antigravity.app/Contents/Resources/app/bin/agy-extra"},
	} {
		got, ok := resolveUnixFallbackBinary("darwin", fakeHome, tc.name, statFn)
		if !ok || got != tc.want {
			t.Fatalf("macOS Dock 回退解析 %s 失败: got=(%q, %v), want=%q", tc.name, got, ok, tc.want)
		}
	}

	// 安全边界断言：非可执行文件、目录、全局可写二进制、路径穿越及 Windows 均必须拒绝
	for _, bad := range []string{"not_exec", "world_w", "dir_entry", "../agy", "sub/agy", `\agy`, ""} {
		if got, ok := resolveUnixFallbackBinaryInDirs("darwin", bad, dirs, statFn); ok {
			t.Fatalf("应拒绝不安全或无效候选 %q，却返回了 %q", bad, got)
		}
	}
	if _, ok := resolveUnixFallbackBinaryInDirs("windows", "agy", dirs, statFn); ok {
		t.Fatal("Windows 不应启用 Unix 目录回退解析")
	}

	// 父目录若为全局可写（0777），即使二进制自身为 0755 也必须拦截
	unsafeDir := "/tmp/world-writable-bin"
	modes[unsafeDir] = os.ModeDir | 0o777
	modes[path.Join(unsafeDir, "agy")] = 0o755
	if got, ok := resolveUnixFallbackBinaryInDirs("darwin", "agy", []string{unsafeDir}, statFn); ok {
		t.Fatalf("全局可写目录中的二进制必须被拦截: %q", got)
	}
}

func TestBuildChildEnvPathAugmentsMacOSGuiPathSafely(t *testing.T) {
	fakeHome := "/Users/alice"
	localBin := "/Users/alice/.local/bin"
	brewBin := "/opt/homebrew/bin"
	worldWritableDir := "/usr/local/bin"

	modes := map[string]os.FileMode{
		localBin:         os.ModeDir | 0o755,
		brewBin:          os.ModeDir | 0o755,
		worldWritableDir: os.ModeDir | 0o777,
	}
	statFn := func(p string) (os.FileInfo, error) {
		key := filepath.ToSlash(p)
		if m, ok := modes[key]; ok {
			return fakeFileInfo{name: path.Base(key), mode: m}, nil
		}
		return nil, os.ErrNotExist
	}

	dirs := unixTrustedFallbackBinDirs("darwin", fakeHome)
	dockPath := "/usr/bin:/bin:/usr/sbin:/sbin"
	merged := buildChildEnvPathWithDirs("darwin", dockPath, dirs, statFn)
	parts := strings.Split(merged, ":")

	if len(parts) != 6 || parts[0] != "/usr/bin" || parts[1] != "/bin" || parts[4] != localBin || parts[5] != brewBin {
		t.Fatalf("macOS Dock PATH 补齐顺序或去重异常: %v", parts)
	}
	for _, p := range parts {
		if p == worldWritableDir {
			t.Fatalf("子进程 PATH 不得拼入全局可写目录: %v", parts)
		}
	}

	winOriginal := `C:\Windows\system32;C:\Program Files\nodejs`
	if gotWin := buildChildEnvPathWithDirs("windows", winOriginal, dirs, statFn); gotWin != winOriginal {
		t.Fatalf("Windows PATH 必须保持原样不改写: got=%q want=%q", gotWin, winOriginal)
	}

	// 验证 buildEngineEnv 在 isolated 模式下同样输出包含 PATH 的净化环境变量
	isoEnv, isoHome, err := buildEngineEnv(config.AgentCredentialIsolated, t.TempDir(), "agy")
	if err != nil || isoHome == "" || !strings.Contains(strings.Join(isoEnv, "\n"), "PATH=") {
		t.Fatalf("buildEngineEnv(isolated) 异常或缺少 PATH: home=%q err=%v env=%v", isoHome, err, isoEnv)
	}
}

func TestResolveTrustedBinaryEndToEndOnUnixMinimalPath(t *testing.T) {
	if _, err := ResolveTrustedBinary("relative/agy", "agy"); err == nil {
		t.Fatal("ResolveTrustedBinary 必须拒绝相对 overridePath")
	}
	if runtime.GOOS == "windows" {
		return
	}
	fakeHome := t.TempDir()
	localBin := filepath.Join(fakeHome, ".local", "bin")
	nodeBinDir := filepath.Join(fakeHome, ".nvm", "versions", "node", "v22.14.0", "bin")
	for _, d := range []string{localBin, nodeBinDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fakeNode := filepath.Join(nodeBinDir, "node")
	if err := os.WriteFile(fakeNode, []byte("#!/bin/sh\necho 'agy 1.5.27'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	agyPath := filepath.Join(localBin, "agy")
	if err := os.WriteFile(agyPath, []byte("#!/usr/bin/env node\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", fakeHome)
	t.Setenv("PATH", "/usr/bin:/bin:/usr/sbin:/sbin")

	resolved, err := ResolveTrustedBinary("", "agy")
	if err != nil || resolved != filepath.Clean(agyPath) {
		t.Fatalf("Unix Dock 最小 PATH 下 ResolveTrustedBinary 应命中 ~/.local/bin/agy: got=%q err=%v", resolved, err)
	}
	isoEnv, _, err := buildEngineEnv(config.AgentCredentialIsolated, t.TempDir(), "agy")
	if err != nil {
		t.Fatal(err)
	}
	if ver := ProbeVersionLine(context.Background(), resolved, isoEnv, "--version"); ver != "agy 1.5.27" {
		t.Fatalf("#!/usr/bin/env node 脚本在 isolated 模式下应借助补齐的真实用户 PATH 正常运行: got=%q", ver)
	}
}
