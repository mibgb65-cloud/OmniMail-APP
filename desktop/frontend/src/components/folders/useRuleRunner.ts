import { useState } from "react";
import { useI18n } from "../../i18n";
import {
  parseBackendError,
  ruleApi,
  type RulePreviewResult,
} from "../../services/backendClient";
import { applyBrowserRule, matchingInbox } from "../../services/browserRules";
import { useApp } from "../../state/AppContext";
import { isCloudId } from "../../state/cloudFolders";
import { useProfileGuard } from "../../state/useProfileGuard";
import type { InboxRule } from "../../types/workspace";

export function useRuleRunner(linked: ReadonlySet<string>) {
  const { workspace, mailStore, toastStore } = useApp();
  const { t } = useI18n();
  const active = useProfileGuard(workspace.activeProfileId);
  const [busy, setBusy] = useState<string>();
  const [preview, setPreview] = useState<{
    rule: InboxRule;
    data: RulePreviewResult;
  }>();

  function runSample(rule: InboxRule) {
    const ids = new Set(matchingInbox(rule, mailStore.mails).map((m) => m.id));
    mailStore.setMails((previous) =>
      previous.map((m) => (ids.has(m.id) ? applyBrowserRule(m, rule) : m)),
    );
    return ids.size;
  }

  async function run(rule: InboxRule, confirmed = false) {
    if (busy) return;
    setBusy(rule.id);
    try {
      const actions = rule.actions?.length
        ? rule.actions
        : [{ type: rule.actionType, target: rule.actionTarget }];
      const cloud = actions.filter(
        (a) => a.type === "move" && isCloudId(a.target),
      );
      for (const action of cloud) {
        const available = workspace.folders.some(
          (f) =>
            f.id === action.target &&
            f.accountId === rule.accountScope &&
            f.selectable &&
            f.present,
        );
        if (!available) throw new Error(t("folders.unavailable"));
      }
      const review =
        cloud.length ||
        actions.length > 1 ||
        linked.has(rule.id) ||
        actions[0]?.type === "record";
      if (review && (!confirmed || preview?.rule !== rule)) {
        const data = await ruleApi.previewRule(rule, mailStore.mails);
        if (active()) setPreview({ rule, data });
        return;
      }
      const count = workspace.isDesktop
        ? await ruleApi.runRuleNow(rule.id)
        : runSample(rule);
      if (!active()) return;
      setPreview(undefined);
      workspace.setRules((previous) =>
        previous.map((r) =>
          r.id === rule.id
            ? { ...r, hitsLast7Days: r.hitsLast7Days + count }
            : r,
        ),
      );
      if (workspace.isDesktop) void mailStore.reloadMessages();
      toastStore.pushToast({
        tone: "success",
        title: t("toasts.ruleExecutedTitle", { name: rule.name }),
        detail: t("toasts.ruleExecutedDetail", { count }),
      });
    } catch (err) {
      if (active())
        toastStore.pushToast({
          tone: "danger",
          title: t("toasts.runRuleFailed"),
          detail: parseBackendError(err).message,
        });
    } finally {
      if (active()) setBusy(undefined);
    }
  }
  return { busy, run, preview, cancel: () => setPreview(undefined) };
}
