import type { ProbeStepResult } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";

export function HandshakeStepError({
  step,
  summary,
}: {
  step?: ProbeStepResult;
  summary?: string;
}) {
  const { t, localizeText } = useI18n();
  const tip = step?.suggestion || step?.detail || summary;
  if (!tip) return null;

  return (
    <div className="handshake-step-err">
      <div>{localizeText(tip)}</div>
      {step?.detail && !tip.includes(step.detail) && (
        <div className="handshake-step-detail">
          <strong>{t("onboarding.handshakeDiagnosticDetail")}</strong>{" "}
          {localizeText(step.detail)}
        </div>
      )}
    </div>
  );
}
