package agentharness

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// resolveStandaloneCodeBuddyCLI 查找官方独立 @tencent-ai/codebuddy-code CLI：
// 1. 优先解析直连 node(.exe) + 入口脚本（涵盖托管目录、nvm-desktop installs 目录与全局 npm 目录，绕过 nvm proxy.exe / cmd.exe 多级垫片）；
// 2. 系统 PATH 中的原生 codebuddy / cbc / codebuddy-code。
func resolveStandaloneCodeBuddyCLI() (string, error) {
	home, _ := os.UserHomeDir()
	nodeBin := resolveTrustedNodeBin(home)
	if nodeBin != "" {
		for _, pair := range candidateNodeScriptPairs(home, nodeBin) {
			if statRegularFile(pair.script) {
				return pair.node + "\x00" + filepath.Clean(pair.script), nil
			}
		}
	}
	for _, name := range []string{"codebuddy", "cbc", "codebuddy-code"} {
		if b, err := ResolveTrustedBinary("", name); err == nil {
			return b, nil
		}
	}
	return "", ErrMissingExecutable
}

type nodeScriptPair struct {
	node   string
	script string
}

func statRegularFile(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func sortedSubdirsDesc(dir string) []string {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(names)))
	return names
}

func candidateNodeScriptPairs(home, defaultNode string) []nodeScriptPair {
	var out []nodeScriptPair
	scriptRel := filepath.Join("node_modules", "@tencent-ai", "codebuddy-code", "bin", "codebuddy")
	if home != "" {
		out = append(out, nodeScriptPair{
			node:   defaultNode,
			script: filepath.Join(home, ".omnimail", "agent-runtimes", "codebuddy", scriptRel),
		})
	}
	switch runtime.GOOS {
	case "windows":
		if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
			nvmInstalls := filepath.Join(lad, "Author Software", "nvm", "installs")
			for _, v := range sortedSubdirsDesc(nvmInstalls) {
				if nExe := filepath.Join(nvmInstalls, v, "node.exe"); statRegularFile(nExe) {
					out = append(out, nodeScriptPair{node: nExe, script: filepath.Join(nvmInstalls, v, scriptRel)})
				}
			}
		}
		if appData := os.Getenv("APPDATA"); appData != "" {
			out = append(out, nodeScriptPair{node: defaultNode, script: filepath.Join(appData, "npm", scriptRel)})
		}
	case "darwin":
		out = append(out,
			nodeScriptPair{node: defaultNode, script: filepath.Join("/opt/homebrew/lib", scriptRel)},
			nodeScriptPair{node: defaultNode, script: filepath.Join("/usr/local/lib", scriptRel)},
		)
		if home != "" {
			out = append(out, nodeScriptPair{node: defaultNode, script: filepath.Join(home, ".npm-global", "lib", scriptRel)})
			nvmVers := filepath.Join(home, ".nvm", "versions", "node")
			for _, v := range sortedSubdirsDesc(nvmVers) {
				nBin := filepath.Join(nvmVers, v, "bin", "node")
				if statRegularFile(nBin) {
					out = append(out, nodeScriptPair{node: nBin, script: filepath.Join(nvmVers, v, "lib", scriptRel)})
				}
			}
		}
	default:
		out = append(out, nodeScriptPair{node: defaultNode, script: filepath.Join("/usr/local/lib", scriptRel)})
		if home != "" {
			out = append(out, nodeScriptPair{node: defaultNode, script: filepath.Join(home, ".npm-global", "lib", scriptRel)})
			nvmVers := filepath.Join(home, ".nvm", "versions", "node")
			for _, v := range sortedSubdirsDesc(nvmVers) {
				nBin := filepath.Join(nvmVers, v, "bin", "node")
				if statRegularFile(nBin) {
					out = append(out, nodeScriptPair{node: nBin, script: filepath.Join(nvmVers, v, "lib", scriptRel)})
				}
			}
		}
	}
	return out
}

func resolveTrustedNodeBin(home string) string {
	if runtime.GOOS == "windows" {
		if lad := os.Getenv("LOCALAPPDATA"); lad != "" {
			nvmInstalls := filepath.Join(lad, "Author Software", "nvm", "installs")
			for _, v := range sortedSubdirsDesc(nvmInstalls) {
				if cand := filepath.Join(nvmInstalls, v, "node.exe"); statRegularFile(cand) {
					return filepath.Clean(cand)
				}
			}
		}
	}
	if home != "" {
		verRoot := filepath.Join(home, ".workbuddy", "binaries", "node", "versions")
		relExe := filepath.Join("bin", "node")
		if runtime.GOOS == "windows" {
			relExe = "node.exe"
		}
		for _, n := range sortedSubdirsDesc(verRoot) {
			if cand := filepath.Join(verRoot, n, relExe); statRegularFile(cand) {
				return filepath.Clean(cand)
			}
		}
	}
	nodeName := "node"
	if runtime.GOOS == "windows" {
		nodeName = "node.exe"
	}
	if p, err := exec.LookPath(nodeName); err == nil && filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	if runtime.GOOS != "windows" {
		if p, ok := resolveUnixFallbackBinary(runtime.GOOS, home, "node", os.Stat); ok {
			return p
		}
	}
	return ""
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
	return false
}
