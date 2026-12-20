import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { formatSpeedBps } from "../../utils/updateFormat";
import { resolveUpdaterPlatformCopy } from "../../utils/updaterPlatformKeys";
import { Icon } from "../common/Icon";

export function TopBarUpdatePopoverActions({
  latestVer,
  onClose,
}: {
  latestVer: string;
  onClose: () => void;
}) {
  const { workspace, composeStore, updateStore } = useApp();
  const { t } = useI18n();
  const { buildInfo, checkResult, flowState, progress } = updateStore;
  const platformCopy = resolveUpdaterPlatformCopy(
    buildInfo.platform,
    buildInfo.packageType,
    progress?.filePath || checkResult?.assetName,
  );

  const pct = Math.max(0, Math.min(100, progress?.percent ?? 0));
  const speed = formatSpeedBps(progress?.speedBps ?? 0);
  const isDownloading =
    flowState === "downloading" || flowState === "verifying";
  const isReady = flowState === "ready";
  const isInstalling = flowState === "installing";
  const isError = flowState === "error";

  return (
    <>
      {isDownloading || isReady || isInstalling || isError ? (
        <div className="tup-progress-box" data-state={flowState}>
          <div className="tup-progress-top">
            <span className="truncate">
              {flowState === "verifying"
                ? t("updater.popVerifyingStage")
                : isReady
                  ? t(platformCopy.readyStageKey)
                  : isInstalling
                    ? t("updater.popInstallingStage")
                    : isError
                      ? progress?.error || t("updater.chipErrorWide")
                      : t("updater.popDownloadingStage", { percent: pct })}
            </span>
            {speed && flowState === "downloading" && (
              <span className="tup-speed">{speed}</span>
            )}
          </div>
          {(isDownloading || isReady || isInstalling) && (
            <div className="tup-progress-track">
              <div
                className="tup-progress-fill"
                style={{ width: `${isReady || isInstalling ? 100 : pct}%` }}
              />
            </div>
          )}
        </div>
      ) : (
        <div className="tup-silent-tip">
          <Icon name="shield" size={14} />
          <span>
            {platformCopy.popSilentHintKey
              ? t(platformCopy.popSilentHintKey)
              : composeStore.draft
                ? t("updater.popComposeHoldHint")
                : t("updater.popSilentHint")}
          </span>
        </div>
      )}

      <div className="tup-footer">
        <div className="tup-footer-left">
          {!isDownloading && !isReady && !isInstalling && (
            <Button
              variant="ghost"
              size="sm"
              onClick={() => {
                onClose();
                void updateStore.skipVersion(latestVer);
              }}
            >
              {t("updater.popSkipBtn")}
            </Button>
          )}
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              onClose();
              workspace.setOverlay({ type: "update-flow", stage: "available" });
            }}
          >
            {t("updater.popFullNotesBtn")}
          </Button>
        </div>

        <div className="tup-footer-right">
          {isDownloading ? (
            <Button
              variant="secondary"
              size="sm"
              onClick={() => void updateStore.cancelDownload()}
            >
              {t("updater.popCancelDownloadBtn")}
            </Button>
          ) : isReady || isInstalling ? (
            <Button
              size="sm"
              className="tup-btn-ready"
              disabled={isInstalling}
              onClick={() => {
                onClose();
                void updateStore.installReadyUpdate(
                  platformCopy.supportsSilentInstall,
                );
              }}
            >
              <Icon name="checkCircle" size={14} />
              <span>{t(platformCopy.readyBtnKey)}</span>
            </Button>
          ) : (
            <Button
              size="sm"
              onClick={() => {
                onClose();
                void updateStore.startSilentUpdate(true);
              }}
            >
              <Icon name="zap" size={14} />
              <span>
                {isError
                  ? t("updater.popRetryDownloadBtn")
                  : t("updater.popSilentUpdateBtn")}
              </span>
            </Button>
          )}
        </div>
      </div>
    </>
  );
}
