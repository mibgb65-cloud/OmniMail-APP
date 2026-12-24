import { DialogFooter } from "../ui/dialog";
import { Button } from "../ui/button";
import type { ReactNode } from "react";
import { useI18n } from "../../i18n";
import type { ProviderId } from "../../types/account";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { ProviderIcon } from "../common/ProviderIcon";
import { Tooltip } from "../common/Tooltip";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import {
  resolveAccountName,
  resolveSecretLabelKey,
} from "./providerConnectHelpers";

export { resolveAccountName, resolveSecretLabelKey };

export function ProviderConnectInfoBanner({
  title,
  description,
}: {
  title?: string;
  description?: string;
}) {
  const { t } = useI18n();

  return (
    <div className="pcm-info-banner">
      <span className="pcm-info-icon" aria-hidden="true">
        <Icon name="info" size={16} />
      </span>
      <div style={{ minWidth: 0 }}>
        <div className="pcm-info-title">
          {title ?? t("onboarding.infoBannerTitle")}
        </div>
        <div className="pcm-info-desc">
          {description ?? t("onboarding.infoBannerDesc")}
        </div>
      </div>
    </div>
  );
}

export function ProviderConnectShell({
  heading,
  provider,
  domainHint,
  methodLabel,
  guide,
  subtitle,
  onClose,
  onBack,
  backDisabled = false,
  footerNote,
  primaryAction,
  children,
}: {
  heading: string;
  provider: ProviderId;
  domainHint: string;
  methodLabel?: string;
  guide: ReactNode;
  subtitle?: string;
  onClose: () => void;
  onBack: () => void;
  backDisabled?: boolean;
  footerNote?: string;
  primaryAction: ReactNode;
  children: ReactNode;
}) {
  const { t } = useI18n();

  return (
    <ModalShell
      maxWidth={980}
      noPadding
      backdropClassName="pcm-backdrop"
      ariaLabel={heading}
      cardClassName="pcm-modal-card"
      onClose={onClose}
    >
      <div className="pcm-layout">
        <Button
          variant="ghost"
          className="pcm-back"
          disabled={backDisabled}
          aria-label={t("onboarding.backToSourceBtn")}
          onClick={onBack}
        >
          <Icon name="arrowLeft" size={16} />
          <span>{t("onboarding.backToSourceBtn")}</span>
        </Button>
        <header className="pcm-header">
          <ProviderIcon provider={provider} size={40} />
          <div className="pcm-identity">
            <h2 className="pcm-title">{heading}</h2>
            <div className="pcm-method">
              <span>{domainHint}</span>
              <span>{methodLabel ?? t("onboarding.summaryTlsPill")}</span>
            </div>
          </div>
          <Tooltip label={t("common.closeModal")} shortcut="Esc">
            <Button
              variant="icon"
              onClick={onClose}
              aria-label={t("common.closeModal")}
            >
              <Icon name="x" size={16} />
            </Button>
          </Tooltip>
        </header>
        <FadeScroll
          className="pcm-body"
          label={t("common.modalBodyNamed", { heading })}
        >
          <div className="pcm-columns">
            {guide}
            <div className="pcm-fields">
              {subtitle && <p className="pcm-subtitle">{subtitle}</p>}
              {children}
            </div>
          </div>
        </FadeScroll>
        <DialogFooter className="pcm-actions">
          {footerNote && (
            <span className="pcm-footer-note">
              <Icon name="info" size={15} />
              {footerNote}
            </span>
          )}
          {primaryAction}
        </DialogFooter>
      </div>
    </ModalShell>
  );
}
