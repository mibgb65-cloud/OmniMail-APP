import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { mailAiScope } from "../ai/aiPrivacyScope";
import { Icon } from "../common/Icon";
import { ModalShell } from "../common/ModalShell";
import { PortalModalLayer } from "../common/PortalModalLayer";

export function CalendarExtractionConsent({
  open = true,
  onClose,
  onConfirm,
}: {
  open?: boolean;
  onClose: () => void;
  onConfirm: () => void;
}) {
  const { lang, isEn, t } = useI18n();
  const { workspace } = useApp();
  const scope = mailAiScope(
    workspace.settings.aiIncludeSenderAndAttachments,
    lang,
  );
  const modelText = isEn
    ? `${workspace.settings.aiProvider} (${workspace.settings.aiModel})`
    : `${workspace.settings.aiProvider}（${workspace.settings.aiModel}）`;

  return (
    <PortalModalLayer value={open ? true : null} onClose={onClose}>
      {() => (
        <ModalShell
          heading={t("calendar.extract")}
          subtitle={t("calendar.consentSub")}
          badge={
            <span className="pill pill-ai">
              <Icon name="sparkle" size={11} />
              <span>{t("calendar.aiSource")}</span>
            </span>
          }
          maxWidth={510}
          onClose={onClose}
          footer={
            <>
              <button
                type="button"
                className="btn btn-ghost"
                onClick={() => {
                  onClose();
                  workspace.setOverlay({ type: "settings", tab: "ai" });
                }}
              >
                {t("ai.consentGoSettings")}
              </button>
              <div className="row">
                <button
                  type="button"
                  className="btn btn-secondary"
                  onClick={onClose}
                >
                  {t("common.cancel")}
                </button>
                <button
                  type="button"
                  className="btn btn-primary"
                  onClick={onConfirm}
                >
                  <Icon name="sparkle" size={14} />
                  <span>{t("calendar.consentContinue")}</span>
                </button>
              </div>
            </>
          }
        >
          <div className="settings-card cal-consent-scope-card">
            <div className="row cal-consent-scope-head">
              <Icon name="shield" size={16} />
              <span>{t("ai.consentScopeHeading")}</span>
            </div>
            <ul className="cal-consent-scope-list">
              <li>
                <strong>{t("ai.consentIncludedLabel")}</strong>
                {scope.mailContent}
              </li>
              <li>
                <strong>{t("ai.consentExcludedLabel")}</strong>
                {scope.notShared}
              </li>
              <li>
                <strong>{t("ai.consentModelLabel")}</strong>
                {modelText}
              </li>
              <li>
                <strong>{t("calendar.consentCalendarGuardLabel")}</strong>
                {t("calendar.consentCalendarGuardValue")}
              </li>
            </ul>
          </div>
          <p className="cal-consent-body">{t("calendar.consent")}</p>
        </ModalShell>
      )}
    </PortalModalLayer>
  );
}
