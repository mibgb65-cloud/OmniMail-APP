import { Badge } from "../ui/badge";
import { Button } from "../ui/button";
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
  const channelVariant =
    ch === "alpha" ? "alpha" : ch === "beta" ? "warning" : "accent";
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

  const statusVariant = isReady
    ? "success"
    : isDownloading || hasAvail
      ? "accent"
      : "default";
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
      <div className="settings-row">
        <div className="row settings-copy about-identity">
          <BrandLogo size={32} showWordmark={false} />
          <div style={{ minWidth: 0 }}>
            <div className="settings-item-title">
              <span className="about-product-title">OmniMail Desktop</span>
              <Badge variant={channelVariant}>{channelBadgeLabel}</Badge>
              <Badge variant={statusVariant}>{statusPillLabel}</Badge>
            </div>
            <div className="text-xs text-muted" style={{ marginTop: 3 }}>
              {t("settings.aboutVersionRow", { version: curVer, builtAt })}
            </div>
            <div className="text-xs text-muted" style={{ marginTop: 2 }}>
              {lastCheckLine}
            </div>
          </div>
        </div>
        <Button
          variant="secondary"
          size="sm"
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
        </Button>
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
          <div className="settings-actions">
            <Button
              variant="secondary"
              size="sm"
              onClick={() =>
                workspace.setOverlay({
                  type: "update-flow",
                  stage: "available",
                })
              }
            >
              {t("updater.aboutViewChangelogBtn")}
            </Button>
            {isDownloading ? (
              <Button
                variant="secondary"
                size="sm"
                onClick={() => void updateStore.cancelDownload()}
              >
                {t("updater.popCancelDownloadBtn")}
              </Button>
            ) : isReady ? (
              <Button
                size="sm"
                className="tup-btn-ready"
                disabled={flowState === "installing"}
                onClick={() =>
                  void updateStore.installReadyUpdate(
                    platformCopy.supportsSilentInstall,
                  )
                }
              >
                {t(platformCopy.readyBtnKey)}
              </Button>
            ) : (
              <Button
                size="sm"
                onClick={() => void updateStore.startSilentUpdate(true)}
              >
                {t("updater.popSilentUpdateBtn")}
              </Button>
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
