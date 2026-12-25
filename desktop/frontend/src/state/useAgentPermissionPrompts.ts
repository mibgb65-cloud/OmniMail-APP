import { useCallback, useEffect, useState } from "react";
import { agentApi } from "../services/backendClient";
import type {
  AgentPermissionDecision,
  AgentToolPermissionRequest,
  AgentToolPermissionResolvedEvent,
} from "../types/agent";
import {
  AGENT_EVENT_PERM_REQUEST,
  AGENT_EVENT_PERM_RESOLVED,
  onAgentEvent,
} from "./agentEventDispatch";

export function useAgentPermissionPrompts(activeProfileId: string) {
  const [state, setState] = useState<{
    profileId: string;
    items: AgentToolPermissionRequest[];
  }>({ profileId: activeProfileId, items: [] });

  if (state.profileId !== activeProfileId) {
    setState({ profileId: activeProfileId, items: [] });
  }

  useEffect(() => {
    if (!activeProfileId) return;
    let cancelled = false;
    void agentApi
      .listPendingToolPermissions?.()
      ?.then((list) => {
        if (!cancelled && list?.length) {
          setState({ profileId: activeProfileId, items: list });
        }
      })
      .catch(() => undefined);

    const offReq = onAgentEvent<AgentToolPermissionRequest>(
      AGENT_EVENT_PERM_REQUEST,
      (ev) => {
        if (
          !ev?.requestId ||
          (ev.profileId && ev.profileId !== activeProfileId)
        )
          return;
        setState((prev) => {
          const base = prev.profileId === activeProfileId ? prev.items : [];
          if (base.some((item) => item.requestId === ev.requestId)) return prev;
          return { profileId: activeProfileId, items: [...base, ev] };
        });
      },
    );
    const offRes = onAgentEvent<AgentToolPermissionResolvedEvent>(
      AGENT_EVENT_PERM_RESOLVED,
      (ev) => {
        if (!ev?.requestId) return;
        setState((prev) => ({
          profileId: prev.profileId,
          items: prev.items.filter((item) => item.requestId !== ev.requestId),
        }));
      },
    );
    return () => {
      cancelled = true;
      offReq();
      offRes();
    };
  }, [activeProfileId]);

  const resolvePermission = useCallback(
    async (requestId: string, decision: AgentPermissionDecision) => {
      setState((prev) => ({
        profileId: prev.profileId,
        items: prev.items.filter((item) => item.requestId !== requestId),
      }));
      await agentApi
        .resolveToolPermission?.(requestId, decision)
        ?.catch(() => undefined);
    },
    [],
  );

  const clearTurnPermissions = useCallback((turnId: string) => {
    setState((prev) => ({
      profileId: prev.profileId,
      items: prev.items.filter((item) => item.turnId !== turnId),
    }));
  }, []);

  return {
    pendingPermissions: state.profileId === activeProfileId ? state.items : [],
    resolvePermission,
    clearTurnPermissions,
  };
}
