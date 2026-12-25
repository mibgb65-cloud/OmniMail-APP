import { useState, useEffect } from "react";
import type { OmniReply } from "../../../../bindings/omnimail/internal/agentharness/models";
import { OmniReplyAction } from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { Textarea } from "../../ui/textarea";
import { Button } from "../../ui/button";

const states = [
  "saved",
  "pending_approval",
  "approved",
  "undo_pending",
  "sent",
  "sending",
  "failed",
  "failed_retry",
  "opened_in_compose",
  "rejected",
  "canceled",
  "expired",
] as const;

export function OmniReplyCard({
  reply,
  turnId,
}: {
  reply: OmniReply;
  turnId: string;
}) {
  const { t } = useI18n();
  const { workspace, toastStore, composeStore, mailStore, mcpStore } = useApp();
  const [body, setBody] = useState(reply.body);
  const [saved, setSaved] = useState<OmniReply>();
  const [busy, setBusy] = useState(false);
  const profile = workspace.activeProfileId;
  const ref = reply.ref;
  const state = states.find((item) => item === saved?.state);
  useEffect(() => {
    if (busy) return;
    let stale = false;
    let timer: number | undefined;
    const refresh = async () => {
      const item = await OmniReplyAction(
        profile,
        turnId,
        ref,
        "status",
        "",
      ).catch(() => null);
      if (stale || !item?.state) return;
      setSaved(item);
      if (
        [
          "pending_approval",
          "undo_pending",
          "sending",
          "approved",
          "failed_retry",
        ].includes(item.state)
      )
        timer = window.setTimeout(refresh, 3500);
    };
    void refresh();
    return () => {
      stale = true;
      window.clearTimeout(timer);
    };
  }, [profile, turnId, ref, busy]);
  const act = async (action: string) => {
    setBusy(true);
    try {
      const item = await OmniReplyAction(profile, turnId, ref, action, body);
      setSaved(item);
      if (item.approvalId && item.state === "pending_approval")
        mcpStore.setFocusedApprovalId(item.approvalId);
    } catch (e) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(e).message,
      });
    } finally {
      setBusy(false);
    }
  };
  const existing = composeStore.quickReplyText?.trimEnd() ?? "";
  const insert = () => {
    composeStore.setQuickReplyText(existing ? existing + "\n\n" + body : body);
    toastStore.pushToast({
      tone: "success",
      title: t("toasts.insertedQuickReplyTitle"),
    });
  };
  return (
    <section className="omni-card">
      <strong>
        {t("omni.preview")} · {ref}
      </strong>
      <Textarea
        className="textarea"
        rows={5}
        maxLength={8000}
        aria-label={t("omni.preview")}
        value={saved?.draftId && saved.body ? saved.body : body}
        onChange={(e) => setBody(e.target.value)}
        disabled={busy || !!saved?.draftId}
      />
      {state && (
        <span className="text-xs" role="status">
          {t(`omni.${state}`)}
        </span>
      )}
      <div className="omni-actions">
        {!saved?.draftId && (
          <Button
            size="sm"
            disabled={!body.trim() || busy}
            onClick={() => void act("save")}
          >
            {t(reply.draftId ? "omni.append" : "omni.save")}
          </Button>
        )}
        {reply.mailId &&
          mailStore.selectedMail?.id === reply.mailId &&
          !saved?.draftId && (
            <Button
              size="sm"
              variant="secondary"
              disabled={!body.trim()}
              onClick={insert}
            >
              {t(existing ? "ai.appendReply" : "ai.insertReply")}
            </Button>
          )}
        {(state === "saved" || state === "expired" || state === "rejected") && (
          <Button size="sm" disabled={busy} onClick={() => void act("send")}>
            {t(state === "saved" ? "omni.submit" : "omni.resubmit")}
          </Button>
        )}
        {state === "undo_pending" && (
          <Button
            size="sm"
            disabled={busy}
            variant="secondary"
            onClick={() => void act("undo")}
          >
            {t("toasts.undoSendAction")}
          </Button>
        )}
        {saved?.draftId &&
          state &&
          [
            "saved",
            "opened_in_compose",
            "rejected",
            "expired",
            "canceled",
          ].includes(state) && (
            <Button
              size="sm"
              variant="secondary"
              onClick={() => void composeStore.openSavedDraft(saved.draftId!)}
            >
              {t("omni.open")}
            </Button>
          )}
        {state === "pending_approval" && (
          <Button
            size="sm"
            variant="secondary"
            onClick={() => mcpStore.setFocusedApprovalId(saved!.approvalId!)}
          >
            {t("omni.review")}
          </Button>
        )}
      </div>
    </section>
  );
}
