import { Input } from "../ui/input";
import { Label } from "../ui/label";
import { useI18n } from "../../i18n";

export function OutlookMailboxConfirm({
  formId,
  initialEmail,
  onConfirm,
}: {
  formId: string;
  initialEmail: string;
  onConfirm: (email: string) => void;
}) {
  const { t } = useI18n();
  const inputId = `${formId}-email`;
  const hintId = `${formId}-hint`;
  return (
    <form
      id={formId}
      className="pcm-field"
      onSubmit={(event) => {
        event.preventDefault();
        const email = new FormData(event.currentTarget).get("outlookEmail");
        if (typeof email === "string" && email.trim()) onConfirm(email.trim());
      }}
    >
      <Label className="pcm-label" htmlFor={inputId}>
        {t("onboarding.oauthOutlookMailboxLabel")}
      </Label>
      <Input
        id={inputId}
        name="outlookEmail"

        type="email"
        defaultValue={initialEmail}
        maxLength={160}
        required
        autoComplete="email"
        aria-describedby={hintId}
      />
      <div id={hintId} className="text-xs text-muted">
        {t("onboarding.oauthOutlookMailboxHint")}
      </div>
    </form>
  );
}
