import type {
  AgentSessionDTO,
  AgentTurnDTO,
  EngineStatusDTO,
  KnowledgeScanDTO,
} from "../../bindings/omnimail/internal/agentharness/models";
import { OpenExternalURL } from "../../bindings/omnimail/desktopservice";
import * as AgentService from "../../bindings/omnimail/services/agentservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type {
  AgentEngineStatus,
  AgentKnowledgeScan,
  AgentPermissionDecision,
  AgentSession,
  AgentToolPermissionRequest,
  AgentTurn,
  AgentWorkspaceSnapshot,
  LocalCliEngineId,
  SendAgentTurnResult,
} from "../types/agent";
import {
  buildMockTurnResult,
  DEFAULT_AGENT_SKILLS,
  emptyKnowledgeScan,
  MOCK_AGENT_ENGINES,
} from "./agentMockData";

const mapEngine = (raw: EngineStatusDTO): AgentEngineStatus => ({
  id: (raw.id as LocalCliEngineId) || "codex",
  name: raw.name,
  protocolLabel: raw.protocolLabel,
  installed: Boolean(raw.installed),
  canAutoInstall: Boolean(raw.canAutoInstall),
  desktopDetected: Boolean(raw.desktopDetected),
  executablePath: raw.executablePath,
  version: raw.version,
  authenticated: Boolean(raw.authenticated),
  credentialMode:
    raw.credentialMode === "isolated" ? "isolated" : "reuse_local",
  statusSummary: raw.statusSummary,
  errorMessage: raw.errorMessage,
  defaultModel: raw.defaultModel,
  models: raw.models ?? [],
});

const mapSession = (raw: AgentSessionDTO): AgentSession => ({
  id: raw.id,
  engine: (raw.engine as LocalCliEngineId) || "codex",
  archived: raw.archived,
  title: raw.title,
  remoteSessionId: raw.remoteSessionId,
  kbDir: raw.kbDir,
  createdAt: raw.createdAt,
  updatedAt: raw.updatedAt,
});

const mapTurn = (raw: AgentTurnDTO): AgentTurn => ({
  id: raw.id,
  sessionId: raw.sessionId,
  role: raw.role === "user" ? "user" : "assistant",
  skillId: raw.skillId,
  content: raw.content,
  progress: raw.progress
    ? {
        ...raw.progress,
        questions: undefined,
        plan: raw.progress.plan ?? undefined,
        usage: raw.progress.usage ?? undefined,
      }
    : undefined,
  reasoningText: raw.reasoningText,
  toolTraces: raw.toolTraces ?? [],
  status:
    raw.status === "running" ||
    raw.status === "interrupted" ||
    raw.status === "failed"
      ? raw.status
      : "completed",
  createdAt: raw.createdAt,
});

const mapKb = (raw: KnowledgeScanDTO): AgentKnowledgeScan => ({
  dir: raw.dir,
  name: raw.name,
  docCount: raw.docCount,
  mdCount: raw.mdCount,
  pdfCount: raw.pdfCount,
  txtCount: raw.txtCount,
  csvCount: raw.csvCount,
  skills: raw.skills?.length ? raw.skills : DEFAULT_AGENT_SKILLS,
});

export const agentApi = {
  defaultSkills: DEFAULT_AGENT_SKILLS,
  async probeEngines(): Promise<AgentEngineStatus[]> {
    if (!isWailsDesktop())
      return MOCK_AGENT_ENGINES.map((item) => ({ ...item }));
    return (await AgentService.ProbeEngines())?.map(mapEngine) ?? [];
  },
  async startEngineLogin(
    engine: LocalCliEngineId,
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
  async listSessions(engine: LocalCliEngineId): Promise<AgentSession[]> {
    if (!isWailsDesktop()) return [];
    return (await AgentService.ListSessions(engine))?.map(mapSession) ?? [];
  },
  async createSession(engine: LocalCliEngineId): Promise<AgentSession> {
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
  async getSessionTurns(sessionId: string): Promise<AgentTurn[]> {
    if (!isWailsDesktop()) return [];
    return (await AgentService.GetSessionTurns(sessionId))?.map(mapTurn) ?? [];
  },
  async deleteSession(sessionId: string): Promise<void> {
    if (!isWailsDesktop()) return;
    await AgentService.DeleteSession(sessionId);
  },
  async sendTurn(input: {
    sessionId: string;
    engine: LocalCliEngineId;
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
