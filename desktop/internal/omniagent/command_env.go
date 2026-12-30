package omniagent

import (
	"os"
	"runtime"
	"strings"
)

var commandEnvDefaults = []string{
	"PAGER=cat",
	"GIT_PAGER=cat",
	"GIT_TERMINAL_PROMPT=0",
	"NO_COLOR=1",
	"PYTHONUNBUFFERED=1",
	"PYTHONUTF8=1",
	"PYTHONIOENCODING=utf-8",
}

func commandEnv(inherited []string) []string {
	env := append([]string(nil), inherited...)
	seen := make(map[string]bool, len(env)+len(commandEnvDefaults)+1)
	for _, item := range env {
		if key, _, ok := strings.Cut(item, "="); ok {
			seen[envKey(key)] = true
		}
	}
	defaults := append([]string(nil), commandEnvDefaults...)
	if runtime.GOOS != "windows" {
		defaults = append(defaults, "TERM=dumb")
	}
	for _, item := range defaults {
		key, _, _ := strings.Cut(item, "=")
		if !seen[envKey(key)] {
			env = append(env, item)
			seen[envKey(key)] = true
		}
	}
	return env
}

func envKey(key string) string {
	if runtime.GOOS == "windows" {
		return strings.ToUpper(key)
	}
	return key
}

func shellCommandEnv() []string {
	return commandEnv(os.Environ())
}
