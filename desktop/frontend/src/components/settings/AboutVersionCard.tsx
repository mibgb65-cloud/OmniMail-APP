import { formatUnixTimestamp, useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import {
  formatBuildTimestamp,
  formatSpeedBps,
  formatVersionTag,
  resolveBuildChannel,
} from "../../utils/updateFormat";
import { resolveUpdaterPlatformCopy } from "../../utils/updaterPlatformKeys";
import { BrandLogo } from "../common/BrandLogo";
import { Icon } from "../common/Icon";

export function AboutVersionCard() {
  const { workspace, updateStore } = useApp();
  const { lang, t } = useI18n();
  const { buildInfo, prefs, checkResult, checking, flowState, progress } =
    updateStore;
  const platformCopy = resolveUpdaterPlatformCopy(
    buildInfo.platform,
    buildInfo.packageType,
    progress?.filePath || checkResult?.assetName,
  );

  const curVer = formatVersionTag(buildInfo.version);
  const ch = resolveBuildChannel(buildInfo.channel, buildInfo.version);
  const channelBadgeClass =
    ch === "alpha"
      ? "pill pill-alpha"
      : ch === "beta"
        ? "pill pill-warning"
        : "pill pill-accent";
  const channelBadgeLabel =
    ch === "alpha"
      ? t("settings.aboutAlphaBadge")
      : ch === "beta"
        ? t("settings.aboutBetaBadge")
        : t("settings.aboutStableBadge");
  const latestVer = formatVersionTag(
    progress?.version || checkResult?.latestVersion || buildInfo.version,
  );
  const pct = Math.max(0, Math.min(100, progress?.percent ?? 0));
  const speed = formatSpeedBps(progress?.speedBps ?? 0);
  const speedPart = speed
    ? t("updater.chipDownloadingSpeedPart", { speed })
    : "";
  const formattedBuildTime = formatBuildTimestamp(buildInfo.buildTime);
  const builtAt = formattedBuildTime
    ? t("settings.aboutBuiltAtPart", { time: formattedBuildTime })
    : "";
  const lastCheckLine =
    prefs.lastUpdateCheckAt > 0
      ? t("updater.aboutLastCheckedLabel", {
          time: formatUnixTimestamp(prefs.lastUpdateCheckAt, lang),
        })
      : t("updater.aboutNeverCheckedLabel");

  const hasAvail = Boolean(checkResult?.hasUpdate);
  const isDownloading =
    flowState === "downloading" || flowState === "verifying";
  const isReady = flowState === "ready" || flowState === "installing";
  const isError = flowState === "error";
  const showSubBanner = hasAvail || isDownloading || isReady || isError;

  const statusPillClass = isReady
    ? "pill pill-success"
    : isDownloading || hasAvail
      ? "pill pill-accent"
      : "pill pill-neutral";
  const statusPillLabel = isReady
    ? t(platformCopy.aboutStatusReadyKey)
    : isDownloading
      ? t("updater.aboutStatusDownloading", { percent: pct })
      : hasAvail
        ? t("updater.aboutStatusHasUpdate", { version: latestVer })
        : t("updater.aboutStatusLatest");
  const bannerIcon = isReady
    ? "checkCircle"
    : isError
      ? "alertCircle"
      : "sparkle";
  const bannerText = isReady
    ? t(platformCopy.aboutCardBannerReadyKey, { version: latestVer })
    : flowState === "verifying"
      ? t("updater.aboutCardBannerVerifying")
      : isDownloading
        ? t("updater.aboutCardBannerDownloading", {
            version: latestVer,
            percent: pct,
            speedPart,
          })
        : isError
          ? t("updater.aboutCardBannerError", {
              error:
                progress?.error ||
                updateStore.checkError ||
                t("updater.chipErrorWide"),
            })
          : t("updater.aboutCardBannerAvailable", { version: latestVer });

  return (
    <div className="settings-card about-hero-card">
      <div className="row-between" style={{ gap: 12, alignItems: "center" }}>
        <div className="row" style={{ gap: 12, flex: "1 1 auto", minWidth: 0 }}>
          <BrandLogo size={42} showWordmark={false} />
          <div style={{ minWidth: 0 }}>
            <div className="row" style={{ gap: 8, flexWrap: "wrap" }}>
              <span className="about-product-title">OmniMail Desktop</span>
              <span className={channelBadgeClass}>{channelBadgeLabel}</span>
              <span className={statusPillClass}>{statusPillLabel}</span>
            </div>
            <div className="text-xs text-muted" style={{ marginTop: 3 }}>
              {t("settings.aboutVersionRow", { version: curVer, builtAt })}
            </div>
            <div className="text-xs text-muted" style={{ marginTop: 2 }}>
              {lastCheckLine}
            </div>
          </div>
        </div>
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          style={{ flexShrink: 0 }}
          disabled={checking}
          onClick={() =>
            void updateStore.runCheck({ manual: true, toastOnLatest: true })
          }
        >
          <Icon name="refresh" size={14} />
          <span>
            {checking
              ? t("updater.aboutCheckingBtn")
              : t("updater.aboutCheckNowBtn")}
          </span>
        </button>
      </div>

      {showSubBanner && (
        <div
          className="about-update-subbanner"
          data-tone={isReady ? "ready" : isError ? "error" : "accent"}
        >
          <div className="about-update-subbanner-text">
            <Icon name={bannerIcon} size={15} />
            <span>{bannerText}</span>
          </div>
          <div className="row" style={{ gap: 8, flexShrink: 0 }}>
            <button
              type="button"
              className="btn btn-secondary btn-sm"
              onClick={() =>
                workspace.setOverlay({
                  type: "update-flow",
                  stage: "available",
                })
              }
            >
              {t("updater.aboutViewChangelogBtn")}
            </button>
            {isDownloading ? (
              <button
                type="button"
                className="btn btn-secondary btn-sm"
                onClick={() => void updateStore.cancelDownload()}
              >
                {t("updater.popCancelDownloadBtn")}
              </button>
            ) : isReady ? (
              <button
                type="button"
                className="btn btn-primary btn-sm tup-btn-ready"
                disabled={flowState === "installing"}
                onClick={() =>
                  void updateStore.installReadyUpdate(
                    platformCopy.supportsSilentInstall,
                  )
                }
              >
                {t(platformCopy.readyBtnKey)}
              </button>
            ) : (
              <button
                type="button"
                className="btn btn-primary btn-sm"
                onClick={() => void updateStore.startSilentUpdate(true)}
              >
                {t("updater.popSilentUpdateBtn")}
              </button>
            )}
          </div>
        </div>
      )}

      <div className="settings-row">
        <span className="text-xs text-muted">{t("settings.aboutSummary")}</span>
      </div>
    </div>
  );
}
