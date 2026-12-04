import { useState } from "react";
import { useI18n } from "../../i18n";
import type { ProviderCatalogItem } from "../../types/account";
import { Icon } from "../common/Icon";

export function ProviderServerConfigCollapsible({
  meta,
  imapHost,
  imapPort,
  smtpHost,
  smtpPort,
  onImapHostChange,
  onImapPortChange,
  onSmtpHostChange,
  onSmtpPortChange,
}: {
  meta: ProviderCatalogItem;
  imapHost: string;
  imapPort: number;
  smtpHost: string;
  smtpPort: number;
  onImapHostChange: (next: string) => void;
  onImapPortChange: (next: number) => void;
  onSmtpHostChange: (next: string) => void;
  onSmtpPortChange: (next: number) => void;
}) {
  const { t } = useI18n();
  const [open, setOpen] = useState(
    () =>
      imapHost !== meta.defaultImapHost ||
      imapPort !== (meta.defaultImapPort || 993) ||
      smtpHost !== meta.defaultSmtpHost ||
      smtpPort !== (meta.defaultSmtpPort || 465),
  );

  return (
    <div className="pcm-field">
      <label className="pcm-label">{t("onboarding.serverConfigLabel")}</label>
      <button
        type="button"
        className="pcm-server-toggle"
        aria-expanded={open}
        data-open={open ? "true" : "false"}
        onClick={() => setOpen((v) => !v)}
      >
        <span className="truncate">
          {t("onboarding.serverConfigToggle", { provider: meta.name })}
        </span>
        <span className="pcm-server-chevron" aria-hidden="true">
          <Icon name="chevronDown" size={15} />
        </span>
      </button>

      {open && (
        <div className="pcm-server-panel">
          <div className="pcm-field">
            <label className="pcm-label">
              {t("onboarding.imapHostFieldLabel")}
            </label>
            <input
              className="input"
              value={imapHost}
              onChange={(e) => onImapHostChange(e.target.value)}
            />
          </div>
          <div className="pcm-field">
            <label className="pcm-label">{t("onboarding.imapPortLabel")}</label>
            <input
              className="input"
              inputMode="numeric"
              value={String(imapPort)}
              onChange={(e) =>
                onImapPortChange(Number(e.target.value.trim()) || 993)
              }
            />
          </div>
          <div className="pcm-field">
            <label className="pcm-label">
              {t("onboarding.smtpHostFieldLabel")}
            </label>
            <input
              className="input"
              value={smtpHost}
              onChange={(e) => onSmtpHostChange(e.target.value)}
            />
          </div>
          <div className="pcm-field">
            <label className="pcm-label">{t("onboarding.smtpPortLabel")}</label>
            <input
              className="input"
              inputMode="numeric"
              value={String(smtpPort)}
              onChange={(e) =>
                onSmtpPortChange(Number(e.target.value.trim()) || 465)
              }
            />
          </div>
        </div>
      )}
    </div>
  );
}
