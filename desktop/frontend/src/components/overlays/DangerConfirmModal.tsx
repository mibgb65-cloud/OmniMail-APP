import { useState } from "react";
import { useI18n } from "../../i18n";
import {
  accountApi,
  parseBackendError,
  profileApi,
} from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { DangerConfirmKind } from "../../types/ui";
import type { MarkAllReadScope } from "../../types/mail";
import { ModalShell } from "../common/ModalShell";
import { PasswordInput } from "../common/PasswordInput";

import { DANGER_KEYS } from "./dangerConfirmKeys";

export function DangerConfirmModal({
  kind,
  targetId,
  targetLabel,
  markAllScope,
}: {
  kind: DangerConfirmKind;
  targetId?: string;
  targetLabel?: string;
  markAllScope?: MarkAllReadScope;
}) {
  const {
    workspace,
    mailStore,
    composeStore,
    toastStore,
    sendMailWithUndo,
    executeMarkAllRead,
  } = useApp();
  const { t, localizeText } = useI18n();
  const [titleKey, descKey, confirmKey] = DANGER_KEYS[kind];
  const tone =
    kind === "no-subject-send" || kind === "mark-all-read"
      ? "primary"
      : "danger";
  const displayTarget = targetLabel ? localizeText(targetLabel) : undefined;
  const [busy, setBusy] = useState(false);
  const [pin, setPin] = useState("");
  const targetProf =
    kind === "delete-profile"
      ? workspace.profiles.find((p) => p.id === targetId)
      : undefined;
  const notify = (tTone: "warning" | "info", title: string) =>
    toastStore.pushToast({ tone: tTone, title });

  const handleConfirm = async () => {
    setBusy(true);
    try {
      if (
        kind === "mark-all-read" &&
        markAllScope &&
        (!targetId || targetId === workspace.activeProfileId)
      ) {
        await executeMarkAllRead(markAllScope);
      } else if (kind === "remove-account" && targetId) {
        await accountApi.removeAccount(targetId);
        workspace.removeAccount(targetId);
        await workspace.refreshProfilesAndAccounts();
        notify(
          "warning",
          t("toasts.removedAccount", { target: displayTarget ?? targetId }),
        );
      } else if (kind === "delete-profile" && targetId) {
        await profileApi.deleteProfile(targetId, true, pin);
        await workspace.refreshProfilesAndAccounts();
        notify(
          "warning",
          t("toasts.deletedProfile", { target: displayTarget ?? targetId }),
        );
      } else if (kind === "empty-trash") {
        mailStore.emptyTrash();
        notify("warning", t("toasts.emptiedTrash"));
      } else if (kind === "permanent-delete" && targetId) {
        mailStore.permanentDelete(targetId.split(","));
        notify("warning", t("toasts.permDeletedMails"));
      } else if (kind === "discard-draft") {
        await composeStore.discardDraft();
        void mailStore.reloadMessages();
        notify("info", t("toasts.draftDeleted"));
      } else if (kind === "delete-label" && targetId) {
        mailStore.deleteLabel(targetId);
        notify("info", t("toasts.deletedLabel", { name: displayTarget ?? "" }));
      } else if (kind === "wipe-local-data") {
        for (const a of workspace.accounts)
          await accountApi.removeAccount(a.id);
        workspace.resetLocalData();
        notify("warning", t("toasts.wipedLocalData"));
      } else if (kind === "no-subject-send" && composeStore.draft) {
        const d = composeStore.draft;
        const noSubject = t("common.noSubject");
        sendMailWithUndo({
          accountId: d.accountId,
          to: d.to,
          subject: noSubject,
          body: d.body,
          scheduledAt: d.scheduledAt,
          draft: { ...d, subject: noSubject },
        });
        composeStore.closeDraft();
      }
      workspace.setOverlay({ type: "none" });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: t("toasts.actionFailed"),
        detail: parseBackendError(err).message,
      });
    } finally {
      setBusy(false);
    }
  };

  return (
    <ModalShell
      heading={t(titleKey)}
      subtitle={
        displayTarget
          ? t("overlays.dangerTargetSubtitle", { target: displayTarget })
          : undefined
      }
      maxWidth={460}
      onClose={() => workspace.setOverlay({ type: "none" })}
      footer={
        <div className="row" style={{ marginLeft: "auto" }}>
          <button
            type="button"
            className="btn btn-secondary"
            onClick={() => workspace.setOverlay({ type: "none" })}
          >
            {t("common.cancel")}
          </button>
          <button
            type="button"
            disabled={busy || Boolean(targetProf?.pinEnabled && pin.length < 4)}
            className={`btn ${tone === "danger" ? "btn-danger" : "btn-primary"}`}
            onClick={() => void handleConfirm()}
          >
            {busy ? t("overlays.dangerProcessingBtn") : t(confirmKey)}
          </button>
        </div>
      }
    >
      <div style={{ fontSize: 13, lineHeight: 1.7, color: "var(--text-body)" }}>
        {t(descKey)}
      </div>
      {targetProf?.pinEnabled && (
        <PasswordInput
          value={pin}
          onChange={setPin}
          placeholder={t("overlays.dangerPinPlaceholder")}
          ariaLabel={t("overlays.dangerPinAria")}
        />
      )}
    </ModalShell>
  );
}
