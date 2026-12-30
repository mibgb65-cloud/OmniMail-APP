import { useEffect, useState } from "react";
import type { OmniProgress } from "../../../../bindings/omnimail/internal/agentharness/models";
import { useI18n } from "../../../i18n";
import { activityLabel } from "../collaboration/activity";
import "./thinking.css";

function Elapsed({ startedAt }: { startedAt: number }) {
  const { t } = useI18n();
  const [now, setNow] = useState(Date.now);
  useEffect(() => {
    const interval = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(interval);
  }, []);
  const seconds = Math.max(0, Math.floor((now - startedAt) / 1000));
  return seconds ? (
    <span className="omni-thinking-time">{t("omni.elapsed", { seconds })}</span>
  ) : null;
}

export function OmniThinking({ progress }: { progress: OmniProgress }) {
  const { t } = useI18n();
  const { activeTool, tools, sources, startedAt } = progress;
  const read = sources?.filter((source) => source.read).length ?? 0;
  const label = activeTool
    ? t("omni.working", { tool: activityLabel({ tool: activeTool }) })
    : t(tools || read ? "omni.organizing" : "agentCopilot.reasoningRunning");
  return (
    <div className="omni-thinking">
      <span className="omni-thinking-pulse" aria-hidden="true">
        <i />
        <i />
        <i />
      </span>
      <span className="omni-thinking-label" role="status" aria-live="polite">
        {label}
      </span>
      {read > 0 && (
        <span className="omni-thinking-count">
          {t("omni.readCount", { count: read })}
        </span>
      )}
      {!!startedAt && <Elapsed startedAt={startedAt} />}
    </div>
  );
}
