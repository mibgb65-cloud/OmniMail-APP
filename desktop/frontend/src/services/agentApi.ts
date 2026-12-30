import { mapEngine, mapSession, mapTurn, mapKb } from "./agentMapping";
import { OpenExternalURL } from "../../bindings/omnimail/desktopservice";
import * as AgentService from "../../bindings/omnimail/services/agentservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type { NotificationMailIntent } from "../state/notificationMailIntent";
import type {
  AgentEngineStatus,
  AgentKnowledgeScan,
  AgentOmniUpload,
  AgentPermissionDecision,
  AgentSession,
  AgentToolPermissionRequest,
  AgentTurn,
  OmniApprovalMode,
  AgentWorkspaceSnapshot,
  AgentEngineId,
  SendAgentTurnResult,
} from "../types/agent";
import {
  buildMockTurnResult,
  DEFAULT_AGENT_SKILLS,
  emptyKnowledgeScan,
  MOCK_AGENT_ENGINES,
} from "./agentMockData";

export const agentApi = {
  defaultSkills: DEFAULT_AGENT_SKILLS,
  async probeEngines(): Promise<AgentEngineStatus[]> {
    if (!isWailsDesktop())
      return MOCK_AGENT_ENGINES.map((item) => ({ ...item }));
    return (await AgentService.ProbeEngines())?.map(mapEngine) ?? [];
  },
  async startEngineLogin(
    engine: AgentEngineId,
  ): Promise<{ loginId: string; engine: string }> {
    if (!isWailsDesktop()) return { loginId: `mock-${Date.now()}`, engine };
    return AgentService.StartEngineLogin(engine);
  },
  async cancelEngineLogin(loginId: string): Promise<void> {
    if (!isWailsDesktop()) return;
    await AgentService.CancelEngineLogin(loginId);
  },
  async openExternalUrl(url: string): Promise<void> {
    if (!isWailsDesktop()) {
      window.open(url, "_blank", "noopener,noreferrer");
      return;
    }
    await OpenExternalURL(url);
  },
  async inspectKnowledgeDirectory(): Promise<AgentKnowledgeScan> {
    if (!isWailsDesktop()) return emptyKnowledgeScan();
    return mapKb(await AgentService.InspectKnowledgeDirectory());
  },
  async pickKnowledgeDirectory(): Promise<AgentKnowledgeScan> {
    if (!isWailsDesktop()) {
      return {
        ...emptyKnowledgeScan(),
        dir: "D:/Docs/2026-企业报价与SLA",
        name: "2026-企业报价与SLA",
        docCount: 18,
      };
    }
    return mapKb(await AgentService.PickKnowledgeDirectory());
  },
  async pickOmniUploads(): Promise<AgentOmniUpload[]> {
    if (!isWailsDesktop()) return [];
    return (await AgentService.PickOmniUploads()) ?? [];
  },
  async pickOmniImages(): Promise<AgentOmniUpload[]> {
    if (!isWailsDesktop()) return [];
    return (await AgentService.PickOmniImages()) ?? [];
  },
  async stageOmniUploads(paths: string[]): Promise<AgentOmniUpload[]> {
    if (!isWailsDesktop() || paths.length === 0) return [];
    return (await AgentService.StageOmniUploads(paths)) ?? [];
  },
  async listSessions(engine: AgentEngineId): Promise<AgentSession[]> {
    if (!isWailsDesktop()) return [];
    return (await AgentService.ListSessions(engine))?.map(mapSession) ?? [];
  },
  async createSession(engine: AgentEngineId): Promise<AgentSession> {
    if (!isWailsDesktop()) {
      const now = Date.now();
      return {
        id: `agsess-${now}`,
        engine,
        title: "新建智能体会话",
        remoteSessionId: "",
        kbDir: "",
        createdAt: now,
        updatedAt: now,
      };
    }
    return mapSession(await AgentService.CreateSession(engine));
  },
  async getSessionTurns(
    sessionId: string,
    engine?: AgentEngineId,
    beforeId = "",
  ): Promise<AgentTurn[]> {
    if (!isWailsDesktop()) return [];
    const turns =
      engine === "omni"
        ? await AgentService.GetOmniHistory(sessionId, beforeId)
        : await AgentService.GetSessionTurns(sessionId);
    return turns?.map(mapTurn) ?? [];
  },
  async deleteSession(sessionId: string): Promise<void> {
    if (!isWailsDesktop()) return;
    await AgentService.DeleteSession(sessionId);
  },
  async sendTurn(input: {
    submissionId?: string;
    approvalMode?: OmniApprovalMode;
    includeChat?: boolean;
    sessionId: string;
    engine: AgentEngineId;
    model?: string;
    effort?: string;
    prompt: string;
    skillId?: string;
    workspaceContext?: AgentWorkspaceSnapshot;
    pinWorkspace?: boolean;
  }): Promise<SendAgentTurnResult> {
    if (!isWailsDesktop()) return buildMockTurnResult(input);
    const res = await AgentService.SendTurn(input);
    return {
      session: mapSession(res.session),
      userTurn: mapTurn(res.userTurn),
      assistantTurn: mapTurn(res.assistantTurn),
    };
  },
  async cancelTurn(turnId: string): Promise<void> {
    if (!isWailsDesktop()) return;
    await AgentService.CancelTurn(turnId);
  },
  async confirmMailNavigation(
    requestId: string,
    target: NotificationMailIntent,
    opened: boolean,
  ) {
    if (isWailsDesktop())
      await AgentService.ConfirmMailNavigation(requestId, target, opened);
  },
  async syncWorkspaceContext(snapshot: AgentWorkspaceSnapshot): Promise<void> {
    if (!isWailsDesktop()) return;
    await AgentService.SyncWorkspaceContext(snapshot);
  },
  async resolveToolPermission(
    requestId: string,
    decision: AgentPermissionDecision,
  ): Promise<void> {
    if (!isWailsDesktop()) return;
    await AgentService.ResolveToolPermission(requestId, decision);
  },
  async listPendingToolPermissions(): Promise<AgentToolPermissionRequest[]> {
    if (!isWailsDesktop()) return [];
    return (await AgentService.ListPendingToolPermissions()) ?? [];
  },
};
