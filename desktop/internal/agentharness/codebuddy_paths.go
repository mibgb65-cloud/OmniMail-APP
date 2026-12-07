package agentharness

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

const codeBuddyNpmPackage = "@tencent-ai/codebuddy-code"

// resolveStandaloneCodeBuddyCLI 查找官方独立 @tencent-ai/codebuddy-code CLI：
// 1. 系统 PATH 中的 codebuddy / cbc / codebuddy-code；
// 2. OmniMail 托管私有目录 ~/.omnimail/agent-runtimes/codebuddy；
// 3. 常见全局 npm / nvm 目录（防止桌面 GUI 启动时未继承终端 PATH）。
// 注意：严禁回退到 WorkBuddy 桌面端 app.asar.unpacked/cli（其 lite-wb 宿主包受桌面宿主键保护且不含外部 ACP/CLI 鉴权支持）。
func resolveStandaloneCodeBuddyCLI() (string, error) {
	for _, name := range []string{"codebuddy", "cbc", "codebuddy-code"} {
		if b, err := ResolveTrustedBinary("", name); err == nil {
			return b, nil
		}
	}
	home, _ := os.UserHomeDir()
	nodeBin := resolveTrustedNodeBin(home)
	if nodeBin == "" {
		return "", ErrMissingExecutable
	}
	for _, script := range candidateStandaloneCodeBuddyScripts(home) {
		if st, err := os.Stat(script); err == nil && !st.IsDir() {
			return nodeBin + "\x00" + filepath.Clean(script), nil
		}
	}
	return "", ErrMissingExecutable
}

func candidateStandaloneCodeBuddyScripts(home string) []string {
	var out []string
	if home != "" {
		managed := filepath.Join(home, ".omnimail", "agent-runtimes", "codebuddy", "node_modules", "@tencent-ai", "codebuddy-code", "bin", "codebuddy")
		out = append(out, managed)
	}
	switch runtime.GOOS {
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			out = append(out, filepath.Join(appData, "npm", "node_modules", "@tencent-ai", "codebuddy-code", "bin", "codebuddy"))
		}
	case "darwin":
		out = append(out,
			"/opt/homebrew/lib/node_modules/@tencent-ai/codebuddy-code/bin/codebuddy",
			"/usr/local/lib/node_modules/@tencent-ai/codebuddy-code/bin/codebuddy",
		)
	default:
		out = append(out, "/usr/local/lib/node_modules/@tencent-ai/codebuddy-code/bin/codebuddy")
		if home != "" {
			out = append(out, filepath.Join(home, ".npm-global", "lib", "node_modules", "@tencent-ai", "codebuddy-code", "bin", "codebuddy"))
		}
	}
	return out
}

func resolveTrustedNodeBin(home string) string {
	nodeName := "node"
	if runtime.GOOS == "windows" {
		nodeName = "node.exe"
	}
	if p, err := exec.LookPath(nodeName); err == nil && filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	if home == "" {
		return ""
	}
	verRoot := filepath.Join(home, ".workbuddy", "binaries", "node", "versions")
	entries, err := os.ReadDir(verRoot)
	if err != nil {
		return ""
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	relExe := filepath.Join("bin", "node")
	if runtime.GOOS == "windows" {
		relExe = "node.exe"
	}
	for _, n := range names {
		cand := filepath.Join(verRoot, n, relExe)
		if st, err := os.Stat(cand); err == nil && !st.IsDir() {
			return filepath.Clean(cand)
		}
	}
	return ""
}

func resolveTrustedNpmCommand() (string, []string, bool) {
	home, _ := os.UserHomeDir()
	nodeBin := resolveTrustedNodeBin(home)
	if nodeBin != "" {
		nodeDir := filepath.Dir(nodeBin)
		for _, rel := range []string{
			filepath.Join("node_modules", "npm", "bin", "npm-cli.js"),
			filepath.Join("..", "lib", "node_modules", "npm", "bin", "npm-cli.js"),
		} {
			cli := filepath.Clean(filepath.Join(nodeDir, rel))
			if st, err := os.Stat(cli); err == nil && !st.IsDir() {
				return nodeBin, []string{cli}, true
			}
		}
	}
	npmName := "npm"
	if runtime.GOOS == "windows" {
		npmName = "npm.cmd"
	}
	if p, err := exec.LookPath(npmName); err == nil && filepath.IsAbs(p) && runtime.GOOS != "windows" {
		return filepath.Clean(p), nil, true
	}
	return "", nil, false
}

func canBootstrapCodeBuddyCLI() bool {
	_, _, ok := resolveTrustedNpmCommand()
	return ok
}

func isWorkBuddyDesktopInstalled() bool {
	home, _ := os.UserHomeDir()
	if home != "" {
		if st, err := os.Stat(filepath.Join(home, ".workbuddy")); err == nil && st.IsDir() {
			return true
		}
	}
	if runtime.GOOS == "darwin" {
		if st, err := os.Stat("/Applications/WorkBuddy.app"); err == nil && st.IsDir() {
			return true
		}
	}
	if runtime.GOOS == "windows" {
		if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
			if st, err := os.Stat(filepath.Join(lad, "Programs", "WorkBuddy")); err == nil && st.IsDir() {
				return true
			}
		}
	}
	return false
}

func bootstrapManagedCodeBuddyCLI(ctx context.Context) (string, error) {
	bin, baseArgs, ok := resolveTrustedNpmCommand()
	if !ok {
		return "", errors.New("未检测到可用的 Node.js / npm 环境，请先执行 npm i -g @tencent-ai/codebuddy-code")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errors.New("无法定位用户目录以安装 CodeBuddy CLI")
	}
	installDir := filepath.Join(home, ".omnimail", "agent-runtimes", "codebuddy")
	if err := os.MkdirAll(installDir, 0o700); err != nil {
		return "", err
	}
	_ = os.WriteFile(filepath.Join(installDir, "package.json"), []byte(`{"private":true}`), 0o600)

	iCtx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	runInstall := func(registry string) error {
		args := append([]string(nil), baseArgs...)
		args = append(args, "install", "--prefix", installDir, "--no-audit", "--no-fund", "--loglevel=error")
		if registry != "" {
			args = append(args, "--registry", registry)
		}
		args = append(args, codeBuddyNpmPackage)
		stderrBuf := &limitedDiagBuf{}
		cmd := exec.CommandContext(iCtx, bin, args...)
		cmd.Dir = installDir
		cmd.Env = BuildSanitizedEnv()
		cmd.Stderr = stderrBuf
		configureChildProcess(cmd)
		if err := cmd.Start(); err != nil {
			return err
		}
		guard := bindProcessGuard(cmd)
		waitErr := cmd.Wait()
		guard()
		if waitErr != nil {
			return wrapSubprocessError(waitErr, stderrBuf, "")
		}
		return nil
	}
	if err := runInstall("https://registry.npmmirror.com"); err != nil {
		if err2 := runInstall(""); err2 != nil {
			return "", errors.New("自动安装腾讯 CodeBuddy CLI 失败：" + err2.Error())
		}
	}
	return resolveStandaloneCodeBuddyCLI()
}
