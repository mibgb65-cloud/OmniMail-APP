import type { AgentCredentialMode, AgentEngineId } from "./settings";

export type { AgentEngineId };
export type LocalCliEngineId = Exclude<AgentEngineId, "omni">;

export interface AgentModelOption {
  efforts?: string[] | null;
  defaultEffort?: string;
  id: string;
  label: string;
  isDefault?: boolean;
}

export interface AgentEngineStatus {
  id: AgentEngineId;
  builtin?: boolean;
  ready?: boolean;
  preferred?: boolean;
  toolMode?: string;
  name: string;
  protocolLabel: string;
  installed: boolean;
  canAutoInstall?: boolean;
  desktopDetected?: boolean;
  executablePath?: string;
  version?: string;
  authenticated: boolean;
  authMode?: string;
  credentialMode: AgentCredentialMode;
  statusSummary: string;
  errorMessage?: string;
  defaultModel?: string;
  models?: AgentModelOption[];
}

export type { AgentSkillMeta, AgentKnowledgeScan } from "./agentSkills";

export interface AgentSession {
  archived?: boolean;
  id: string;
  engine: AgentEngineId;
  title: string;
  remoteSessionId: string;
  kbDir: string;
  createdAt: number;
  updatedAt: number;
}

export interface AgentToolTraceItem {
  callId?: string;
  toolName: string;
  summary: string;
  status: string;
  durationMs: number;
  draftId?: string;
  approvalId?: string;
}

export interface AgentQuestion {
  id: string;
  header: string;
  question: string;
  isOther: boolean;
  options?: { label: string; description: string }[];
}
export interface CodexProgress {
  omni?:
    | import("../../bindings/omnimail/internal/agentharness/models").OmniProgress
    | null;
  connectionStage?: string;
  questions?: AgentQuestion[];
  requestId?: string;
  plan?: { step: string; status: string }[];
  explanation?: string;
  usage?: {
    inputTokens: number;
    outputTokens: number;
    totalTokens: number;
    cachedInputTokens: number;
    reasoningOutputTokens: number;
  };
  window?: number;
  mcpStatus?: string;
  canSteer: boolean;
}
export interface AgentTurnAttachment {
  id: string;
  name: string;
  mimeType: string;
  isImage: boolean;
}

export interface AgentTurn {
  hasEarlier?: boolean;
  progress?: CodexProgress;
  attachments?: AgentTurnAttachment[];
  id: string;
  sessionId: string;
  role: "user" | "assistant";
  skillId?: string;
  content: string;
  reasoningText?: string;
  toolTraces: AgentToolTraceItem[];
  status:
    | "running"
    | "completed"
    | "interrupted"
    | "failed"
    | "waiting_input"
    | "waiting_permission"
    | "cancelled";
  createdAt: number;
  durationMs?: number;
  errorMessage?: string;
}

export interface SendAgentTurnResult {
  session: AgentSession;
  userTurn: AgentTurn;
  assistantTurn: AgentTurn;
}

export type OmniApprovalMode = "manual" | "auto";

export interface AgentOmniUpload {
  id: string;
  name: string;
  sizeBytes: number;
  sizeText: string;
  mimeType: string;
  isImage: boolean;
}

export interface AgentWorkspaceSnapshot {
  profileId?: string;
  references?: { kind: string; id: string; accountId?: string }[];
  screen: string;
  activeFolder?: string;
  selectedMailId?: string;
  selectedPeerEmail?: string;
  selectedCalendarDate?: string;
}

export interface AgentTurnDeltaEvent {
  profileId: string;
  sessionId: string;
  turnId: string;
  engine: string;
  status: AgentTurn["status"];
  contentDelta?: string;
  contentSnapshot?: string;
  progress?: CodexProgress;
  reasoningDelta?: string;
  remoteSessionId?: string;
  errorMessage?: string;
  durationMs?: number;
}

export interface AgentToolTraceEvent extends AgentToolTraceItem {
  profileId: string;
  sessionId?: string;
  turnId?: string;
  engine: string;
  errorCode?: string;
  createdAt: number;
}

export interface AgentUINavigateEvent {
  requestId?: string;
  accountId?: string;
  expiresAt?: number;
  profileId: string;
  engine: string;
  route: "mail" | "chat" | "calendar" | "contacts";
  folder?: string;
  mailId?: string;
  peerEmail?: string;
  calendarDate?: string;
  calendarView?: "month" | "week" | "agenda";
  searchQuery?: string;
}

export interface AgentUIHighlightEvent {
  profileId: string;
  engine: string;
  mailIds: string[];
  reason: string;
}

export type AgentPermissionDecision = "allow_once" | "allow_session" | "deny";

export interface AgentToolPermissionRequest {
  requestId: string;
  profileId: string;
  sessionId: string;
  turnId: string;
  engine: string;
  toolName: string;
  summary: string;
  detail?: string;
  riskLevel: "normal" | "elevated" | string;
  perCommand?: boolean;
  createdAt: number;
}

export interface AgentToolPermissionResolvedEvent {
  requestId: string;
  profileId: string;
  sessionId: string;
  turnId: string;
  decision: string;
}
