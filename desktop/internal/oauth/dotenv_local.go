package oauth

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	localEnvOnce sync.Once
	allowedKeys  = map[string]struct{}{
		"GOOGLE_OAUTH_CLIENT_ID":        {},
		"OMNIMAIL_GOOGLE_CLIENT_ID":     {},
		"GOOGLE_OAUTH_CLIENT_SECRET":    {},
		"OMNIMAIL_GOOGLE_CLIENT_SECRET": {},
		"OUTLOOK_OAUTH_CLIENT_ID":       {},
		"OMNIMAIL_OUTLOOK_CLIENT_ID":    {},
	}
)

// LoadLocalOAuthEnv 在本地开发启动时按需读取已被 Git 忽略的 .env.oauth.local，不覆盖已有环境变量。
func LoadLocalOAuthEnv() {
	localEnvOnce.Do(func() {
		for _, rel := range []string{".env.oauth.local", filepath.Join("..", ".env.oauth.local")} {
			if loadDotenvFile(rel) {
				return
			}
		}
	})
}

func loadDotenvFile(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		eq := strings.IndexByte(line, '=')
		if eq <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:eq])
		if _, ok := allowedKeys[key]; !ok {
			continue
		}
		val := trimOptionalQuotes(strings.TrimSpace(line[eq+1:]))
		if val == "" || strings.TrimSpace(os.Getenv(key)) != "" {
			continue
		}
		_ = os.Setenv(key, val)
	}
	return true
}

func trimOptionalQuotes(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			return s[1 : len(s)-1]
		}
	}
	return s
}
