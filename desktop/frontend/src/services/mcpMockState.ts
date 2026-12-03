import type {
  McpClientKey,
  McpSendApproval,
  McpServerStatus,
  McpAuditLog,
} from "../types/mcp";

export function buildBrowserMockMcpState(): {
  status: McpServerStatus;
  keys: McpClientKey[];
  approvals: McpSendApproval[];
  logs: McpAuditLog[];
} {
  const now = Date.now();
  return {
    status: {
      enabled: true,
      paused: false,
      running: true,
      port: 42891,
      endpointUrl: "http://127.0.0.1:42891/mcp",
      activeProfileId: "personal",
      activeProfileName: "个人工作空间",
      profileLocked: false,
      activeClientCount: 2,
      todayCallCount: 38,
      pendingApprovalCount: 1,
      hardBlockedTodayCount: 2,
      guardedTodayCount: 3,
    },
    keys: [
      {
        id: "mcpcli-demo-1",
        name: "Claude Code (主力写信)",
        preset: "claude_code",
        tokenPrefix: "om_mcp_8f3a***92c4",
        scopes: ["read_meta", "read_body", "write_draft", "send_mail"],
        allowedAccountIds: [],
        allAccounts: true,
        transport: "mcp",
        sendPolicy: "approval",
        hourlySendLimit: 10,
        allowOtpPlaintext: false,
        lastUsedAt: now - 120_000,
        createdAt: now - 86_400_000,
        updatedAt: now - 120_000,
      },
      {
        id: "mcpcli-demo-2",
        name: "OpenClaw 自动化日报",
        preset: "openclaw",
        tokenPrefix: "om_mcp_4c1d***77b1",
        scopes: ["read_meta", "read_body", "write_draft", "send_mail"],
        allowedAccountIds: [],
        allAccounts: true,
        transport: "mcp",
        sendPolicy: "direct_controlled",
        hourlySendLimit: 10,
        allowOtpPlaintext: false,
        lastUsedAt: now - 1_080_000,
        createdAt: now - 172_800_000,
        updatedAt: now - 1_080_000,
      },
    ],
    approvals: [
      {
        id: "mcpapr-demo-1",
        clientId: "mcpcli-demo-1",
        clientName: "Claude Code",
        clientPreset: "claude_code",
        draftId: "draft-demo-1",
        accountId: "acc-gmail",
        fromEmail: "alex@company.com",
        providerLabel: "企业邮箱",
        to: ["sarah.chen@partner.io"],
        cc: ["ops@company.com"],
        bcc: [],
        subject: "Re: Q4 商务合同与续约排期确认",
        bodyPreview:
          "Sarah 你好，附件中的修订条款我们已全部确认无误。如果法务团队可在本周三前完成签章，我们这边将按原定计划于下周一正式启动上线对接。",
        state: "pending_approval",
        createdAt: now - 18_000,
        expiresAt: now + 582_000,
      },
    ],
    logs: [
      {
        id: "mcplog-demo-1",
        clientId: "mcpcli-demo-1",
        clientName: "Claude Code",
        toolName: "send_draft",
        targetSummary: "Re: Q4 商务合同与续约排期确认 → sarah.chen@partner.io",
        status: "pending_approval",
        approvalId: "mcpapr-demo-1",
        createdAt: now - 18_000,
      },
      {
        id: "mcplog-demo-2",
        clientId: "mcpcli-demo-2",
        clientName: "OpenClaw",
        toolName: "get_thread",
        targetSummary:
          "命中高危钓鱼/垃圾箱硬拦截规则 (ERR_MCP_SENSITIVE_BLOCKED)",
        status: "blocked_sensitive",
        errorCode: "ERR_MCP_SENSITIVE_BLOCKED",
        createdAt: now - 640_000,
      },
      {
        id: "mcplog-demo-3",
        clientId: "mcpcli-demo-1",
        clientName: "Claude Code",
        toolName: "get_thread",
        targetSummary: "安全登录提醒 · 验证码自动替换为 [REDACTED_CODE]",
        status: "redacted",
        createdAt: now - 1_800_000,
      },
    ],
  };
}
