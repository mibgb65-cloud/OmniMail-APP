package main

import (
	"context"
	"os"
	"runtime"
	"strings"
	"time"

	"omnimail/internal/apperr"
	"omnimail/internal/updater"
)

type UpdateCheckResult = updater.UpdateCheckResult
type UpdatePreferencesDTO = updater.UpdatePreferencesDTO
type UpdateDownloadRequest = updater.UpdateDownloadRequest

// GetUpdatePreferences 返回持久化的自动更新检测、渠道与跳过版本配置。
// 用户首次运行未显式指定渠道偏好时，预发布构建（Alpha / Beta）默认跟随 beta 更新流。
func (s *DesktopService) GetUpdatePreferences() UpdatePreferencesDTO {
	prefs := s.ensureStore().readPreferences()
	ch := sanitizeStoredUpdateChannel(prefs.UpdateChannel)
	if ch == "" {
		if rel := normalizedReleaseChannel(); rel == "alpha" || rel == "beta" {
			ch = "beta"
		} else {
			ch = "stable"
		}
	}
	return UpdatePreferencesDTO{
		AutoCheckUpdates:  prefs.AutoCheckUpdates,
		UpdateChannel:     ch,
		SkippedVersion:    prefs.SkippedVersion,
		LastUpdateCheckAt: prefs.LastUpdateCheckAt,
	}
}

// UpdateUpdatePreferences 更新并持久化自动检测开关与更新发布通道偏好。
func (s *DesktopService) UpdateUpdatePreferences(in UpdatePreferencesDTO) (UpdatePreferencesDTO, error) {
	store := s.ensureStore()
	cur := store.readPreferences()
	cur.AutoCheckUpdates = in.AutoCheckUpdates
	cur.UpdateChannel = sanitizeUpdateChannel(in.UpdateChannel)
	if in.SkippedVersion != "" {
		cur.SkippedVersion = updater.NormalizeVersion(in.SkippedVersion)
	}
	saved, err := store.savePreferences(cur)
	if err != nil {
		return UpdatePreferencesDTO{}, err
	}
	return UpdatePreferencesDTO{
		AutoCheckUpdates:  saved.AutoCheckUpdates,
		UpdateChannel:     saved.UpdateChannel,
		SkippedVersion:    saved.SkippedVersion,
		LastUpdateCheckAt: saved.LastUpdateCheckAt,
	}, nil
}

// SkipUpdateVersion 记录用户跳过的指定新版本号（手动传空字符串可清除跳过记录）。
func (s *DesktopService) SkipUpdateVersion(version string) error {
	store := s.ensureStore()
	cur := store.readPreferences()
	trimmed := strings.TrimSpace(version)
	if trimmed == "" {
		cur.SkippedVersion = ""
	} else {
		cur.SkippedVersion = updater.NormalizeVersion(trimmed)
	}
	_, err := store.savePreferences(cur)
	return err
}

// CheckForUpdates 按指定通道（空则使用偏好通道）执行 Release 检测，并如实上报网络或协议错误。
func (s *DesktopService) CheckForUpdates(channel string, manual bool) (UpdateCheckResult, error) {
	store := s.ensureStore()
	prefs := store.readPreferences()
	targetChannel := strings.TrimSpace(channel)
	if targetChannel == "" {
		targetChannel = prefs.UpdateChannel
	}
	targetChannel = sanitizeUpdateChannel(targetChannel)

	res, err := updater.CheckRelease(context.Background(), updater.CheckConfig{
		CurrentVersion: normalizedAppVersion(),
		Channel:        targetChannel,
		Repo:           normalizedReleaseRepo(),
		FeedURL:        strings.TrimSpace(os.Getenv("OMNIMAIL_RELEASE_FEED_URL")),
		Timeout:        10 * time.Second,
	})
	if err != nil {
		return res, apperr.Wrap(apperr.CodeConnFailed, res.ErrorMessage, err)
	}

	nowMs := time.Now().UnixMilli()
	latestPrefs := store.readPreferences()
	latestPrefs.LastUpdateCheckAt = nowMs
	_, _ = store.savePreferences(latestPrefs)

	res.CheckedAtUnix = nowMs
	res.Skipped = res.HasUpdate &&
		latestPrefs.SkippedVersion != "" &&
		strings.EqualFold(res.LatestVersion, latestPrefs.SkippedVersion)
	return res, nil
}

// DownloadUpdate 在受信任 HTTPS 域名白名单下启动后台流式下载与 SHA-256 强校验。
func (s *DesktopService) DownloadUpdate(req UpdateDownloadRequest) error {
	feedOverride := strings.TrimSpace(os.Getenv("OMNIMAIL_RELEASE_FEED_URL"))
	ua := "OmniMail-Desktop/" + normalizedAppVersion()
	if err := s.ensureUpdater().StartDownload(req, feedOverride, ua); err != nil {
		return apperr.Wrap(apperr.CodeInvalidInput, apperr.MessageOf(err, "无法启动更新下载，请稍后重试"), err)
	}
	return nil
}

// CancelUpdateDownload 取消正在进行的更新包下载并清理 .part 临时文件。
func (s *DesktopService) CancelUpdateDownload() error {
	s.ensureUpdater().CancelDownload()
	return nil
}

// InstallDownloadedUpdate 复核安装包 SHA-256，在 Windows 执行 NSIS 静默覆盖，在 macOS/Linux 打开 DMG/DEB 安装包。
func (s *DesktopService) InstallDownloadedUpdate(filePath string, silent bool) error {
	mgr := s.ensureUpdater()
	cleanPath, shaHex, err := mgr.EnsureVerified(filePath)
	if err != nil {
		return apperr.Wrap(apperr.CodeInvalidInput, apperr.MessageOf(err, "安装包校验失败，请重新下载后重试"), err)
	}

	exePath, _ := os.Executable()
	installInfo := updater.DetectLocalInstall(exePath)

	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		mgr.EmitStage(updater.ProgressPayload{Stage: "installing", SHA256: shaHex, FilePath: cleanPath, Percent: 100})
		if err := updater.LaunchInstaller(cleanPath, installInfo, false); err != nil {
			errMsg := "打开安装包失败，请在下载文件夹中手动运行安装"
			mgr.EmitStage(updater.ProgressPayload{Stage: "error", SHA256: shaHex, FilePath: cleanPath, Error: errMsg})
			return apperr.Wrap(apperr.CodeInternal, errMsg, err)
		}
		mgr.EmitStage(updater.ProgressPayload{Stage: "ready", SHA256: shaHex, FilePath: cleanPath, Percent: 100})
		return nil
	}

	if !installInfo.IsInstalled && silent {
		if err := updater.LaunchInstaller(cleanPath, updater.LocalInstallInfo{InstallMode: "CurrentUser"}, false); err != nil {
			_ = updater.RevealInstallerInExplorer(cleanPath)
			return apperr.New(apperr.CodeInternal, "当前为未安装的便携运行环境，已为你打开安装包所在文件夹")
		}
		s.quitGracefully()
		return nil
	}

	mgr.EmitStage(updater.ProgressPayload{Stage: "installing", SHA256: shaHex, FilePath: cleanPath, Percent: 100})
	if err := updater.LaunchInstaller(cleanPath, installInfo, silent); err != nil {
		mgr.EmitStage(updater.ProgressPayload{Stage: "error", SHA256: shaHex, FilePath: cleanPath, Error: "启动更新安装程序失败，请打开文件夹手动安装"})
		return apperr.Wrap(apperr.CodeInternal, "启动更新安装程序失败，请打开文件夹手动安装", err)
	}

	s.quitGracefully()
	return nil
}

// OpenUpdateDownloadDir 在系统资源管理器或 Finder 中定位已下载的更新安装包。
func (s *DesktopService) OpenUpdateDownloadDir(filePath string) error {
	trimmed := strings.TrimSpace(filePath)
	if trimmed != "" {
		cleanPath, err := updater.ValidateInstallerInTempDir(trimmed)
		if err != nil {
			return apperr.Wrap(apperr.CodeInvalidInput, apperr.MessageOf(err, "无法打开更新安装包所在文件夹"), err)
		}
		return updater.RevealInstallerInExplorer(cleanPath)
	}
	return updater.RevealInstallerInExplorer("")
}

func (s *DesktopService) quitGracefully() {
	s.requestQuit()
	app, _ := s.runtimeHandles()
	if app != nil {
		app.Quit()
	}
}
