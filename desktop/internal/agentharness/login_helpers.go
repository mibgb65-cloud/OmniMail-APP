package agentharness

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"

	"omnimail/internal/config"
)

type asyncLoginHandle struct {
	id     string
	cancel context.CancelFunc
	done   chan error
	once   sync.Once
	err    error
}

func newAsyncLoginHandle(parent context.Context, run func(ctx context.Context) error) LoginHandle {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	ctx, cancel := context.WithCancel(parent)
	h := &asyncLoginHandle{
		id:     "aglogin-" + hex.EncodeToString(b),
		cancel: cancel,
		done:   make(chan error, 1),
	}
	go func() {
		h.done <- run(ctx)
	}()
	return h
}

func (h *asyncLoginHandle) ID() string { return h.id }

func (h *asyncLoginHandle) Wait() error {
	h.once.Do(func() {
		h.err = <-h.done
	})
	return h.err
}

func (h *asyncLoginHandle) Cancel() {
	h.cancel()
}

func resolveIsolatedHomeDir(profileDir, engine string) (string, error) {
	home := filepath.Join(profileDir, "agent-homes", engine)
	if err := os.MkdirAll(home, 0o700); err != nil {
		return "", err
	}
	return home, nil
}

func buildEngineEnv(credMode, profileDir, engine string) ([]string, string, error) {
	if credMode != config.AgentCredentialIsolated {
		return BuildSanitizedEnv(), "", nil
	}
	isoHome, err := resolveIsolatedHomeDir(profileDir, engine)
	if err != nil {
		return nil, "", err
	}
	xdgCfg := filepath.Join(isoHome, ".config")
	_ = os.MkdirAll(xdgCfg, 0o700)
	base := []string{}
	if pathVal, hasPath := os.LookupEnv("PATH"); hasPath || runtime.GOOS != "windows" {
		resolvedPath := buildChildEnvPath(runtime.GOOS, pathVal, resolveRealUserHomeDir())
		if resolvedPath != "" || hasPath {
			base = append(base, "PATH="+resolvedPath)
		}
	}
	for _, key := range []string{
		"USER", "LOGNAME", "USERNAME", "SystemRoot", "WINDIR",
		"PROGRAMDATA", "TEMP", "TMP", "TMPDIR", "LANG", "LC_ALL",
		"DBUS_SESSION_BUS_ADDRESS", "SSL_CERT_FILE", "SSL_CERT_DIR", "HTTPS_PROXY", "HTTP_PROXY",
		"GO_AGENTHARNESS_MOCK_MODE", "MOCK_CODEX_SLOW", "MOCK_CBC_UNAUTH", "MOCK_CBC_HANG_AUTH", "MOCK_STREAM_PERM_REQ",
	} {
		if v, ok := os.LookupEnv(key); ok {
			base = append(base, key+"="+v)
		}
	}
	noProxy := strings.TrimSpace(os.Getenv("NO_PROXY"))
	if noProxy == "" {
		noProxy = "127.0.0.1,localhost,::1"
	} else if !strings.Contains(noProxy, "127.0.0.1") {
		noProxy = noProxy + ",127.0.0.1,localhost,::1"
	}
	base = append(base,
		"NO_PROXY="+noProxy,
		"no_proxy="+noProxy,
		"HOME="+isoHome,
		"USERPROFILE="+isoHome,
		"XDG_CONFIG_HOME="+xdgCfg,
		"CODEX_HOME="+isoHome,
		"CLAUDE_CONFIG_DIR="+filepath.Join(isoHome, ".claude"),
		"CODEBUDDY_CONFIG_DIR="+filepath.Join(isoHome, ".codebuddy"),
		"WORKBUDDY_CONFIG_DIR="+filepath.Join(isoHome, ".workbuddy"),
		"LOCALAPPDATA="+filepath.Join(isoHome, "AppData", "Local"),
	)
	return base, isoHome, nil
}

func isValidOpenAILoginURL(raw string) bool {
	if len(raw) > 8192 {
		return false
	}
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.Host != "auth.openai.com" ||
		u.EscapedPath() != "/oauth/authorize" || u.User != nil || u.Fragment != "" {
		return false
	}
	q, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(q["state"]) != 1 || q.Get("state") == "" ||
		len(q["code_challenge"]) != 1 || q.Get("code_challenge") == "" ||
		len(q["client_id"]) != 1 || q.Get("client_id") == "" ||
		q.Get("response_type") != "code" || q.Get("code_challenge_method") != "S256" {
		return false
	}
	callback, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || callback.Scheme != "http" || callback.User != nil ||
		(callback.Hostname() != "localhost" && callback.Hostname() != "127.0.0.1") {
		return false
	}
	port, err := strconv.Atoi(callback.Port())
	return err == nil && port > 0 && port <= 65535
}

func extractHTTPSURL(text string) string {
	for _, tok := range strings.Fields(text) {
		trimmed := strings.Trim(tok, "()[]<>\"'.,;")
		if strings.HasPrefix(trimmed, "https://") {
			if u, err := url.Parse(trimmed); err == nil && u.Hostname() != "" && u.User == nil {
				return trimmed
			}
		}
	}
	return ""
}

type limitedDiagBuf struct {
	mu  sync.Mutex
	buf []byte
}

func (b *limitedDiagBuf) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if rem := 4096 - len(b.buf); rem > 0 {
		if len(p) <= rem {
			b.buf = append(b.buf, p...)
		} else {
			b.buf = append(b.buf, p[:rem]...)
		}
	}
	return len(p), nil
}

func wrapSubprocessError(err error, stderr *limitedDiagBuf, redactSecrets ...string) error {
	if err == nil {
		return nil
	}
	if stderr != nil {
		stderr.mu.Lock()
		raw := strings.TrimSpace(string(stderr.buf))
		stderr.mu.Unlock()
		for _, secret := range redactSecrets {
			if secret != "" {
				raw = strings.ReplaceAll(raw, secret, "[REDACTED]")
			}
		}
		for _, ln := range strings.Split(raw, "\n") {
			s := strings.TrimSpace(ln)
			if s == "" || strings.Contains(s, "responses_websocket") {
				continue
			}
			if len(s) > 220 {
				s = s[:220] + "…"
			}
			return errors.New(s)
		}
	}
	if errors.Is(err, io.EOF) {
		return errors.New("本地智能体意外退出，请检查登录状态或所选模型是否可用")
	}
	return err
}
