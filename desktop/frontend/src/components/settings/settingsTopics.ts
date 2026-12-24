import { getAiProviders } from "./ai/providerOptions";
import type { TranslationKey } from "../../i18n";
import type { AiSettingsSection, McpSettingsSection } from "../../types/ui";
export type { McpSettingsSection } from "../../types/ui";

type Translate = (key: TranslationKey) => string;

export function aiTopics(t: Translate) {
  return {
    model: [
      t("settings.aiByokSection"),
      t("settings.aiAutoSummarizeTitle"),
      t("settings.aiProviderLabel"),
      t("settings.aiApiKeyLabel"),
      "Omni AI",
      ...getAiProviders(t).map((provider) => provider.label),
      t("settings.aiConnectionHeading"),
      t("settings.aiMailHeading"),
      "自动摘要",
      "Auto summary",
      "API Key",
      "AI model",
    ],
    memory: [
      t("settings.aiPersonalMemory"),
      t("settings.aiShareChatHistory"),
      t("settings.aiMemoryTab"),
      t("omni.history"),
      t("settings.historyHeading"),
      "Preferences",
      "记忆",
      "偏好",
    ],
    sharing: [
      t("settings.aiPrivacyTab"),
      t("settings.aiConsentHeading"),
      t("settings.aiSharingTitle"),
      t("settings.aiConfirmEachTimeTitle"),
      t("settings.aiSharingNames"),
      t("settings.aiShareSenderAndAttachments"),
      t("settings.aiShareSenderName"),
      t("settings.aiShareRecipientNames"),
      t("settings.aiShareCcNames"),
      t("settings.aiShareSentAt"),
      t("settings.aiSharePriority"),
      "Sharing",
    ],
    agents: [
      t("settings.aiAgentsTab"),
      t("settings.agentGroup"),
      t("agentCopilot.settingsCredLabel"),
      t("agentCopilot.settingsKbTitle"),
      "Codex",
      "WorkBuddy",
      "CodeBuddy",
      "Antigravity",
      "Claude Code",
    ],
    otp: [
      t("settings.otpGroup"),
      t("settings.otpEngineHeading"),
      t("settings.otpActionHeading"),
      "OTP",
      "验证码",
      "Clairic",
      "Cloudflare",
    ],
  } satisfies Record<AiSettingsSection, string[]>;
}

export function mcpTopics(t: Translate) {
  return {
    keys: [
      t("access.external"),
      "MCP",
      "HTTP API",
      t("mcp.clientsSectionTitle"),
      t("access.details"),
      "密钥与权限",
      t("mcp.newKeyPrimaryBtn"),
      t("mcp.authModeLabel"),
      "Access keys",
      "授权",
    ],
    internal: [
      t("access.internal"),
      t("access.filterLabel"),
      t("access.sidebar"),
      t("access.background"),
      t("access.showDetails"),
      t("access.search"),
      "Built-in",
    ],
    connect: [
      t("codexUi.fast"),
      t("settings.mcpTargetHeading"),
      t("codexUi.account"),
      t("codexUi.permission"),
      t("mcp.otherSetup"),
      t("codexUi.createApiKey"),
      t("codexUi.createMcpKey"),
      "Codex",
      "Claude Code",
    ],
    service: [
      t("mcp.serviceTab"),
      t("settings.mcpServiceHeading"),
      t("mcp.portLabel"),
      t("mcp.endpointRowTitle"),
      "HTTP API",
      "localhost",
    ],
    activity: [
      t("mcp.auditSectionTitle"),
      t("settings.mcpAuditHeading"),
      t("mcp.goToApproveBtn"),
      "日志",
      "Logs",
    ],
  } satisfies Record<McpSettingsSection, string[]>;
}
export function findSection<Id extends string>(
  query: string,
  topics: Record<Id, string[]>,
): Id {
  const needle = query.trim().toLowerCase();
  const sections = Object.keys(topics) as Id[];
  return (
    sections.find((section) =>
      topics[section].some((term) => term.toLowerCase().includes(needle)),
    ) ?? sections[0]
  );
}
