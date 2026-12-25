import { Button } from "../ui/button";
import { Label } from "../ui/label";
import type { ReactNode } from "react";
import { useI18n } from "../../i18n";
import type { RulePreviewResult } from "../../services/backendClient";

export function RuleFieldRow({
  label,
  children,
}: {
  label: string;
  children: ReactNode;
}) {
  return (
    <div>
      <Label className="text-xs text-muted">{label}</Label>
      <div style={{ marginTop: 4 }}>{children}</div>
    </div>
  );
}

export function RulePreviewCard({ preview }: { preview: RulePreviewResult }) {
  const { isEn, t } = useI18n();

  return (
    <div className="settings-card" style={{ padding: "10px 12px" }}>
      <strong className="text-xs">
        {t("overlays.ruleDryRunTitle", { count: preview.hitCount })}
      </strong>
      {(preview.samples ?? []).map((s) => {
        const subj = s.subject;
        return (
          <div
            key={s.id}
            className="text-xs text-muted truncate"
            title={subj + " · " + s.senderEmail}
          >
            · {subj}
            {isEn ? ` (${s.senderEmail})` : `（${s.senderEmail}）`}
          </div>
        );
      })}
    </div>
  );
}

interface RuleEditorFooterProps {
  hasExisting: boolean;
  busy: boolean;
  canPreview: boolean;
  canSave: boolean;
  onDelete: () => void;
  onPreview: () => void;
  onCancel: () => void;
  onSave: () => void;
  onLink?: () => void;
}

export function RuleEditorFooter({
  hasExisting,
  busy,
  canPreview,
  canSave,
  onDelete,
  onPreview,
  onCancel,
  onSave,
  onLink,
}: RuleEditorFooterProps) {
  const { t } = useI18n();

  return (
    <>
      <div className="row" style={{ gap: 6 }}>
        {hasExisting && (
          <Button
            variant="destructive"
            size="sm"
            disabled={busy}
            onClick={onDelete}
          >
            {t("common.delete")}
          </Button>
        )}
        <Button
          variant="secondary"
          size="sm"
          disabled={!canPreview}
          onClick={onPreview}
        >
          {t("overlays.ruleTestPreviewBtn")}
        </Button>
      </div>
      <div
        className="row"
        style={{ flexWrap: "wrap", justifyContent: "flex-end" }}
      >
        <Button variant="secondary" disabled={busy} onClick={onCancel}>
          {t("common.cancel")}
        </Button>
        {onLink && (
          <Button variant="secondary" disabled={!canSave} onClick={onLink}>
            {t("workflow.ruleSaveLink")}
          </Button>
        )}
        <Button disabled={!canSave} onClick={onSave}>
          {t("overlays.ruleSaveBtn")}
        </Button>
      </div>
    </>
  );
}
