import { useState, type Dispatch, type SetStateAction } from "react";
import type { AgentTurn, AgentSession, AgentEngineId } from "../types/agent";
import { agentApi, parseBackendError } from "../services/backendClient";
import {
  ManageCodexSession,
  RenameSession,
} from "../../bindings/omnimail/services/agentservice";
import { isWailsDesktop } from "./storageHelpers";
import type { AgentConfigDeps } from "./useAgentConfigActions";
import { loadAgentHistory, mergeAgentHistory } from "./mergeAgentHistory";
import { t } from "../i18n";

type Setter<T> = Dispatch<SetStateAction<T>>;
export type SessionOperation =
  "fork" | "compact" | "rename" | "delete" | "archive" | "restore";
export function useSessionActions({
  engine,
  active,
  deps,
  setSessions,
  setActive,
  setTurns,
}: {
  engine: AgentEngineId;
  active: () => boolean;
  deps: AgentConfigDeps;
  setSessions: Setter<Record<AgentEngineId, AgentSession[]>>;
  setActive: Setter<Record<AgentEngineId, string>>;
  setTurns: Setter<Record<string, AgentTurn[]>>;
}) {
  const [maintaining, setMaintaining] = useState(false);
  const [loadingEarlier, setLoadingEarlier] = useState("");
  const [profile, setProfile] = useState(deps.activeProfileId);
  if (profile !== deps.activeProfileId) {
    setProfile(deps.activeProfileId);
    setMaintaining(false);
    setLoadingEarlier("");
  }
  const failure = (err: unknown) => {
    if (active())
      deps.pushToast({ tone: "danger", title: parseBackendError(err).message });
  };
  const update = (item: AgentSession) =>
    setSessions((prev) => ({
      ...prev,
      [engine]: [item, ...prev[engine].filter((x) => x.id !== item.id)],
    }));
  const selectSession = async (id: string, target = engine) => {
    if (!active()) return false;
    setActive((prev) => ({ ...prev, [target]: id }));
    if (!id || !isWailsDesktop()) return true;
    try {
      const history = await loadAgentHistory(deps.activeProfileId, id, target);
      if (!active()) return false;
      setTurns((prev) => {
        const current = prev[id] ?? [];
        return { ...prev, [id]: mergeAgentHistory(history, current) };
      });
      return true;
    } catch (err) {
      failure(err);
      return false;
    }
  };
  const loadEarlier = async (first: AgentTurn, anchor: () => void) => {
    const { sessionId, id } = first;
    if (
      !first.hasEarlier ||
      loadingEarlier === id ||
      engine !== "omni" ||
      !active()
    )
      return;
    setLoadingEarlier(id);
    try {
      const page = await loadAgentHistory(
        deps.activeProfileId,
        sessionId,
        "omni",
        id,
      );
      if (!active()) return;
      anchor();
      setTurns((prev) => {
        const turns = prev[sessionId];
        if (turns?.[0]?.id !== id) return prev;
        // 等待分页期间可能又收到分片，始终向最新记录之前追加。
        return {
          ...prev,
          [sessionId]: [
            ...page,
            { ...turns[0], hasEarlier: false },
            ...turns.slice(1),
          ],
        };
      });
    } catch (err) {
      failure(err);
    } finally {
      if (active())
        setLoadingEarlier((current) => (current === id ? "" : current));
    }
  };
  const startNewSession = async () => {
    if (!active()) return;
    try {
      const item = await agentApi.createSession(engine);
      if (!active()) return;
      update(item);
      setActive((prev) => ({ ...prev, [engine]: item.id }));
      setTurns((prev) => ({ ...prev, [item.id]: [] }));
    } catch (err) {
      failure(err);
    }
  };
  const manageSession = async (
    item: AgentSession,
    op: SessionOperation,
    title = "",
  ) => {
    if (maintaining || !active()) return false;
    setMaintaining(true);
    try {
      if (op === "delete") {
        await agentApi.deleteSession(item.id);
        if (!active()) return false;
        setSessions((prev) => ({
          ...prev,
          [engine]: prev[engine].filter((x) => x.id !== item.id),
        }));
        setTurns((prev) => {
          const next = { ...prev };
          delete next[item.id];
          return next;
        });
        setActive((prev) =>
          prev[engine] === item.id ? { ...prev, [engine]: "" } : prev,
        );
      } else if (op === "rename") {
        if (isWailsDesktop()) await RenameSession(item.id, title);
        if (active()) update({ ...item, title, updatedAt: Date.now() });
      } else {
        if (!isWailsDesktop()) throw Error(t("codexUi.demo"));
        const result = await ManageCodexSession(item.id, op);
        if (!active()) return false;
        if (op === "archive" || op === "restore") {
          update({ ...result, engine: "codex" });
          if (op === "archive")
            setActive((prev) =>
              prev[engine] === item.id ? { ...prev, [engine]: "" } : prev,
            );
          else await selectSession(item.id);
        } else if (op === "fork") {
          update({ ...result, engine: "codex" });
          await selectSession(result.id);
        } else
          deps.pushToast({ tone: "success", title: t("codexUi.compacted") });
      }
      return true;
    } catch (err) {
      failure(err);
      return false;
    } finally {
      if (active()) setMaintaining(false);
    }
  };
  return {
    selectSession,
    startNewSession,
    manageSession,
    maintaining,
    loadEarlier,
    loadingEarlier,
  };
}
