import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { agentApi } from "../services/backendClient";
import { emptyKnowledgeScan } from "../services/agentMockData";
import type { AgentEngineStatus, AgentKnowledgeScan } from "../types/agent";

type Probe = {
  profile: string;
  engines: AgentEngineStatus[];
  phase: "pending" | "ready" | "failed";
};

// 首次打开侧栏或设置页时探测。收起后继续当前请求，同一空间再次展开可直接使用。
export function useAgentProbe(
  profile: string,
  requested = true,
  provider = "",
) {
  const [probe, setProbe] = useState<Probe>();
  const [knowledge, setKnowledge] = useState<{
    profile: string;
    scan: AgentKnowledgeScan;
  }>();
  const [empty] = useState(emptyKnowledgeScan);
  const request = useRef({ profile, probe: 0, scan: 0 });
  if (probe && probe.profile !== profile) setProbe(undefined);
  if (knowledge && knowledge.profile !== profile) setKnowledge(undefined);
  const current = probe?.profile === profile ? probe : undefined;
  const started = requested || !!current;

  useLayoutEffect(() => {
    request.current = { profile, probe: 0, scan: 0 };
    const currentRequest = request.current;
    return () => {
      currentRequest.probe++;
      currentRequest.scan++;
      currentRequest.profile = "";
    };
  }, [profile]);

  const setKbScan = useCallback(
    (scan: AgentKnowledgeScan) => {
      if (request.current.profile !== profile) return;
      request.current.scan++;
      setKnowledge({ profile, scan });
    },
    [profile],
  );

  const refreshProbe = useCallback(async () => {
    const active = request.current;
    if (active.profile !== profile) return;
    const ticket = ++active.probe;
    const scanTicket = ++active.scan;
    setProbe((prev) => ({
      profile,
      engines: prev?.profile === profile ? prev.engines : [],
      phase: "pending",
    }));
    // 资料库扫描的耗时和错误不影响引擎连接。
    void agentApi
      .inspectKnowledgeDirectory()
      .then((scan) => {
        if (active.scan === scanTicket) setKbScan(scan);
      })
      .catch(() => undefined);
    try {
      const engines = await agentApi.probeEngines();
      if (active.probe === ticket)
        setProbe({
          profile,
          engines,
          phase: engines.length ? "ready" : "failed",
        });
    } catch {
      if (active.probe === ticket)
        setProbe({ profile, engines: [], phase: "failed" });
    }
  }, [profile, setKbScan]);

  const lastProvider = useRef(provider);
  const pending = started && !current;
  useEffect(() => {
    if (!pending && (!started || lastProvider.current === provider)) return;
    let cancelled = false;
    void Promise.resolve().then(() => {
      if (!cancelled) {
        lastProvider.current = provider;
        return refreshProbe();
      }
    });
    return () => {
      cancelled = true;
    };
  }, [pending, refreshProbe, started, provider]);

  return {
    started,
    engines: current?.engines ?? [],
    probing: pending || current?.phase === "pending",
    probeFailed: current?.phase === "failed",
    kbScan: knowledge?.profile === profile ? knowledge.scan : empty,
    setKbScan,
    refreshProbe,
  };
}
