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
  McpTransport,
} from "../../../types/mcp";
import { McpCreatedKeyView } from "./McpCreatedKeyView";
import { McpKeyEditorDialog } from "./McpKeyEditorDialog";

type TranslateFn = ReturnType<typeof useI18n>["t"];
export interface McpKeyFormState {
  preset: McpClientPreset;
  name: string;
  transport: McpTransport;
  scopes: McpScope[];
  policy: McpSendPolicy;
  hourlyLimit: string;
  selectedAccounts: string[];
  allAccounts: boolean;
  allowOtp: boolean;
}

export function createInitialKeyForm(
  editing?: McpClientKey,
  initial: McpTransport = "mcp",
): McpKeyFormState {
  const transport = editing?.transport ?? initial;
  const api = transport === "api";
  return {
    preset: editing?.preset ?? (api ? "generic" : "claude_code"),
    name: editing?.name ?? (api ? "HTTP API" : "Claude Code"),
    transport,
    scopes: editing?.scopes.filter(
      (scope) => scope !== "send_mail" || editing.sendPolicy !== "disabled",
    ) ?? ["read_meta"],
    policy: editing?.sendPolicy ?? "approval",
    hourlyLimit: String(editing?.hourlySendLimit ?? 10),
    selectedAccounts: editing?.allowedAccountIds ?? [],
    allAccounts: editing?.allAccounts ?? false,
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

export function McpKeyModal() {
  const { workspace, mcpStore, toastStore } = useApp();
  const mode = mcpStore.keyModalMode;

  useEffect(() => {
    if (!mode.open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        if (
          document.querySelector(
            '.mcp-key-editor [role="combobox"][aria-expanded="true"]',
          )
        )
          return;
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
      initialTransport={mode.transport}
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
