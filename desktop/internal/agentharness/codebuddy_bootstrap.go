package agentharness

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"
)

const codeBuddyNpmPackage = "@tencent-ai/codebuddy-code"

func resolveTrustedNpmCommand() (string, []string, bool) {
	home, _ := os.UserHomeDir()
	if nodeBin := resolveTrustedNodeBin(home); nodeBin != "" {
		nodeDir := filepath.Dir(nodeBin)
		for _, rel := range []string{
			filepath.Join("node_modules", "npm", "bin", "npm-cli.js"),
			filepath.Join("..", "lib", "node_modules", "npm", "bin", "npm-cli.js"),
		} {
			if cli := filepath.Clean(filepath.Join(nodeDir, rel)); statRegularFile(cli) {
				return nodeBin, []string{cli}, true
			}
		}
	}
	if runtime.GOOS != "windows" {
		if p, err := exec.LookPath("npm"); err == nil && filepath.IsAbs(p) {
			return filepath.Clean(p), nil, true
		}
	}
	return "", nil, false
}

func canBootstrapCodeBuddyCLI() bool {
	_, _, ok := resolveTrustedNpmCommand()
	return ok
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
		args := append(append([]string(nil), baseArgs...), "install", "--prefix", installDir, "--no-audit", "--no-fund", "--loglevel=error")
		if registry != "" {
			args = append(args, "--registry", registry)
		}
		args = append(args, codeBuddyNpmPackage)
		stderrBuf := &limitedDiagBuf{}
		cmd := exec.CommandContext(iCtx, bin, args...)
		cmd.Dir, cmd.Env, cmd.Stderr = installDir, BuildSanitizedEnv(), stderrBuf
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
	if runInstall("https://registry.npmmirror.com") != nil {
		if err2 := runInstall(""); err2 != nil {
			return "", errors.New("自动安装腾讯 CodeBuddy CLI 失败：" + err2.Error())
		}
	}
	return resolveStandaloneCodeBuddyCLI()
}
