export type McpClientPreset =
  "claude_code" | "deepseek" | "codex" | "cursor" | "openclaw" | "generic";

export type McpScope =
  | "read_meta"
  | "read_body"
  | "read_attachments"
  | "read_knowledge"
  | "read_business"
  | "write_draft"
  | "send_mail"
  | "read_contacts"
  | "read_folders"
  | "ui_control"
  | "propose_automation"
  | "run_automation"
  | "read_calendar"
  | "write_calendar"
  | "manage_mail"
  | "manage_settings";

export type McpTransport = "mcp" | "api";

export type McpSendPolicy = "disabled" | "approval" | "direct_controlled";

export type McpApprovalState =
  | "pending_approval"
  | "approved"
  | "opened_in_compose"
  | "rejected"
  | "expired";

export type McpAuditStatus =
  | "allowed"
  | "redacted"
  | "pending_approval"
  | "blocked_sensitive"
  | "denied"
  | "error";

export type McpAuditFilterCategory = "all" | "pending_approval" | "blocked";

export interface McpServerStatus {
  enabled: boolean;
  paused: boolean;
  running: boolean;
  port: number;
  endpointUrl: string;
  activeProfileId: string;
  activeProfileName: string;
  profileLocked: boolean;
  activeClientCount: number;
  todayCallCount: number;
  pendingApprovalCount: number;
  hardBlockedTodayCount: number;
  guardedTodayCount: number;
  lastError?: string;
  errorCode?: string;
}

export interface McpClientKey {
  id: string;
  name: string;
  detectedClient?: string;
  preset: McpClientPreset;
  tokenPrefix: string;
  localConnection?: boolean;
  scopes: McpScope[];
  allowedAccountIds: string[];
  allAccounts: boolean;
  transport: McpTransport;
  sendPolicy: McpSendPolicy;
  hourlySendLimit: number;
  allowOtpPlaintext: boolean;
  revokedAt?: number;
  lastUsedAt?: number;
  createdAt: number;
  updatedAt: number;
}

export interface McpCreateKeyInput {
  name: string;
  preset: McpClientPreset;
  scopes: McpScope[];
  allowedAccountIds: string[];
  allAccounts: boolean;
  transport: McpTransport;
  sendPolicy: McpSendPolicy;
  hourlySendLimit: number;
  allowOtpPlaintext: boolean;
}

export interface McpUpdateKeyInput extends Omit<
  McpCreateKeyInput,
  "transport"
> {
  id: string;
}

export interface McpCreateKeyResult {
  client: McpClientKey;
  plainToken: string;
  endpointUrl: string;
}

export interface McpSendApproval {
  id: string;
  clientId: string;
  clientName: string;
  clientPreset: McpClientPreset;
  draftId: string;
  accountId: string;
  fromEmail: string;
  providerLabel: string;
  to: string[];
  cc: string[];
  bcc: string[];
  subject: string;
  bodyPreview: string;
  state: McpApprovalState;
  outboxJobId?: string;
  createdAt: number;
  expiresAt: number;
  resolvedAt?: number;
}

export interface McpAuditLog {
  internalAgent?: boolean;
  id: string;
  clientId: string;
  clientName: string;
  toolName: string;
  targetSummary: string;
  status: McpAuditStatus;
  errorCode?: string;
  draftId?: string;
  approvalId?: string;
  createdAt: number;
}
