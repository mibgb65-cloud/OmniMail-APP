import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError, ruleApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import type { AutoReplyConfig } from "../../types/settings";
import type { AsyncActionStatus } from "../common/AsyncActionButton";

// 旧配置只保存日期时，结束日期涵盖一整天。
function timeValue(value: string, end = false) {
  const local =
    value.length === 10
      ? value + (end ? "T23:59:59" : "T00:00:00")
      : value.replace(" ", "T");
  return Date.parse(local);
}

export function useReplySettings() {
  const { workspace, toastStore } = useApp();
  const { t, lang } = useI18n();
  const saved = workspace.settings.autoReply;
  const [draft, setDraft] = useState<AutoReplyConfig>();
  const ar = draft ?? saved;
  const [expanded, setExpanded] = useState(saved.enabled);
  const [saveStatus, setSaveStatus] = useState<AsyncActionStatus>("idle");
  const [error, setError] = useState("");
  const resetStatus = () => setSaveStatus("idle");
  const updateAutoReply = (patch: Partial<AutoReplyConfig>) => {
    setDraft({ ...ar, ...patch });
    setError("");
    resetStatus();
  };
  const save = async (next: AutoReplyConfig = ar) => {
    if (saveStatus === "loading") return;
    const profileId = workspace.activeProfileId;
    const validAccount =
      next.accountId === "all" ||
      !next.accountId ||
      workspace.accounts.some((account) => account.id === next.accountId);
    if (
      next.enabled &&
      (!next.body.trim() ||
        !validAccount ||
        !(timeValue(next.endTime, true) > timeValue(next.startTime)))
    ) {
      setExpanded(true);
      setError(t("settings.replyInvalid"));
      return;
    }
    setError("");
    setSaveStatus("loading");
    try {
      const result = await ruleApi.saveAutoReplyConfig(next);
      workspace.applySettingsFromBackend({ autoReply: result }, profileId);
      if (saved.enabled !== result.enabled)
        workspace.setBannerMode(result.enabled ? "auto-reply" : "none");
      setDraft(undefined);
      setSaveStatus("success");
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.autoReplySavedTitle"),
        detail: t(
          result.enabled
            ? "toasts.autoReplyActiveDetail"
            : "toasts.autoReplyInactiveDetail",
        ),
      });
    } catch (reason) {
      setSaveStatus("error");
      setError(
        parseBackendError(reason, lang).message ||
          t("toasts.saveFailedGeneric"),
      );
    }
  };
  const toggle = (enabled: boolean) => {
    if (enabled) setExpanded(true);
    void save({ ...ar, enabled });
  };
  return {
    ar,
    expanded,
    setExpanded,
    saveStatus,
    updateAutoReply,
    toggle,
    save,
    error,
    dirty: !!draft,
    resetStatus,
  };
}
