import type {
  AuditLogDTO,
  ClientKeyDTO,
  SendApprovalDTO,
} from "../../bindings/omnimail/internal/mcpserver/models";
import * as McpService from "../../bindings/omnimail/services/mcpservice";
import { isWailsDesktop } from "../state/storageHelpers";
import type {
  McpApprovalState,
  McpAuditFilterCategory,
  McpAuditLog,
  McpAuditStatus,
  McpClientKey,
  McpClientPreset,
  McpCreateKeyInput,
  McpCreateKeyResult,
  McpScope,
  McpSendApproval,
  McpSendPolicy,
  McpServerStatus,
  McpUpdateKeyInput,
} from "../types/mcp";
import { buildBrowserMockMcpState } from "./mcpMockState";
import {
  buildMcpClientSnippet,
  normalizeMcpEndpointUrl,
  type McpSnippetPreset,
} from "./mcpSnippets";

export {
  buildMcpClientSnippet,
  normalizeMcpEndpointUrl,
  type McpSnippetPreset,
};

const mock = buildBrowserMockMcpState();

const mapKey = (raw: ClientKeyDTO): McpClientKey => ({
  id: raw.id,
  name: raw.name,
  detectedClient: raw.detectedClient,
  preset: (raw.preset as McpClientPreset) || "generic",
  tokenPrefix: raw.tokenPrefix,
  localConnection: raw.localConnection,
  scopes: (raw.scopes ?? []) as McpScope[],
  allowedAccountIds: raw.allowedAccountIds ?? [],
  allAccounts: raw.allAccounts,
  transport: raw.transport === "api" ? "api" : "mcp",
  sendPolicy: (raw.sendPolicy as McpSendPolicy) || "approval",
  hourlySendLimit: raw.hourlySendLimit || 10,
  allowOtpPlaintext: Boolean(raw.allowOtpPlaintext),
  revokedAt: raw.revokedAt,
  lastUsedAt: raw.lastUsedAt,
  createdAt: raw.createdAt,
  updatedAt: raw.updatedAt,
});

const mapApproval = (raw: SendApprovalDTO): McpSendApproval => ({
  ...raw,
  clientPreset: (raw.clientPreset as McpClientPreset) || "generic",
  to: raw.to ?? [],
  cc: raw.cc ?? [],
  bcc: raw.bcc ?? [],
  state: (raw.state as McpApprovalState) || "pending_approval",
});

const mapLog = (raw: AuditLogDTO): McpAuditLog => ({
  ...raw,
  status: (raw.status as McpAuditStatus) || "allowed",
});

export const mcpApi = {
  async getStatus(): Promise<McpServerStatus> {
    return isWailsDesktop() ? McpService.GetStatus() : { ...mock.status };
  },
  async updateServerConfig(
    enabled: boolean,
    port: number,
  ): Promise<McpServerStatus> {
    if (!isWailsDesktop()) {
      mock.status = {
        ...mock.status,
        enabled,
        paused: enabled ? mock.status.paused : false,
        running: enabled && !mock.status.paused,
        port,
        endpointUrl: normalizeMcpEndpointUrl(port),
      };
      return { ...mock.status };
    }
    return McpService.UpdateServerConfig(enabled, port);
  },
  async setPaused(paused: boolean): Promise<McpServerStatus> {
    if (!isWailsDesktop()) {
      mock.status = {
        ...mock.status,
        paused,
        running: mock.status.enabled && !paused,
      };
      return { ...mock.status };
    }
    return McpService.SetPaused(paused);
  },
  async listClientKeys(): Promise<McpClientKey[]> {
    if (!isWailsDesktop()) return [...mock.keys];
    return (await McpService.ListClientKeys())?.map(mapKey) ?? [];
  },
  async createClientKey(input: McpCreateKeyInput): Promise<McpCreateKeyResult> {
    if (!isWailsDesktop()) {
      const client: McpClientKey = {
        id: `mcpcli-${Date.now()}`,
        ...input,
        tokenPrefix: "om_mcp_a1b2***f9e0",
        createdAt: Date.now(),
        updatedAt: Date.now(),
      };
      mock.keys = [client, ...mock.keys];
      return {
        client,
        plainToken: "om_mcp_personal.a1b2c3d4e5f60718293a4b5c6d7e8f90f9e0",
        endpointUrl:
          input.transport === "api"
            ? mock.status.endpointUrl.replace(/\/mcp$/, "/api/v1")
            : mock.status.endpointUrl,
      };
    }
    const res = await McpService.CreateClientKey(input);
    return { ...res, client: mapKey(res.client) };
  },
  async updateClientKey(input: McpUpdateKeyInput): Promise<McpClientKey> {
    if (!isWailsDesktop()) {
      mock.keys = mock.keys.map((k) =>
        k.id === input.id ? { ...k, ...input, updatedAt: Date.now() } : k,
      );
      return mock.keys.find((k) => k.id === input.id)!;
    }
    return mapKey(await McpService.UpdateClientKey(input));
  },
  async revokeClientKey(id: string): Promise<void> {
    if (!isWailsDesktop()) {
      mock.keys = mock.keys.filter((k) => k.id !== id);
      return;
    }
    await McpService.RevokeClientKey(id);
  },
  async listPendingApprovals(): Promise<McpSendApproval[]> {
    if (!isWailsDesktop()) return [...mock.approvals];
    return (await McpService.ListPendingApprovals())?.map(mapApproval) ?? [];
  },
  async approveSendRequest(approvalId: string): Promise<McpSendApproval> {
    if (!isWailsDesktop()) {
      const hit = mock.approvals.find((a) => a.id === approvalId)!;
      mock.approvals = mock.approvals.filter((a) => a.id !== approvalId);
      return { ...hit, state: "approved" };
    }
    return mapApproval(await McpService.ApproveSendRequest(approvalId));
  },
  async openApprovalInCompose(approvalId: string): Promise<string> {
    if (!isWailsDesktop()) {
      const hit = mock.approvals.find((a) => a.id === approvalId);
      mock.approvals = mock.approvals.filter((a) => a.id !== approvalId);
      return hit?.draftId ?? "";
    }
    return McpService.OpenApprovalInCompose(approvalId);
  },
  async rejectSendRequest(approvalId: string): Promise<void> {
    if (!isWailsDesktop()) {
      mock.approvals = mock.approvals.filter((a) => a.id !== approvalId);
      return;
    }
    await McpService.RejectSendRequest(approvalId);
  },
  async listAuditLogs(
    category: McpAuditFilterCategory = "all",
    limit = 80,
  ): Promise<McpAuditLog[]> {
    if (!isWailsDesktop()) {
      if (category === "pending_approval")
        return mock.logs.filter((l) => l.status === "pending_approval");
      if (category === "blocked")
        return mock.logs.filter(
          (l) =>
            l.status === "blocked_sensitive" ||
            l.status === "denied" ||
            l.status === "redacted",
        );
      return [...mock.logs];
    }
    return (
      (await McpService.ListAuditLogs({ category, limit }))?.map(mapLog) ?? []
    );
  },
  async clearAuditLogs(): Promise<void> {
    if (!isWailsDesktop()) {
      mock.logs = [];
      return;
    }
    await McpService.ClearAuditLogs();
  },
};
