import type {
  AgentSessionDTO,
  AgentTurnDTO,
  EngineStatusDTO,
  KnowledgeScanDTO,
} from "../../bindings/omnimail/internal/agentharness/models";
import type {
  AgentEngineStatus,
  AgentEngineId,
  AgentKnowledgeScan,
  AgentSession,
  AgentTurn,
} from "../types/agent";
import { DEFAULT_AGENT_SKILLS } from "./agentMockData";
export const mapEngine = (raw: EngineStatusDTO): AgentEngineStatus => ({
  id: (raw.id as AgentEngineId) || "codex",
  builtin: raw.builtin,
  ready: raw.ready,
  preferred: raw.preferred,
  toolMode: raw.toolMode,
  name: raw.name,
  protocolLabel: raw.protocolLabel,
  installed: Boolean(raw.installed),
  canAutoInstall: Boolean(raw.canAutoInstall),
  desktopDetected: Boolean(raw.desktopDetected),
  executablePath: raw.executablePath,
  version: raw.version,
  authenticated: Boolean(raw.authenticated),
  authMode: raw.authMode,
  credentialMode:
    raw.credentialMode === "isolated" ? "isolated" : "reuse_local",
  statusSummary: raw.statusSummary,
  errorMessage: raw.errorMessage,
  defaultModel: raw.defaultModel,
  models: raw.models ?? [],
});

export const mapSession = (raw: AgentSessionDTO): AgentSession => ({
  id: raw.id,
  engine: (raw.engine as AgentEngineId) || "codex",
  archived: raw.archived,
  ...(raw.automationId ? { automationId: raw.automationId } : {}),
  title: raw.title,
  remoteSessionId: raw.remoteSessionId,
  kbDir: raw.kbDir,
  createdAt: raw.createdAt,
  updatedAt: raw.updatedAt,
});

export const mapTurn = (raw: AgentTurnDTO): AgentTurn => ({
  id: raw.id,
  hasEarlier: raw.hasEarlier,
  sessionId: raw.sessionId,
  role: raw.role === "user" ? "user" : "assistant",
  skillId: raw.skillId,
  content: raw.content,
  attachments: raw.attachments ?? [],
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
    raw.status === "waiting_input" ||
    raw.status === "cancelled" ||
    raw.status === "waiting_permission" ||
    raw.status === "interrupted" ||
    raw.status === "failed"
      ? raw.status
      : "completed",
  createdAt: raw.createdAt,
});

export const mapKb = (raw: KnowledgeScanDTO): AgentKnowledgeScan => ({
  dir: raw.dir,
  name: raw.name,
  docCount: raw.docCount,
  mdCount: raw.mdCount,
  pdfCount: raw.pdfCount,
  txtCount: raw.txtCount,
  csvCount: raw.csvCount,
  skills: raw.skills?.length ? raw.skills : DEFAULT_AGENT_SKILLS,
});
