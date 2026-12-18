import {
  useState,
  type Dispatch,
  type SetStateAction,
  type RefObject,
} from "react";
import type { AgentTurn, AgentSession, LocalCliEngineId } from "../types/agent";
import { agentApi, parseBackendError } from "../services/backendClient";
import {
  ManageCodexSession,
  RenameSession,
} from "../../bindings/omnimail/services/agentservice";
import { isWailsDesktop } from "./storageHelpers";
import type { AgentConfigDeps } from "./useAgentConfigActions";
import { t } from "../i18n";

type Setter<T> = Dispatch<SetStateAction<T>>;
export type SessionOperation =
  "fork" | "compact" | "rename" | "delete" | "archive" | "restore";
export function useSessionActions({
  engine,
  profileRef,
  deps,
  setSessions,
  setActive,
  setTurns,
}: {
  engine: LocalCliEngineId;
  profileRef: RefObject<string>;
  deps: AgentConfigDeps;
  setSessions: Setter<Record<LocalCliEngineId, AgentSession[]>>;
  setActive: Setter<Record<LocalCliEngineId, string>>;
  setTurns: Setter<Record<string, AgentTurn[]>>;
}) {
  const [maintaining, setMaintaining] = useState(false);
  const failure = (err: unknown) =>
    deps.pushToast({ tone: "danger", title: parseBackendError(err).message });
  const active = () => profileRef.current === deps.activeProfileId;
  const update = (item: AgentSession) =>
    setSessions((prev) => ({
      ...prev,
      [engine]: [item, ...prev[engine].filter((x) => x.id !== item.id)],
    }));
  const selectSession = async (id: string) => {
    setActive((prev) => ({ ...prev, [engine]: id }));
    if (!id || !isWailsDesktop()) return true;
    try {
      const history = await agentApi.getSessionTurns(id);
      if (!active()) return false;
      setTurns((prev) => {
        const current = prev[id] ?? [];
        const existing = new Map(current.map((turn) => [turn.id, turn]));
        const merged = history.map((saved) => {
          const live = existing.get(saved.id);
          existing.delete(saved.id);
          if (!live) return saved;
          return saved.status === "running"
            ? live
            : {
                ...saved,
                progress: saved.progress ?? live.progress,
                errorMessage: live.errorMessage,
                durationMs: live.durationMs,
              };
        });
        return { ...prev, [id]: [...merged, ...existing.values()] };
      });
      return true;
    } catch (err) {
      failure(err);
      return false;
    }
  };
  const startNewSession = async () => {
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
    if (maintaining) return false;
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
      setMaintaining(false);
    }
  };
  return { selectSession, startNewSession, manageSession, maintaining };
}
