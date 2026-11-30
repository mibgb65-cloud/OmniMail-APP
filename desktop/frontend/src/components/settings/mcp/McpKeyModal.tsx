import { useEffect } from "react";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import { McpCreatedKeyView } from "./McpCreatedKeyView";
import { McpKeyEditorDialog } from "./McpKeyEditorDialog";

export function McpKeyModal() {
  const { workspace, mcpStore, toastStore } = useApp();
  const mode = mcpStore.keyModalMode;

  useEffect(() => {
    if (!mode.open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        mcpStore.setKeyModalMode({ open: false });
      }
    };
    window.addEventListener("keydown", onKeyDown, true);
    return () => window.removeEventListener("keydown", onKeyDown, true);
  }, [mode.open, mcpStore]);

  if (!mode.open) return null;
  if (mode.created) {
    return (
      <McpCreatedKeyView
        result={mode.created}
        onClose={() => mcpStore.setKeyModalMode({ open: false })}
      />
    );
  }
  return (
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
}
