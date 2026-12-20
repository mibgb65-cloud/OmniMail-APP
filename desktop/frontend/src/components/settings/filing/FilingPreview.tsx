import type { Example } from "../../../../bindings/omnimail/internal/mailfolders/models";
import { useI18n } from "../../../i18n";
import { Icon } from "../../common/Icon";

export function FilingPreview({ examples }: { examples: Example[] }) {
  const { t } = useI18n();
  return (
    <div className="filing-preview">
      <p>{t("mailWorkflow.previewHint")}</p>
      {!examples.length && <span>{t("mailWorkflow.noMatch")}</span>}
      {examples.map((example, index) => (
        <div className="filing-match" key={index}>
          <span className="truncate" title={example.subject}>
            {example.subject || t("common.noSubject")}
          </span>
          <Icon name="arrowRight" size={14} />
          <strong title={example.path}>{example.path}</strong>
          <p>
            {t(
              example.folder === "sent"
                ? "mailWorkflow.outgoing"
                : "mailWorkflow.incoming",
            )}{" "}
            ·{" "}
            {t(
              example.reason === "subject"
                ? "mailWorkflow.matchedSubject"
                : "mailWorkflow.matchedBody",
            )}
          </p>
        </div>
      ))}
    </div>
  );
}
