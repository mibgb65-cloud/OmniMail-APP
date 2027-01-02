import { useTaskConversation } from "../automation/useTaskConversation";
import { useEffect, useState } from "react";
import { OmniProposalAction } from "../../../../bindings/omnimail/services/agentservice";
import type { OmniProposal } from "../../../../bindings/omnimail/internal/agentharness/models";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { parseBackendError } from "../../../services/backendClient";
import { Button } from "../../ui/button";
import { actionLabel } from "../../settings/automation/workflow";
import { eventName } from "../../settings/automation/events";
import {
  commandLabels,
  scheduleSummary,
} from "../../settings/automation/tasks";

export function OmniProposalCard({
  item,
  turnId,
}: {
  item: OmniProposal;
  turnId: string;
}) {
  const { workspace, toastStore } = useApp();
  const { t, lang } = useI18n();
  const [busy, setBusy] = useState(false);
  const [saved, setSaved] = useState(item.saved);
  const [error, setError] = useState("");
  const profile = workspace.activeProfileId;
  const calendar = item.kind === "calendar_preview";
  const workflow = item.kind === "configure_automation";
  const operation = item.operation && commandLabels[item.operation];
  const conversation = useTaskConversation();
  function review(id?: string) {
    workspace.setOverlay({
      type: "settings",
      tab: "automation",
      automationSeed: workflow && id ? { reviewId: id } : undefined,
    });
  }
  const time = (raw: string) =>
    new Date(raw).toLocaleString(lang, {
      dateStyle: "medium",
      timeStyle: "short",
    });
  useEffect(() => {
    let active = true;
    void OmniProposalAction(profile, turnId, item.id, false)
      .then((p) => {
        if (active && p.saved) setSaved(p.saved);
      })
      .catch((e) => {
        if (active) setError(parseBackendError(e).message);
      });
    return () => {
      active = false;
    };
  }, [profile, turnId, item.id]);
  async function confirm() {
    setBusy(true);
    setError("");
    try {
      const next = await OmniProposalAction(profile, turnId, item.id, true);
      setSaved(next.saved);
      if (!calendar && next.saved) {
        if (conversation) await conversation.refresh();
        else review(next.saved);
      }
    } catch (e) {
      toastStore.pushToast({
        tone: "warning",
        title: parseBackendError(e).message,
      });
    } finally {
      setBusy(false);
    }
  }
  if (!calendar && saved && saved !== "proposed" && conversation?.state) {
    const pending = conversation.state.tasks.some(
      (task) => task.id === saved && task.proposedBy,
    );
    return pending ? null : (
      <span className="text-xs text-muted">
        {t("automation.handled")} · {operation && t(operation) + " · "}
        {item.title}
      </span>
    );
  }
  return (
    <section className="omni-card">
      <span className="text-xs text-muted">
        {workflow
          ? t(
              operation ||
                (item.editing ? "automation.edit" : "automation.new"),
            )
          : t(calendar ? "omni.event" : "omni.automation")}{" "}
        {item.ref}
      </span>
      <strong>{item.title}</strong>
      {workflow ? (
        <span>
          {[
            item.event && eventName(item.event),
            item.cadence &&
              scheduleSummary({
                cadence: item.cadence,
                localDate: item.end,
                localTime: item.start,
                weekday: item.weekday ?? 0,
                workflow: { interval: item.interval, monthDay: item.monthDay },
              }),
            item.operations?.map(actionLabel).join(" → "),
          ]
            .filter(Boolean)
            .join(" · ")}
        </span>
      ) : (
        <span>
          {time(item.start)}
          {item.end && " – " + time(item.end)} · {t("omni.localTime")}
        </span>
      )}
      {item.body && <div className="whitespace-pre-wrap">{item.body}</div>}
      {error && <span role="alert">{error}</span>}
      {saved ? (
        <span role="status">
          {t(
            calendar
              ? "omni.added"
              : workflow
                ? "automation.sentToSettings"
                : "omni.proposed",
          )}
        </span>
      ) : (
        <Button disabled={busy} size="sm" onClick={() => void confirm()}>
          {t(
            calendar
              ? "omni.addEvent"
              : workflow
                ? "automation.review"
                : "omni.propose",
          )}
        </Button>
      )}
      {saved && !calendar && (
        <Button size="sm" variant="secondary" onClick={() => review(saved)}>
          {t(workflow ? "automation.title" : "automation.review")}
        </Button>
      )}
    </section>
  );
}
