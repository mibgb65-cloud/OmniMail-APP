import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { MailAiAction } from "../../types/mailAi";
import { Icon } from "../common/Icon";
import { mailAiScope } from "./aiPrivacyScope";
import "./ai-consent.css";

export function AiConsentScope({
  action,
  direction,
}: {
  action: MailAiAction["kind"] | "calendar";
  direction?: string;
}) {
  const { lang, t, isEn } = useI18n();
  const {
    workspace: { settings },
  } = useApp();
  const scope = mailAiScope(settings, lang, action, direction);
  const { aiModel, aiProvider } = settings;
  const modelText = !aiModel
    ? aiProvider
    : isEn
      ? `${aiProvider} (${aiModel})`
      : `${aiProvider}（${aiModel}）`;
  return (
    <div className="settings-card ai-consent-scope">
      <div className="row">
        <Icon name="shield" size={16} />
        <strong>{t("ai.consentScopeHeading")}</strong>
      </div>
      <dl>
        <dt>{t("ai.consentIncludedLabel")}</dt>
        <dd>{scope.mailContent}</dd>
        <dt>{t("ai.consentExcludedLabel")}</dt>
        <dd>{scope.notShared}</dd>
        <dt>{t("ai.consentModelLabel")}</dt>
        <dd>{modelText}</dd>
        {action === "calendar" && (
          <>
            <dt>{t("calendar.consentCalendarGuardLabel")}</dt>
            <dd>{t("calendar.consentCalendarGuardValue")}</dd>
          </>
        )}
      </dl>
    </div>
  );
}
