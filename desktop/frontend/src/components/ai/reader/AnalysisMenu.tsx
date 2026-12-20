import { useRef, useState } from "react";
import { useI18n } from "../../../i18n";
import type { MailAiAction } from "../../../types/mailAi";
import { ActionMenu } from "../../common/ActionMenu";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";

type Analysis = Extract<MailAiAction, { kind: "analysis" }>;

export function AnalysisMenu({
  busy,
  onSelect,
}: {
  busy: boolean;
  onSelect: (action: Analysis) => void;
}) {
  const { t } = useI18n();
  const trigger = useRef<HTMLButtonElement>(null);
  const [anchor, setAnchor] = useState<DOMRect>();
  const actions = [
    [
      t("ai.quickExtractTodosLabel"),
      t("ai.quickExtractTodosPrompt"),
      "listBullet",
    ],
    [
      t("ai.quickExplainTermsLabel"),
      t("ai.quickExplainTermsPrompt"),
      "documentText",
    ],
    [t("ai.quickReleaseNotesLabel"), t("ai.quickReleaseNotesPrompt"), "file"],
  ] as const;
  return (
    <>
      <Button
        ref={trigger}
        variant="plain"
        disabled={busy}
        className="reader-ai-action reader-ai-more"
        aria-haspopup="menu"
        aria-label={t("ai.analysisMenu")}
        aria-expanded={!!anchor}
        title={t("ai.analysisMenu")}
        onMouseDown={(e) => e.stopPropagation()}
        onClick={(e) =>
          setAnchor(
            anchor ? undefined : e.currentTarget.getBoundingClientRect(),
          )
        }
      >
        <Icon name="more" size={18} />
      </Button>
      {anchor && (
        <ActionMenu
          x={anchor.left}
          y={anchor.bottom + 5}
          minWidth={182}
          onClose={() => {
            setAnchor(undefined);
            trigger.current?.focus({ preventScroll: true });
          }}
          items={actions.map(([label, question, icon]) => ({
            label,
            icon,
            onSelect: () => onSelect({ kind: "analysis", label, question }),
          }))}
        />
      )}
    </>
  );
}
