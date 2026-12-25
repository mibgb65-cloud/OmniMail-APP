package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"omnimail/internal/apperr"
)

func (m *Manager) runDownload(
	ctx context.Context,
	seq uint64,
	req UpdateDownloadRequest,
	feedOverride string,
	userAgent string,
	baseClient *http.Client,
) {
	finalPath := filepath.Join(UpdatesTempDir(), req.AssetName)
	partPath := finalPath + ".part"
	_ = os.Remove(partPath)

	failOrCancel := func(err error) {
		_ = os.Remove(partPath)
		if errors.Is(err, context.Canceled) || ctx.Err() != nil {
			m.EmitStage(ProgressPayload{Stage: "cancelled", Version: req.Version})
			return
		}
		m.emitForSeq(seq, ProgressPayload{Stage: "error", Version: req.Version, Error: apperr.MessageOf(err, "下载更新安装包失败，请稍后重试")})
	}

	expectedSHA, err := m.fetchExpectedSHA256(ctx, req.SumsURL, req.AssetName, feedOverride, userAgent, baseClient)
	if err != nil {
		failOrCancel(err)
		return
	}

	if existingSHA, err := ComputeFileSHA256(finalPath); err == nil && strings.EqualFold(existingSHA, expectedSHA) {
		if strings.HasSuffix(strings.ToLower(finalPath), ".appimage") {
			_ = os.Chmod(finalPath, 0o755)
		}
		st, _ := os.Stat(finalPath)
		var sz int64
		if st != nil {
			sz = st.Size()
		}
		m.mu.Lock()
		m.verified[strings.ToLower(finalPath)] = expectedSHA
		m.mu.Unlock()
		m.emitForSeq(seq, ProgressPayload{
			Stage: "ready", Version: req.Version, DownloadedBytes: sz, TotalBytes: sz,
			Percent: 100, SHA256: expectedSHA, FilePath: finalPath, AutoInstall: req.AutoInstall,
		})
		return
	}

	dlClient := m.newSafeClient(baseClient, feedOverride, 0)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.AssetURL, nil)
	if err != nil {
		failOrCancel(apperr.New(apperr.CodeInvalidInput, "无法创建更新下载请求，请稍后重试"))
		return
	}
	if userAgent != "" {
		httpReq.Header.Set("User-Agent", userAgent)
	}
	resp, err := dlClient.Do(httpReq)
	if err != nil {
		failOrCancel(apperr.New(apperr.CodeConnFailed, "下载更新安装包失败，请检查网络后重试"))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		failOrCancel(apperr.New(apperr.CodeConnFailed, fmt.Sprintf("下载更新安装包失败（HTTP %d）", resp.StatusCode)))
		return
	}

	totalBytes := resp.ContentLength
	if totalBytes <= 0 {
		totalBytes = req.AssetSize
	}
	if totalBytes > maxInstallerBytes {
		failOrCancel(apperr.New(apperr.CodeInvalidInput, "更新安装包大小超出限制"))
		return
	}

	outFile, err := os.OpenFile(partPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
	if err != nil {
		failOrCancel(apperr.New(apperr.CodeDiskFull, "创建临时更新文件失败，请检查磁盘空间和权限后重试"))
		return
	}

	hasher := sha256.New()
	writer := io.MultiWriter(outFile, hasher)
	buf := make([]byte, 64<<10)
	var downloaded int64
	startedAt := time.Now()
	lastEmit := time.Time{}

	m.emitForSeq(seq, ProgressPayload{
		Stage: "downloading", Version: req.Version, TotalBytes: totalBytes, AutoInstall: req.AutoInstall,
	})

	for {
		n, rErr := resp.Body.Read(buf)
		if n > 0 {
			downloaded += int64(n)
			if downloaded > maxInstallerBytes {
				_ = outFile.Close()
				failOrCancel(apperr.New(apperr.CodeInvalidInput, "更新安装包大小超出限制"))
				return
			}
			if _, wErr := writer.Write(buf[:n]); wErr != nil {
				_ = outFile.Close()
				failOrCancel(apperr.New(apperr.CodeDiskFull, "写入更新文件失败，请检查磁盘空间和权限后重试"))
				return
			}
			if now := time.Now(); lastEmit.IsZero() || now.Sub(lastEmit) >= 120*time.Millisecond {
				lastEmit = now
				m.emitForSeq(seq, buildDownloadProgress(req, downloaded, totalBytes, startedAt))
			}
		}
		if rErr == io.EOF {
			break
		}
		if rErr != nil {
			_ = outFile.Close()
			failOrCancel(apperr.New(apperr.CodeConnFailed, "更新包下载中断，请检查网络后重试"))
			return
		}
	}

	if err := outFile.Sync(); err != nil {
		_ = outFile.Close()
		failOrCancel(apperr.New(apperr.CodeDiskFull, "写入更新文件失败，请检查磁盘空间和权限后重试"))
		return
	}
	if err := outFile.Close(); err != nil {
		failOrCancel(apperr.New(apperr.CodeDiskFull, "保存更新文件失败，请检查磁盘空间和权限后重试"))
		return
	}

	finalTotal := max(totalBytes, downloaded)
	m.emitForSeq(seq, ProgressPayload{
		Stage: "verifying", Version: req.Version, DownloadedBytes: downloaded,
		TotalBytes: finalTotal, Percent: 100, AutoInstall: req.AutoInstall,
	})

	actualSHA := hex.EncodeToString(hasher.Sum(nil))
	if !strings.EqualFold(actualSHA, expectedSHA) {
		failOrCancel(apperr.New(apperr.CodeInvalidInput, "安装包完整性校验未通过，已自动删除临时文件"))
		return
	}

	_ = os.Remove(finalPath)
	if err := os.Rename(partPath, finalPath); err != nil {
		failOrCancel(apperr.New(apperr.CodeDiskFull, "保存更新安装包失败，请检查磁盘空间和权限后重试"))
		return
	}
	if strings.HasSuffix(strings.ToLower(finalPath), ".appimage") {
		_ = os.Chmod(finalPath, 0o755)
	}

	m.mu.Lock()
	m.verified[strings.ToLower(finalPath)] = actualSHA
	m.mu.Unlock()
	m.emitForSeq(seq, ProgressPayload{
		Stage: "ready", Version: req.Version, DownloadedBytes: downloaded, TotalBytes: finalTotal,
		Percent: 100, SHA256: actualSHA, FilePath: finalPath, AutoInstall: req.AutoInstall,
	})
}
