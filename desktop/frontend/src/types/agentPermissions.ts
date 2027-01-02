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
