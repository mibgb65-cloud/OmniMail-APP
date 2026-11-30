import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { formatVersionTag } from "../../utils/updateFormat";
import { BrandLogo } from "../common/BrandLogo";
import { Checkbox } from "../common/Checkbox";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import {
  WindowControls,
  handleDragRegionDoubleClick,
} from "../shell/WindowControls";
import { OnboardingHero } from "./OnboardingHero";
import { OnboardingInitCard } from "./OnboardingInitCard";

export function OnboardingScreen() {
  const { workspace, desktopBridge, toastStore, updateStore } = useApp();
  const { t } = useI18n();
  const [agreedLegal, setAgreedLegal] = useState(false);
  const [legalAttention, setLegalAttention] = useState(false);
  const attentionTimerRef = useRef<number | null>(null);

  useEffect(
    () => () => {
      if (attentionTimerRef.current !== null)
        window.clearTimeout(attentionTimerRef.current);
    },
    [],
  );

  const dataDir = desktopBridge.storage.dataDir;
  const curVersion = formatVersionTag(updateStore.buildInfo.version);
  const isLight = workspace.settings.theme === "light";
  const openDoc = (doc: "terms" | "privacy") =>
    workspace.setOverlay({ type: "legal-doc", doc });

  const commitAndRun = async (nextAction: () => void) => {
    try {
      await desktopBridge.completeInitialSetup(dataDir);
      nextAction();
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t("onboarding.saveDataDirFailed"),
        detail:
          err instanceof Error
            ? err.message
            : t("onboarding.checkDirPermFallback"),
      });
    }
  };

  const handleDirectEnter = () => {
    if (!agreedLegal) {
      setLegalAttention(false);
      window.requestAnimationFrame(() => setLegalAttention(true));
      if (attentionTimerRef.current !== null)
        window.clearTimeout(attentionTimerRef.current);
      attentionTimerRef.current = window.setTimeout(
        () => setLegalAttention(false),
        260,
      );
      toastStore.pushToast({
        tone: "warning",
        title: t("onboarding.agreeLegalRequiredToast"),
      });
      return;
    }
    void commitAndRun(() => workspace.setScreen("mail"));
  };

  return (
    <FadeScroll
      className="onboarding-page"
      surface="--bg-canvas"
      label={t("onboarding.pageScrollLabel")}
    >
      <div
        className="row-between window-drag-region"
        onDoubleClick={handleDragRegionDoubleClick}
      >
        <div className="row" style={{ gap: 10 }}>
          <BrandLogo size={32} showWordmark={false} />
          <div>
            <div className="onboarding-brand-name">OmniMail</div>
            <div className="text-xs text-muted">
              {t("onboarding.brandTagline")}
            </div>
          </div>
        </div>
        <div className="row">
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={workspace.toggleTheme}
          >
            <Icon name={isLight ? "moon" : "sun"} size={14} />
            {isLight
              ? t("onboarding.switchToDark")
              : t("onboarding.switchToLight")}
          </button>
          <button
            type="button"
            className="btn btn-ghost btn-sm"
            onClick={handleDirectEnter}
          >
            {t("onboarding.saveAndEnter")}
          </button>
          <WindowControls />
        </div>
      </div>

      <div className="onboarding-grid">
        <OnboardingHero />

        <div className="onboarding-card">
          <div>
            <h2 className="onboarding-card-heading">
              {t("onboarding.setupHeading")}
            </h2>
            <p className="text-muted onboarding-card-desc">
              {t("onboarding.setupDesc")}
            </p>
          </div>

          <OnboardingInitCard dataDir={dataDir} />

          <div
            className={`settings-card onboarding-legal-box${legalAttention ? " is-attention onboarding-legal-attention" : ""}`}
            style={{ padding: "10px 12px" }}
          >
            <Checkbox
              checked={agreedLegal}
              onChange={(next) => {
                setAgreedLegal(next);
                if (next) setLegalAttention(false);
              }}
              ariaLabel={t("onboarding.agreeLegalAria")}
            >
              {t("onboarding.readAndAgreePrefix")}
              <button
                type="button"
                className="onboarding-legal-link"
                onClick={() => openDoc("terms")}
              >
                {t("onboarding.termsLink")}
              </button>
              {t("onboarding.legalAndConj")}
              <button
                type="button"
                className="onboarding-legal-link"
                onClick={() => openDoc("privacy")}
              >
                {t("onboarding.privacyLink")}
              </button>
            </Checkbox>
          </div>

          <button
            type="button"
            className="btn btn-primary"
            style={{ height: 42, fontSize: 14 }}
            disabled={!agreedLegal}
            onClick={() =>
              void commitAndRun(() =>
                workspace.setOverlay({ type: "add-account" }),
              )
            }
          >
            <Icon name="plus" size={16} />
            {t("onboarding.addFirstMailboxBtn")}
          </button>

          <div className="row-between onboarding-card-footer">
            <button
              type="button"
              className="btn btn-ghost btn-sm"
              disabled={!agreedLegal}
              onClick={() =>
                void commitAndRun(() =>
                  workspace.setOverlay({ type: "manual-imap" }),
                )
              }
            >
              {t("onboarding.manualImapDirectBtn")}
            </button>
            <span className="text-xs text-muted onboarding-version-badge">
              {t("onboarding.versionEncryptedBadge", { version: curVersion })}
            </span>
          </div>
        </div>
      </div>

      <div className="text-xs text-muted" style={{ textAlign: "center" }}>
        {t("onboarding.bottomFootnote")}
      </div>
    </FadeScroll>
  );
}
