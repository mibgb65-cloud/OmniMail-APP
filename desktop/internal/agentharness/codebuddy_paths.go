package agentharness

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"omnimail/internal/config"
)

func discoverBundledWorkBuddyCLI() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", false
	}
	nodeBin := resolveWorkBuddyNodeBin(home)
	if nodeBin == "" {
		return "", false
	}
	for _, script := range candidateWorkBuddyScripts(home) {
		if st, err := os.Stat(script); err == nil && !st.IsDir() {
			return nodeBin + "\x00" + filepath.Clean(script), true
		}
	}
	return "", false
}

func resolveWorkBuddyNodeBin(home string) string {
	verRoot := filepath.Join(home, ".workbuddy", "binaries", "node", "versions")
	if entries, err := os.ReadDir(verRoot); err == nil {
		names := make([]string, 0, len(entries))
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				names = append(names, e.Name())
			}
		}
		sort.Sort(sort.Reverse(sort.StringSlice(names)))
		exe := "bin/node"
		if runtime.GOOS == "windows" {
			exe = "node.exe"
		}
		for _, n := range names {
			cand := filepath.Join(verRoot, n, exe)
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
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
	return ""
}

func candidateWorkBuddyScripts(home string) []string {
	var out []string
	switch runtime.GOOS {
	case "darwin":
		out = append(out,
			"/Applications/WorkBuddy.app/Contents/Resources/app.asar.unpacked/cli/bin/codebuddy",
			filepath.Join(home, "Applications/WorkBuddy.app/Contents/Resources/app.asar.unpacked/cli/bin/codebuddy"),
		)
	case "windows":
		roots := []string{filepath.Join(os.Getenv("LOCALAPPDATA"), "Programs", "WorkBuddy")}
		for _, drv := range []string{"C:", "D:", "E:", "F:"} {
			roots = append(roots, drv+`\workbuddycn`, drv+`\WorkBuddy`, drv+`\Program Files\WorkBuddy`)
		}
		for _, r := range roots {
			verDir := filepath.Join(r, "versions")
			if entries, err := os.ReadDir(verDir); err == nil {
				vers := make([]string, 0, len(entries))
				for _, e := range entries {
					if e.IsDir() {
						vers = append(vers, e.Name())
					}
				}
				sort.Sort(sort.Reverse(sort.StringSlice(vers)))
				for _, v := range vers {
					out = append(out, filepath.Join(verDir, v, "resources", "app.asar.unpacked", "cli", "bin", "codebuddy"))
				}
			}
			out = append(out, filepath.Join(r, "resources", "app.asar.unpacked", "cli", "bin", "codebuddy"))
		}
	}
	return out
}

func hasCodeBuddyCredentials(credMode, isoHome string) bool {
	if os.Getenv("CODEBUDDY_API_KEY") != "" || os.Getenv("CODEBUDDY_AUTH_TOKEN") != "" {
		return true
	}
	home := isoHome
	localAppData := filepath.Join(isoHome, "AppData", "Local")
	if credMode != config.AgentCredentialIsolated {
		home, _ = os.UserHomeDir()
		localAppData = os.Getenv("LOCALAPPDATA")
		if localAppData == "" && home != "" {
			localAppData = filepath.Join(home, "AppData", "Local")
		}
	}
	var authDir string
	switch runtime.GOOS {
	case "windows":
		if localAppData != "" {
			authDir = filepath.Join(localAppData, "CodeBuddyExtension", "Data", "Public", "auth")
		}
	case "darwin":
		if home != "" {
			authDir = filepath.Join(home, "Library", "Application Support", "CodeBuddyExtension", "Data", "Public", "auth")
		}
	default:
		if home != "" {
			authDir = filepath.Join(home, ".local", "share", "CodeBuddyExtension", "Data", "Public", "auth")
		}
	}
	if authDir == "" {
		return false
	}
	entries, err := os.ReadDir(authDir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".info") {
			if info, iErr := e.Info(); iErr == nil && info.Size() > 32 {
				if _, mErr := os.Stat(filepath.Join(authDir, e.Name()+".logout")); os.IsNotExist(mErr) {
					return true
				}
			}
		}
	}
	return false
}
