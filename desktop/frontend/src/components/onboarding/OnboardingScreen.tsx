import { Activity, useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Checkbox } from "../common/Checkbox";
import { Icon } from "../common/Icon";
import {
  Features,
  SetupIntro,
  SetupPanel,
  SetupProgress,
  type Step,
} from "./setup/SetupLayout";
import { MailStep } from "./setup/MailStep";
import { AiStep } from "./setup/AiStep";
import { useManualImapController } from "./useManualImapController";
import {
  WindowControls,
  handleDragRegionDoubleClick,
} from "../shell/WindowControls";
import { Button } from "../ui/button";
import { OnboardingAppearancePicker } from "./OnboardingAppearancePicker";

export function OnboardingScreen() {
  const { workspace, desktopBridge, toastStore } = useApp();
  const { t } = useI18n();
  const [step, setStep] = useState<Step>(1);
  const [visitedAi, setVisitedAi] = useState(false);
  const manual = useManualImapController();
  const finish = () => workspace.setScreen("mail");
  const showAi = () => {
    setVisitedAi(true);
    setStep(3);
  };
  const [agreedLegal, setAgreedLegal] = useState(false);
  const [legalError, setLegalError] = useState(false);
  const [legalShaking, setLegalShaking] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const legalRowRef = useRef<HTMLDivElement>(null);
  const shakeTimerRef = useRef<number | null>(null);

  useEffect(() => {
    return () => {
      if (shakeTimerRef.current !== null) clearTimeout(shakeTimerRef.current);
    };
  }, []);

  const dataDir = desktopBridge.storage.dataDir;
  const markLegalAgreed = () => {
    setAgreedLegal(true);
    setLegalError(false);
    setLegalShaking(false);
  };
  const openDoc = (doc: "terms" | "privacy") =>
    workspace.setOverlay({
      type: "legal-doc",
      doc,
      onAgree: agreedLegal ? undefined : markLegalAgreed,
    });

  const nudgeLegalConsent = () => {
    setLegalError(true);
    setLegalShaking(false);
    window.requestAnimationFrame(() => {
      setLegalShaking(true);
      legalRowRef.current
        ?.querySelector<HTMLElement>('[role="checkbox"]')
        ?.focus();
    });
    if (shakeTimerRef.current !== null)
      window.clearTimeout(shakeTimerRef.current);
    shakeTimerRef.current = window.setTimeout(
      () => setLegalShaking(false),
      280,
    );
  };

  const requireLegalAndCommit = async (nextAction: () => void) => {
    if (submitting) return;
    if (!agreedLegal) {
      nudgeLegalConsent();
      return;
    }
    setSubmitting(true);
    try {
      if (!desktopBridge.storage.initialized)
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
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <div className="onboarding-page">
      <header
        className="onboarding-topbar window-drag-region"
        onDoubleClick={handleDragRegionDoubleClick}
      >
        <div className="onboarding-topbar-spacer" />
        <WindowControls />
      </header>

      <SetupProgress step={step} />
      <main className="onboarding-stage">
        {step === 1 && (
          <>
            <SetupIntro title={t("onboarding.setupHeading")}>
              <Features />
            </SetupIntro>
            <SetupPanel
              step={1}
              title={t("onboarding.prefsTitle")}
              secondary={
                <Button
                  variant="ghost"
                  disabled={submitting}
                  onClick={() => void requireLegalAndCommit(finish)}
                >
                  {t("onboarding.skipForNowBtn")}
                </Button>
              }
              action={
                <Button
                  disabled={submitting}
                  onClick={() => void requireLegalAndCommit(() => setStep(2))}
                >
                  {t("onboarding.nextStep")}
                  <Icon name="arrowRight" size={15} />
                </Button>
              }
            >
              <OnboardingAppearancePicker />
              <div
                ref={legalRowRef}
                className={`onboarding-legal-row${legalError ? " is-error" : ""}${legalShaking ? " is-shaking" : ""}`}
              >
                <Checkbox
                  checked={agreedLegal}
                  onChange={(next) =>
                    next ? markLegalAgreed() : setAgreedLegal(false)
                  }
                  ariaLabel={t("onboarding.agreeLegalAria")}
                >
                  <span className="onboarding-legal-text">
                    {t("onboarding.readAndAgreePrefix")}
                    <Button
                      variant="plain"
                      className="onboarding-legal-link"
                      onClick={() => openDoc("terms")}
                    >
                      {t("onboarding.termsLink")}
                    </Button>
                    {t("onboarding.legalAndConj")}
                    <Button
                      variant="plain"
                      className="onboarding-legal-link"
                      onClick={() => openDoc("privacy")}
                    >
                      {t("onboarding.privacyLink")}
                    </Button>
                  </span>
                </Checkbox>
                {legalError && (
                  <div className="onboarding-legal-error" role="alert">
                    <Icon name="alertCircle" size={14} />
                    <span>{t("onboarding.agreeLegalRequiredToast")}</span>
                  </div>
                )}
              </div>
            </SetupPanel>
          </>
        )}
        {step === 2 && (
          <MailStep manual={manual} onBack={() => setStep(1)} onNext={showAi} />
        )}
        {visitedAi && (
          <Activity mode={step === 3 ? "visible" : "hidden"}>
            <AiStep
              key={workspace.activeProfileId}
              onBack={() => setStep(2)}
              onFinish={finish}
            />
          </Activity>
        )}
      </main>
    </div>
  );
}
