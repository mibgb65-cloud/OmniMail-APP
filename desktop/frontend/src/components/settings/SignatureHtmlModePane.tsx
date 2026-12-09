import { useI18n } from "../../i18n";
import { FadeTextarea } from "../common/scroll-fade/FadeTextarea";

export function SignatureHtmlModePane({
  ariaLabel,
  htmlSource,
  sanitizedPreview,
  onChangeSource,
}: {
  ariaLabel?: string;
  htmlSource: string;
  sanitizedPreview: string;
  onChangeSource: (raw: string) => void;
}) {
  const { t } = useI18n();
  return (
    <div className="sig-html-stack">
      <FadeTextarea
        aria-label={ariaLabel}
        className="textarea sig-html-textarea"
        rows={5}
        value={htmlSource}
        placeholder={t("settings.signatureHtmlPlaceholder")}
        onChange={(e) => onChangeSource(e.target.value)}
      />
      <div className="sig-preview-card">
        <div className="sig-preview-title">
          {t("settings.signaturePreviewLabel")}
        </div>
        {sanitizedPreview ? (
          <div
            className="sig-preview-body"
            dangerouslySetInnerHTML={{ __html: sanitizedPreview }}
          />
        ) : (
          <div className="text-xs text-muted">
            {t("settings.signaturePreviewEmpty")}
          </div>
        )}
      </div>
    </div>
  );
}
