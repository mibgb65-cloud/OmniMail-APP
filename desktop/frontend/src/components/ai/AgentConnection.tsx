import { useEffect, useState } from "react";
import { useI18n } from "../../i18n";
import { engineDisplayLabel } from "../../state/agentTurnMerge";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { Button } from "../ui/button";
import { AgentLogo } from "./AgentLogo";

export function AgentConnection({
  ready,
  probeFailed,
}: {
  ready: boolean;
  probeFailed: boolean;
}) {
  const { agentStore } = useApp();
  const { t } = useI18n();
  const { activeEngine, probing, sessionLoad, activeTurns } = agentStore;
  const engine = engineDisplayLabel(activeEngine);
  const failed = probeFailed || (!probing && sessionLoad?.failed);
  const pending = !agentStore.runningTurn && (probing || sessionLoad?.loading);
  // 只在真实等待结束时给出短暂回执。对话已经可以接收输入。
  const [waiting, setWaiting] = useState(pending);
  if (waiting && agentStore.runningTurn) setWaiting(false);
  if (!waiting && pending) setWaiting(true);
  useEffect(() => {
    if (pending || !waiting) return;
    const id = window.setTimeout(() => setWaiting(false), 650);
    return () => window.clearTimeout(id);
  }, [pending, waiting]);

  if (ready) {
    if (!waiting || agentStore.runningTurn) return null;
    return (
      <div className="agent-connect agent-connect-done" role="status">
        <AgentLogo engine={activeEngine} size={38} />
        <strong>
          <Icon name="check" size={18} />
          {t("agentTools.success", { engine })}
        </strong>
        {activeTurns.length > 0 && <span>{t("agentTools.restored")}</span>}
      </div>
    );
  }
  if (failed)
    return (
      <div className="agent-connect" role="alert">
        <AgentLogo engine={activeEngine} size={38} />
        <strong>
          {probeFailed
            ? t("agentTools.connectFailed", { engine })
            : t("agentTools.historyFailed")}
        </strong>
        <Button
          variant="secondary"
          size="sm"
          onClick={() =>
            probeFailed ? void agentStore.refreshProbe() : sessionLoad.retry()
          }
        >
          <Icon name="refresh" size={14} />
          {probeFailed ? t("agentTools.retry") : t("agentTools.sessionRetry")}
        </Button>
      </div>
    );
  return (
    <div
      className="agent-connect"
      role="status"
      aria-live="polite"
      aria-atomic="true"
    >
      <AgentLogo engine={activeEngine} size={38} />
      <strong>{t("agentTools.connect", { engine })}</strong>
      <span>
        <i className="agent-connect-spinner" aria-hidden="true" />
        {t(probing ? "agentTools.probe" : "agentTools.load")}
      </span>
    </div>
  );
}

export function TurnConnection({ stage }: { stage: string }) {
  const { t } = useI18n();
  const action = (["start", "resume", "skill", "tools"] as const).find(
    (name) => name === stage,
  );
  return (
    <div className="agent-turn-connect" role="status">
      <i className="agent-connect-spinner" aria-hidden="true" />
      {action
        ? t(`agentTools.${action}`)
        : t("agentTools.connect", { engine: "Codex" })}
    </div>
  );
}
