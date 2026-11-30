import { useEffect } from "react";
import { createPortal } from "react-dom";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { McpClientKey, McpScope, McpSendPolicy } from "../../../types/mcp";
import { McpCreatedKeyView } from "./McpCreatedKeyView";
import { McpKeyEditorDialog } from "./McpKeyEditorDialog";

export type McpQuickTemplate = "readonly" | "drafts" | "send";

export function scopesForTemplate(tpl: McpQuickTemplate): McpScope[] {
  if (tpl === "readonly") return ["read_meta", "read_body"];
  if (tpl === "drafts") return ["read_meta", "read_body", "write_draft"];
  return ["read_meta", "read_body", "write_draft", "send_mail"];
}

export function resolveInitialTpl(editing?: McpClientKey): McpQuickTemplate {
  if (!editing) return "send";
  if (editing.scopes.includes("send_mail") && editing.sendPolicy !== "disabled")
    return "send";
  return editing.scopes.includes("write_draft") ? "drafts" : "readonly";
}

export function resolveInitialPolicy(editing?: McpClientKey): McpSendPolicy {
  if (!editing) return "approval";
  return editing.scopes.includes("send_mail") ? editing.sendPolicy : "disabled";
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
