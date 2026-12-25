package updater

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/sysproxy"
)

const maxInstallerBytes = 350 << 20 // 350 MB 安全上限

// Manager 管理后台更新下载会话、重定向安全校验、SHA-256 比对及已校验文件白名单。
type Manager struct {
	mu       sync.Mutex
	emit     func(ProgressPayload)
	client   *http.Client
	cancel   context.CancelFunc
	runSeq   uint64
	verified map[string]string
}

func NewManager(emit func(ProgressPayload)) *Manager {
	return &Manager{
		emit:     emit,
		verified: make(map[string]string),
	}
}

func (m *Manager) SetHTTPClient(c *http.Client) {
	m.mu.Lock()
	m.client = c
	m.mu.Unlock()
}

// StartDownload 启动异步流式下载与 SHA-256 强校验（前置校验非法输入时同步返回错误）。
func (m *Manager) StartDownload(req UpdateDownloadRequest, feedOverride string, userAgent string) error {
	assetName, err := SanitizeAssetFileName(req.AssetName)
	if err != nil {
		return err
	}
	if err := ValidateTrustedDownloadURL(req.AssetURL, feedOverride); err != nil {
		return err
	}
	if strings.TrimSpace(req.SumsURL) == "" {
		return apperr.New(apperr.CodeInvalidInput, "缺少完整性校验文件链接，已阻止本次更新")
	}
	if err := ValidateTrustedDownloadURL(req.SumsURL, feedOverride); err != nil {
		return err
	}
	if err := os.MkdirAll(UpdatesTempDir(), 0o700); err != nil {
		return apperr.New(apperr.CodeDiskFull, "无法创建更新缓存文件夹，请检查磁盘权限后重试")
	}

	m.mu.Lock()
	if m.cancel != nil {
		m.cancel()
	}
	m.runSeq++
	seq := m.runSeq
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	baseClient := m.client
	m.mu.Unlock()

	req.AssetName = assetName
	req.Version = NormalizeVersion(req.Version)
	go m.runDownload(ctx, seq, req, feedOverride, userAgent, baseClient)
	return nil
}

// CancelDownload 中止进行中的更新下载并清理临时文件。
func (m *Manager) CancelDownload() {
	m.mu.Lock()
	m.runSeq++
	cancel := m.cancel
	m.cancel = nil
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// EnsureVerified 确认目标安装包路径已在当前会话通过 SHA-256 强校验且未被篡改。
func (m *Manager) EnsureVerified(filePath string) (string, string, error) {
	cleanPath, err := ValidateInstallerInTempDir(filePath)
	if err != nil {
		return "", "", err
	}
	key := strings.ToLower(cleanPath)
	m.mu.Lock()
	expectedHash := m.verified[key]
	m.mu.Unlock()
	if expectedHash == "" {
		return "", "", apperr.New(apperr.CodeInvalidInput, "该安装包尚未完成完整性校验，已阻止运行")
	}
	actualHash, err := ComputeFileSHA256(cleanPath)
	if err != nil {
		return "", "", apperr.New(apperr.CodeInternal, "复核安装包完整性失败，请重新下载")
	}
	if !strings.EqualFold(actualHash, expectedHash) {
		_ = os.Remove(cleanPath)
		return "", "", apperr.New(apperr.CodeInvalidInput, "安装包完整性校验未通过，已被移除")
	}
	return cleanPath, actualHash, nil
}

func (m *Manager) emitForSeq(seq uint64, p ProgressPayload) {
	m.mu.Lock()
	ok := m.runSeq == seq
	fn := m.emit
	m.mu.Unlock()
	if ok && fn != nil {
		fn(p)
	}
}

// EmitStage 主动广播安装阶段状态（如 installing）。
func (m *Manager) EmitStage(p ProgressPayload) {
	m.mu.Lock()
	fn := m.emit
	m.mu.Unlock()
	if fn != nil {
		fn(p)
	}
}

func (m *Manager) newSafeClient(base *http.Client, feedOverride string, timeout time.Duration) *http.Client {
	transport := sysproxy.NewHTTPClient(0).Transport
	if base != nil && base.Transport != nil {
		transport = base.Transport
	}
	return &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return apperr.New(apperr.CodeConnFailed, "更新下载跳转次数过多，请稍后重试")
			}
			return ValidateTrustedDownloadURL(req.URL.String(), feedOverride)
		},
	}
}

func (m *Manager) fetchExpectedSHA256(ctx context.Context, sumsURL, assetName, feedOverride, ua string, base *http.Client) (string, error) {
	client := m.newSafeClient(base, feedOverride, 20*time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, sumsURL, nil)
	if err != nil {
		return "", apperr.New(apperr.CodeInvalidInput, "无法创建校验文件请求，请稍后重试")
	}
	if ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", apperr.New(apperr.CodeConnFailed, "获取完整性校验信息失败，请检查网络后重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", apperr.New(apperr.CodeConnFailed, fmt.Sprintf("获取完整性校验信息失败（HTTP %d）", resp.StatusCode))
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 256<<10))
	if err != nil {
		return "", apperr.New(apperr.CodeConnFailed, "读取完整性校验信息失败，请检查网络后重试")
	}
	sha, err := ParseSHA256Sums(string(raw), assetName)
	if err != nil {
		return "", apperr.New(apperr.CodeInvalidInput, err.Error())
	}
	return sha, nil
}

func buildDownloadProgress(req UpdateDownloadRequest, downloaded, total int64, started time.Time) ProgressPayload {
	elapsedSec := time.Since(started).Seconds()
	var speed int64
	if elapsedSec > 0.05 {
		speed = int64(float64(downloaded) / elapsedSec)
	}
	pct := 0
	if total > 0 {
		pct = min(99, int((downloaded*100)/total))
	}
	return ProgressPayload{
		Stage: "downloading", Version: req.Version, DownloadedBytes: downloaded,
		TotalBytes: total, SpeedBps: speed, Percent: pct, AutoInstall: req.AutoInstall,
	}
}
