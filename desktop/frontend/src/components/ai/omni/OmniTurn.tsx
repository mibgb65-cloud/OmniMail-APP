import { useState } from "react";
import type { OmniProgress } from "../../../../bindings/omnimail/internal/agentharness/models";
import {
  CancelTurn,
  ResolveRunDecision,
} from "../../../../bindings/omnimail/services/agentservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { AgentTurn } from "../../../types/agent";
import { Textarea } from "../../ui/textarea";
import { Button } from "../../ui/button";
import { OmniProposalCard } from "./OmniProposalCard";
import { OmniReplyCard } from "./OmniReplyCard";
import { localizedEffort } from "../codex/effort";

export function OmniTurn({
  turn,
  progress: p,
}: {
  turn: AgentTurn;
  progress: OmniProgress;
}) {
  const { t } = useI18n();
  const { agentBridge, toastStore } = useApp();
  const [answer, setAnswer] = useState("");
  const [busy, setBusy] = useState(false);
  const pending = p.waiting;
  const hasReferences = !!(
    p.summary?.trim() ||
    p.notes?.some((note) => note.trim()) ||
    p.recall?.some((text) => text.trim())
  );
  const input = turn.status === "waiting_input";
  const resume = turn.status === "interrupted";
  const decide = async (action: string) => {
    if (busy) return;
    setBusy(true);
    try {
      if (action === "cancel") await CancelTurn(turn.id);
      else await ResolveRunDecision(turn.id, p.seq, action, answer);
      setAnswer("");
    } catch (err) {
      toastStore.pushToast({
        tone: "warning",
        title: parseBackendError(err).message,
      });
    } finally {
      setBusy(false);
    }
  };
  return (
    <div className="omni-progress">
      {p.approvalMode && (turn.status === "running" || pending || resume) && (
        <span className="omni-queue-mode" data-mode={p.approvalMode}>
          {t("omni.approvalCurrent")} ·{" "}
          {t(p.approvalMode === "auto" ? "omni.automatic" : "omni.manual")}
          {p.effort &&
            " · " +
              t("omni.currentEffort", { level: localizedEffort(p.effort, t) })}
        </span>
      )}
      {!!p.memoryCount && p.localOnly && (
        <span className="text-xs text-muted" role="status">
          {t("omni.localOnly")}
        </span>
      )}
      {!!p.sources?.length && (
        <details
          open={
            !input &&
            (!!pending || p.sources.some((src) => src.kind === "availability"))
          }
        >
          <summary>
            {t("omni.selected")} · {p.sources.length}
          </summary>
          {p.sources.map((src) =>
            src.kind === "mail" ? (
              <Button
                key={src.ref}
                size="sm"
                variant="ghost"
                className="omni-source"
                onClick={() =>
                  agentBridge.openMail(src.id, { accountId: src.accountId })
                }
              >
                {src.ref} · {src.label || t("common.noSubject")}{" "}
                {!src.read && t("omni.unread")}
              </Button>
            ) : (
              <div className="omni-evidence" key={src.ref}>
                {src.ref} · {src.label} {!src.read && t("omni.unread")}
              </div>
            ),
          )}
        </details>
      )}
      {!!p.memoryCount && hasReferences && (
        <details>
          <summary>{t("omni.memory")}</summary>
          {p.summary && <p>{p.summary}</p>}
          {p.notes?.map((note, i) => (
            <p key={i}>{note}</p>
          ))}
          {p.recall?.map((text, i) => (
            <blockquote key={i}>{text}</blockquote>
          ))}
        </details>
      )}
      {(pending || resume) && (
        <section className="omni-card" aria-live="polite">
          <strong>
            {t(
              resume && p.pausedBy === "timeout"
                ? "omni.timeout"
                : resume
                  ? "omni.resume"
                  : input
                    ? "omni.input"
                    : "omni.permission",
            )}
          </strong>
          {pending && <div className="omni-evidence">{pending.detail}</div>}
          {input && (
            <Textarea
              className="textarea"
              value={answer}
              aria-label={t("omni.input")}
              rows={2}
              maxLength={2000}
              onChange={(e) => setAnswer(e.target.value)}
            />
          )}
          <div className="omni-actions">
            <Button
              size="sm"
              disabled={busy || (input && !answer.trim())}
              onClick={() =>
                void decide(resume ? "resume" : input ? "answer" : "allow")
              }
            >
              {t(input || resume ? "omni.continue" : "omni.once")}
            </Button>
            {pending && !["model", "sensitive"].includes(pending.kind) && (
              <Button
                size="sm"
                variant="secondary"
                disabled={busy}
                onClick={() => void decide("deny")}
              >
                {t("omni.skip")}
              </Button>
            )}
            <Button
              size="sm"
              variant="ghost"
              disabled={busy}
              onClick={() => void decide("cancel")}
            >
              {t("omni.end")}
            </Button>
          </div>
        </section>
      )}
      {turn.status === "completed" &&
        p.proposals?.map((item) => (
          <OmniProposalCard key={item.id} turnId={turn.id} item={item} />
        ))}
      {turn.status === "completed" &&
        p.replies?.map((reply) => (
          <OmniReplyCard key={reply.ref} turnId={turn.id} reply={reply} />
        ))}
    </div>
  );
}
