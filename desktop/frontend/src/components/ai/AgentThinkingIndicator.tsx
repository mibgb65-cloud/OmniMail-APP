import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";

function resolveOriginMs(ts?: number): number {
  const now = Date.now();
  if (!ts || ts <= 0) return now;
  const ms = ts < 1e11 ? ts * 1000 : ts;
  return Math.abs(now - ms) > 3_600_000 ? now : ms;
}

export function useElapsedSeconds(active: boolean, startedAt?: number): string {
  const [nowMs, setNowMs] = useState(() => Date.now());
  useEffect(() => {
    if (!active) return;
    const timer = window.setInterval(() => setNowMs(Date.now()), 200);
    return () => window.clearInterval(timer);
  }, [active, startedAt]);

  const elapsedSec = active
    ? Math.min(999, Math.max(0, (nowMs - resolveOriginMs(startedAt)) / 1000))
    : 0;
  return elapsedSec >= 10
    ? `${Math.floor(elapsedSec)}s`
    : `${elapsedSec.toFixed(1)}s`;
}

export function AgentThinkingWave() {
  return (
    <span className="agent-thinking-wave" aria-hidden="true">
      <span />
      <span />
      <span />
    </span>
  );
}

export function AgentThinkingIndicator({ startedAt }: { startedAt?: number }) {
  const { t } = useI18n();
  const elapsedLabel = useElapsedSeconds(true, startedAt);
  const secNum = parseFloat(elapsedLabel) || 0;
  const subKey =
    secNum < 2.2
      ? "agentCopilot.thinkingStageConnect"
      : "agentCopilot.thinkingStageAnalyze";

  return (
    <div className="agent-thinking-pulse" role="status" aria-live="polite">
      <span className="agent-thinking-orb" aria-hidden="true">
        <Icon name="sparkle" size={13} />
      </span>
      <div className="agent-thinking-copy">
        <div className="agent-thinking-title-row">
          <span className="truncate">{t("agentCopilot.reasoningRunning")}</span>
          <span className="agent-thinking-elapsed">{elapsedLabel}</span>
        </div>
        <span className="agent-thinking-sub truncate">{t(subKey)}</span>
      </div>
      <AgentThinkingWave />
      <span className="agent-thinking-sweep-bar" aria-hidden="true" />
    </div>
  );
}
