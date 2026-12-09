import { useEffect, useRef, useState } from "react";
import type { ProbeStepResult } from "../../../bindings/omnimail/internal/mailproto/models";
import { useI18n } from "../../i18n";
import { AsyncStateGlyph } from "./AsyncStateGlyph";
import { HandshakeStepError } from "./HandshakeStepError";
import {
  IMAP_HANDSHAKE_STEPS,
  JMAP_HANDSHAKE_STEPS,
} from "./handshakeStepDefinitions";

export interface HandshakeReportLike {
  ok?: boolean;
  summary?: string;
  proxyHint?: string;
  discoveredMailboxes?: number;
  steps?: ProbeStepResult[] | null;
}

export function HandshakeSteps({
  running,
  report,
  endpointHint,
  onStepLabelChange,
  protocol,
}: {
  running: boolean;
  report: HandshakeReportLike | null;
  endpointHint?: string;
  onStepLabelChange?: (loadingText: string) => void;
  protocol?: "imap" | "jmap";
}) {
  const { t, localizeText } = useI18n();
  const [activeIdx, setActiveIdx] = useState(0);
  const cbRef = useRef(onStepLabelChange);
  const tRef = useRef(t);
  const isJmap =
    protocol === "jmap" || report?.steps?.[0]?.stage === "discovery";
  const steps = isJmap ? JMAP_HANDSHAKE_STEPS : IMAP_HANDSHAKE_STEPS;

  useEffect(() => {
    cbRef.current = onStepLabelChange;
    tRef.current = t;
  }, [onStepLabelChange, t]);

  useEffect(() => {
    if (!running) return;
    const resetTimer = window.setTimeout(() => {
      setActiveIdx(0);
      cbRef.current?.(
        tRef.current("common.handshakeRunning", {
          step: steps[0].short,
        }),
      );
    }, 0);
    const interval = window.setInterval(() => {
      setActiveIdx((prev) => {
        const next = Math.min(3, prev + 1);
        cbRef.current?.(
          tRef.current("common.handshakeRunning", {
            step: steps[next].short,
          }),
        );
        return next;
      });
    }, 310);
    return () => {
      window.clearTimeout(resetTimer);
      window.clearInterval(interval);
    };
  }, [running, steps]);

  if (!running && !report) return null;

  const rawSteps = report?.steps ?? [];
  const allOk =
    !running &&
    Boolean(
      report &&
      (report.ok ?? (rawSteps.length > 0 && rawSteps.every((s) => s.ok))),
    );
  const failedIdx =
    !running && report && !allOk ? rawSteps.findIndex((s) => !s.ok) : -1;

  const badgeTone = running ? "running" : allOk ? "done" : "failed";
  const badgeText = running
    ? t("common.handshakeBadgeRunning", { current: activeIdx + 1 })
    : allOk
      ? report?.discoveredMailboxes
        ? t("common.handshakeBadgePassedBoxes", {
            count: report.discoveredMailboxes,
          })
        : t("common.handshakeBadgePassed")
      : t("common.handshakeBadgeBlocked", {
          step: (failedIdx >= 0 ? failedIdx : 0) + 1,
        });

  const headerSummary = running
    ? endpointHint
      ? t("common.handshakeConnecting", { endpoint: endpointHint })
      : t("common.handshakeVerifyingChain")
    : [report?.proxyHint, report?.summary]
        .filter((value): value is string => Boolean(value))
        .map(localizeText)
        .join(" · ") ||
      (allOk ? t("common.handshakeAllOk") : t("common.handshakeFailedHint"));

  return (
    <div className="handshake-card" role="status" aria-live="polite">
      <div className="handshake-head">
        <span className="handshake-summary truncate">{headerSummary}</span>
        <span className="handshake-badge" data-tone={badgeTone}>
          {badgeText}
        </span>
      </div>

      <div className="handshake-list">
        {steps.map((meta, idx) => {
          const real = rawSteps[idx];
          const phase: "done" | "active" | "failed" | "pending" = running
            ? idx < activeIdx
              ? "done"
              : idx === activeIdx
                ? "active"
                : "pending"
            : allOk || (failedIdx > idx && Boolean(real?.ok))
              ? "done"
              : idx === failedIdx || (failedIdx === -1 && !allOk && idx === 0)
                ? "failed"
                : "pending";

          const rightMeta =
            phase === "active"
              ? t("common.handshakeChecking")
              : phase === "pending"
                ? t("common.handshakePending")
                : phase === "done"
                  ? real
                    ? [
                        localizeText(real.detail),
                        real.durationMs > 0 ? `${real.durationMs}ms` : "",
                      ]
                        .filter(Boolean)
                        .join(" · ") || t("common.handshakePassed")
                    : idx === 0 && endpointHint
                      ? endpointHint
                      : t("common.handshakeVerified")
                  : real?.durationMs
                    ? t("common.handshakeDuration", { ms: real.durationMs })
                    : t("common.handshakeFailed");

          return (
            <div key={meta.stage} className="handshake-step" data-phase={phase}>
              <div className="handshake-step-row">
                <div className="handshake-step-left">
                  <span className="handshake-dot" data-phase={phase}>
                    {phase === "active" ? (
                      <AsyncStateGlyph status="loading" size={14} />
                    ) : phase === "done" ? (
                      <AsyncStateGlyph status="success" size={13} />
                    ) : phase === "failed" ? (
                      <AsyncStateGlyph status="error" size={13} />
                    ) : (
                      meta.num
                    )}
                  </span>
                  <span className="handshake-step-title truncate">
                    {real?.label && !isJmap
                      ? `${meta.num}. ${real.label}`
                      : t(meta.titleKey)}
                  </span>
                </div>
                <span className="handshake-step-right truncate">
                  {rightMeta}
                </span>
              </div>
              {phase === "failed" && (
                <HandshakeStepError step={real} summary={report?.summary} />
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
