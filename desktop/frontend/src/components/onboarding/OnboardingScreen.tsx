import { Activity, useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import {
  Features,
  OnboardingTopBar,
  SetupIntro,
  SetupPanel,
  SetupProgress,
  SetupStage,
  SetupStepLayer,
  type Step,
} from "./setup/SetupLayout";
import { useStepTransition } from "./setup/useStepTransition";
import { MailStep } from "./setup/MailStep";
import { ImportStep } from "./setup/ImportStep";
import { AiStep } from "./setup/AiStep";
import { useManualImapController } from "./useManualImapController";
import { Button } from "../ui/button";
import { OnboardingAppearancePicker } from "./OnboardingAppearancePicker";
import { OnboardingLegalCheckbox } from "./OnboardingLegalCheckbox";

export function OnboardingScreen() {
  const { workspace, desktopBridge, toastStore } = useApp();
  const { t } = useI18n();
  const { step, direction, maxReached, goToStep, phaseFor } =
    useStepTransition(1);
  const manual = useManualImapController();
  const finish = () => workspace.setScreen("mail");
  const [agreedLegal, setAgreedLegal] = useState(false);
  const [legalError, setLegalError] = useState(false);
  const [legalShaking, setLegalShaking] = useState(false);
  const [submitting, setSubmitting] = useState(false);
  const legalRowRef = useRef<HTMLDivElement>(null);
  const shakeTimerRef = useRef<number | null>(null);

  useEffect(() => () => clearTimeout(shakeTimerRef.current ?? undefined), []);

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
    clearTimeout(shakeTimerRef.current ?? undefined);
    shakeTimerRef.current = window.setTimeout(
      () => setLegalShaking(false),
      280,
    );
  };

  const requireLegalAndCommit = async (nextAction: () => void) => {
    if (submitting) return;
    if (!agreedLegal) return nudgeLegalConsent();
    setSubmitting(true);
    try {
      if (!desktopBridge.storage.initialized)
        await desktopBridge.completeInitialSetup(dataDir);
      nextAction();
    } catch (err) {
      const detail =
        err instanceof Error
          ? err.message
          : t("onboarding.checkDirPermFallback");
      toastStore.pushToast({
        tone: "danger",
        title: t("onboarding.saveDataDirFailed"),
        detail,
      });
    } finally {
      setSubmitting(false);
    }
  };

  const handleProgressSelect = (target: Step) => {
    if (target === step) return;
    const jump = () => goToStep(target);
    if (step === 1 && target > 1) void requireLegalAndCommit(jump);
    else jump();
  };

  const [step1Phase, step2Phase, step3Phase, step4Phase] = [
    phaseFor(1),
    phaseFor(2),
    phaseFor(3),
    phaseFor(4),
  ];

  return (
    <div className="onboarding-page" data-step={step}>
      <div className="onboarding-mist" aria-hidden="true" />
      <OnboardingTopBar />
      <SetupProgress
        step={step}
        maxReached={maxReached}
        disabled={submitting}
        onSelectStep={handleProgressSelect}
      />
      <SetupStage step={step} direction={direction}>
        {step1Phase && (
          <SetupStepLayer phase={step1Phase} direction={direction}>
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
                  onClick={() => void requireLegalAndCommit(() => goToStep(2))}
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
                <OnboardingLegalCheckbox
                  checked={agreedLegal}
                  onChange={(next) =>
                    next ? markLegalAgreed() : setAgreedLegal(false)
                  }
                  onOpenDoc={openDoc}
                />
                {legalError && (
                  <div className="onboarding-legal-error" role="alert">
                    <Icon name="alertCircle" size={14} />
                    <span>{t("onboarding.agreeLegalRequiredToast")}</span>
                  </div>
                )}
              </div>
            </SetupPanel>
          </SetupStepLayer>
        )}
        {step2Phase && (
          <SetupStepLayer phase={step2Phase} direction={direction}>
            <MailStep
              manual={manual}
              exiting={step2Phase === "exiting"}
              onBack={() => goToStep(1)}
              onNext={() => goToStep(3)}
            />
          </SetupStepLayer>
        )}
        {maxReached >= 3 && (
          <Activity mode={step3Phase ? "visible" : "hidden"}>
            <SetupStepLayer phase={step3Phase ?? "idle"} direction={direction}>
              <ImportStep
                onBack={() => goToStep(2)}
                onNext={() => goToStep(4)}
              />
            </SetupStepLayer>
          </Activity>
        )}
        {maxReached >= 4 && (
          <Activity mode={step4Phase ? "visible" : "hidden"}>
            <SetupStepLayer phase={step4Phase ?? "idle"} direction={direction}>
              <AiStep
                key={workspace.activeProfileId}
                onBack={() => goToStep(3)}
                onFinish={finish}
              />
            </SetupStepLayer>
          </Activity>
        )}
      </SetupStage>
    </div>
  );
}
