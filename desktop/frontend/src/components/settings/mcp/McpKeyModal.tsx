import { useEffect } from "react";
import { createPortal } from "react-dom";
import type { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type {
  McpClientKey,
  McpClientPreset,
  McpScope,
  McpSendPolicy,
} from "../../../types/mcp";
import { McpCreatedKeyView } from "./McpCreatedKeyView";
import { McpKeyEditorDialog } from "./McpKeyEditorDialog";

type TranslateFn = ReturnType<typeof useI18n>["t"];
export type McpQuickTemplate = "readonly" | "drafts" | "send";

export interface McpKeyFormState {
  preset: McpClientPreset;
  name: string;
  tpl: McpQuickTemplate;
  policy: McpSendPolicy;
  hourlyLimit: string;
  selectedAccounts: string[];
  allowOtp: boolean;
}

export function scopesForTemplate(tpl: McpQuickTemplate): McpScope[] {
  if (tpl === "readonly") return ["read_meta", "read_body"];
  if (tpl === "drafts") return ["read_meta", "read_body", "write_draft"];
  return ["read_meta", "read_body", "write_draft", "send_mail"];
}

export function createInitialKeyForm(editing?: McpClientKey): McpKeyFormState {
  const canSend = Boolean(
    editing?.scopes.includes("send_mail") && editing?.sendPolicy !== "disabled",
  );
  const tpl: McpQuickTemplate = !editing
    ? "send"
    : canSend
      ? "send"
      : editing.scopes.includes("write_draft")
        ? "drafts"
        : "readonly";
  return {
    preset: editing?.preset ?? "claude_code",
    name: editing?.name ?? "Claude Code",
    tpl,
    policy: !editing ? "approval" : canSend ? editing.sendPolicy : "disabled",
    hourlyLimit: String(editing?.hourlySendLimit ?? 10),
    selectedAccounts: editing?.allowedAccountIds ?? [],
    allowOtp: Boolean(editing?.allowOtpPlaintext),
  };
}

export function buildMcpPresets(
  t: TranslateFn,
): Array<[McpClientPreset, string, string]> {
  return [
    ["claude_code", t("mcp.presetClaudeCode"), "Claude Code"],
    ["deepseek", t("mcp.presetDeepSeekShort"), t("mcp.presetDeepSeek")],
    ["codex", t("mcp.presetCodex"), "Codex"],
    ["cursor", t("mcp.presetCursor"), "Cursor"],
    ["openclaw", t("mcp.presetOpenClaw"), "OpenClaw"],
    ["generic", t("mcp.presetGeneric"), t("mcp.presetGeneric")],
  ];
}

export function buildMcpAuthModes(
  t: TranslateFn,
  isDirect: boolean,
  hourlyLimit: string,
): Array<[McpQuickTemplate, string, string]> {
  return [
    ["readonly", t("mcp.modeReadOnlyTitle"), t("mcp.modeReadOnlyDesc")],
    ["drafts", t("mcp.modeDraftsTitle"), t("mcp.modeDraftsDesc")],
    [
      "send",
      isDirect ? t("mcp.modeDirectActiveTitle") : t("mcp.modeSendTitle"),
      isDirect
        ? t("mcp.modeDirectActiveDesc", { limit: Number(hourlyLimit) || 10 })
        : t("mcp.modeSendDesc"),
    ],
  ];
}

export function McpKeyModal() {
  const { workspace, mcpStore, toastStore } = useApp();
  const mode = mcpStore.keyModalMode;

  useEffect(() => {
    if (!mode.open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.preventDefault();
        e.stopPropagation();
        e.stopImmediatePropagation();
        mcpStore.setKeyModalMode({ open: false });
      }
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [mode.open, mcpStore]);

  if (!mode.open || typeof document === "undefined") return null;

  const dialog = mode.created ? (
    <McpCreatedKeyView
      result={mode.created}
      onClose={() => mcpStore.setKeyModalMode({ open: false })}
    />
  ) : (
    <McpKeyEditorDialog
      editing={mode.editing}
      accounts={workspace.accounts}
      onClose={() => mcpStore.setKeyModalMode({ open: false })}
      onError={(err) =>
        toastStore.pushToast({
          tone: "danger",
          title: parseBackendError(err).message,
        })
      }
    />
  );

  return createPortal(dialog, document.body);
}
