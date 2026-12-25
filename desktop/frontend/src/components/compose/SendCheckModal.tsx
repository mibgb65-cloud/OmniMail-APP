import { useState } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import type { OverlayModal } from "../../types/ui";
import { ModalShell } from "../common/ModalShell";
import { Button } from "../ui/button";

export function SendCheckModal({
  draft,
  check,
  profileId,
  accept,
}: Extract<OverlayModal, { type: "send-check" }>) {
  const { workspace, composeStore } = useApp();
  const { t } = useI18n();
  const [done, setDone] = useState(false);
  const blocked = Boolean(check.blocks?.length);
  const edit = () => {
    if (done) return;
    setDone(true);
    if (profileId === workspace.activeProfileId) composeStore.setDraft(draft);
    workspace.setOverlay({ type: "none" });
  };
  return (
    <ModalShell
      heading={t(blocked ? "workflow.checkBlocked" : "workflow.checkTitle")}
      subtitle={draft.subject}
      onClose={edit}
      maxWidth={520}
      footer={
        <div className="settings-actions" style={{ marginInlineStart: "auto" }}>
          <Button
            disabled={done}
            variant={blocked ? "default" : "secondary"}
            onClick={edit}
          >
            {t("workflow.checkEdit")}
          </Button>
          {!blocked && (
            <Button
              disabled={done || profileId !== workspace.activeProfileId}
              onClick={() => {
                if (!done) {
                  setDone(true);
                  workspace.setOverlay({ type: "none" });
                  accept();
                }
              }}
            >
              {t("workflow.checkConfirm")}
            </Button>
          )}
        </div>
      }
    >
      <div className="text-sm" style={{ overflowWrap: "anywhere" }}>
        {[...draft.to, ...draft.cc, ...draft.bcc].join(", ")}
      </div>
      {[
        ...(check.blocks ?? []),
        ...(check.confirmations ?? []),
        ...(check.warnings ?? []),
      ].map((item, index) => (
        <div
          className={blocked ? "settings-form-error" : "settings-card"}
          key={index}
        >
          {item}
        </div>
      ))}
    </ModalShell>
  );
}
