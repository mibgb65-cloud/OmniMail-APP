import { useEffect, useState } from "react";
import { useApp } from "../../../state/AppContext";
import { listCodexServers, listMailTools } from "../../../services/agentMcpApi";
import type { McpServerInfo } from "../../../../bindings/omnimail/internal/agentharness/models";
import type { AgentToolInfo } from "../../../../bindings/omnimail/internal/mcpserver/models";

// 弹层挂载后才查询。两端独立返回，避免较慢的外部服务阻塞邮件工具。
export function useMcpCatalog() {
  const { agentStore } = useApp();
  const { activeEngine, runningTurn, activeTurns, mcpSessionLive } = agentStore;
  const codex = activeEngine === "codex";
  const turnId = runningTurn?.turnId ?? "";
  const progress = activeTurns.find((item) => item.id === turnId)?.progress;
  const waiting =
    !!turnId &&
    !!(progress?.connectionStage || progress?.requestId || !progress?.canSteer);
  const mailStatus = mcpSessionLive
    ? "connected"
    : !turnId
      ? "notStarted"
      : (progress?.mcpStatus ?? "starting");
  const [mailAttempt, retryMail] = useState(0);
  const [serverAttempt, retryServers] = useState(0);
  const [mail, setMail] = useState<AgentToolInfo[] | null>();
  const [snapshot, setSnapshot] = useState<{
    turnId: string;
    servers: McpServerInfo[] | null;
  }>();
  const servers = snapshot?.turnId === turnId ? snapshot.servers : undefined;
  useEffect(() => {
    let active = true;
    const request = listMailTools();
    void request.then(
      (result) => {
        if (active)
          setMail(
            result?.filter((tool) => tool.scope !== "run_automation") ?? null,
          );
      },
      () => {
        if (active) setMail(null);
      },
    );
    return () => {
      active = false;
      request.cancel?.();
    };
  }, [mailAttempt]);
  useEffect(() => {
    if (!codex || waiting) return;
    let active = true;
    const request = listCodexServers(turnId);
    void request.then(
      (result) => {
        if (!active) return;
        const items = result
          ?.filter((server) => server.name !== "omnimail")
          .map((server) =>
            !turnId && server.status === "connected"
              ? { ...server, status: "configured" }
              : server,
          );
        setSnapshot({ turnId, servers: items ?? null });
      },
      () => {
        if (active) setSnapshot({ turnId, servers: null });
      },
    );
    return () => {
      active = false;
      request.cancel?.();
    };
  }, [codex, waiting, turnId, serverAttempt]);
  return {
    mail,
    mailStatus,
    servers,
    codex,
    waiting,
    onRetryMail: () => {
      setMail(undefined);
      retryMail((n) => n + 1);
    },
    onRetryServers: () => {
      setSnapshot(undefined);
      retryServers((n) => n + 1);
    },
  };
}
