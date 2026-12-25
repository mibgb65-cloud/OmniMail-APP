import type { ReactNode } from "react";
import { useI18n } from "../../../i18n";
import { BrandLogo } from "../../common/BrandLogo";
import { Icon } from "../../common/Icon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import { Button } from "../../ui/button";
import { ConnectSyncDock } from "../ConnectSyncDock";
import "./setup.css";

export type Step = 1 | 2 | 3;

export function SetupProgress({ step }: { step: Step }) {
  const { t } = useI18n();
  return (
    <ol
      className="ob-progress"
      aria-label={t("onboarding.pageScrollLabel")}
      aria-live="polite"
    >
      {(
        [
          "onboarding.welcome",
          "onboarding.mailStep",
          "onboarding.aiStep",
        ] as const
      ).map((key, index) => (
        <li
          key={key}
          aria-current={step === index + 1 ? "step" : undefined}
          className={index < step ? "is-reached" : undefined}
        >
          {t(key)}
        </li>
      ))}
    </ol>
  );
}

export function SetupIntro({
  title,
  description,
  children,
  showConnections = false,
}: {
  title: string;
  description?: string;
  children: ReactNode;
  showConnections?: boolean;
}) {
  return (
    <section className="ob-intro">
      <BrandLogo size={48} showWordmark={false} />
      <h1 className="onboarding-title">{title}</h1>
      {description && <p className="onboarding-subtitle">{description}</p>}
      {showConnections && <ConnectSyncDock inline />}
      {children}
    </section>
  );
}

export function Features() {
  const { t } = useI18n();
  return (
    <ul className="ob-features">
      {(
        [
          ["inbox", "onboarding.featureInbox", "onboarding.inboxDetail"],
          [
            "calendar",
            "onboarding.featureCalendar",
            "onboarding.calendarDetail",
          ],
          ["sparkle", "onboarding.featureAi", "onboarding.aiDetail"],
        ] as const
      ).map(([icon, title, detail]) => (
        <li key={icon}>
          <Icon name={icon} size={21} />
          <div>
            <strong>{t(title)}</strong>
            <p>{t(detail)}</p>
          </div>
        </li>
      ))}
    </ul>
  );
}

interface SetupPanelProps {
  step: Step;
  title: ReactNode;
  children: ReactNode;
  action: ReactNode;
  secondary?: ReactNode;
  onBack?: () => void;
  busy?: boolean;
}

export function SetupPanel({
  step,
  title,
  children,
  action,
  secondary,
  onBack,
  busy,
}: SetupPanelProps) {
  const { t } = useI18n();
  return (
    <section
      className="ob-panel"
      aria-label={t("onboarding.stepCount", { step })}
    >
      <header>
        <h2>{title}</h2>
        <span>{t("onboarding.stepCount", { step })}</span>
      </header>
      <FadeScroll
        label={t("onboarding.pageScrollLabel")}
        className="ob-panel-body"
        surface="--bg-sheet"
      >
        {children}
      </FadeScroll>
      <footer>
        {secondary}
        <div className="ob-actions">
          {onBack && (
            <Button variant="ghost" disabled={busy} onClick={onBack}>
              {t("onboarding.prevStep")}
            </Button>
          )}
          {action}
        </div>
      </footer>
    </section>
  );
}
