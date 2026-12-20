import { buildKeySetupExample } from "../../../services/mcpSnippets";
import { useState } from "react";
import { ImportPlugin } from "../../../../bindings/omnimail/services/mcpservice";
import { useI18n } from "../../../i18n";
import { parseBackendError } from "../../../services/backendClient";
import { useApp } from "../../../state/AppContext";
import type { McpClientKey } from "../../../types/mcp";
import { Button } from "../../ui/button";
import type { PluginTarget } from "./PluginResult";

function LocalConnectionActions({ client }: { client: McpClientKey }) {
  const { t } = useI18n();
  const { toastStore, mcpStore } = useApp();
  const [busy, setBusy] = useState(false);
  const preset = client.preset;
  const importClient = async (target: PluginTarget) => {
    if (busy) return;
    setBusy(true);
    try {
      const installed = await ImportPlugin(client.id, "", target);
      if (target === "generic") {
        try {
          await navigator.clipboard.writeText(installed.config);
        } catch {
          toastStore.pushToast({
            tone: "danger",
            title: t("codexUi.clipboardError"),
          });
          return;
        }
      }
      toastStore.pushToast({
        tone: "success",
        title: t(
          target === "generic" ? "codexUi.copied" : "codexUi.newSession",
        ),
      });
    } catch (err) {
      toastStore.pushToast({
        tone: "danger",
        title: parseBackendError(err).message,
      });
    } finally {
      setBusy(false);
    }
  };
  const disabled = busy || mcpStore.status.paused || !mcpStore.status.running;
  return (
    <>
      {(preset === "codex" || preset === "claude_code") && (
        <Button
          variant="plain"
          className="mcp-row-btn is-strong"
          disabled={disabled}
          onClick={() => void importClient(preset)}
        >
          {t("codexUi.reinstall")}
        </Button>
      )}
      <Button
        variant="plain"
        className="mcp-row-btn"
        disabled={disabled}
        onClick={() => void importClient("generic")}
      >
        {t("mcp.copyConfigBtn")}
      </Button>
    </>
  );
}

export function ConnectionActions({ client: k }: { client: McpClientKey }) {
  const { t } = useI18n();
  const { mcpStore, toastStore } = useApp();
  const handleCopySnippet = async (k: McpClientKey) => {
    const snippet = buildKeySetupExample(k, mcpStore.status.endpointUrl);
    try {
      await navigator.clipboard.writeText(snippet.json);
    } catch {
      toastStore.pushToast({
        tone: "danger",
        title: t("codexUi.clipboardError"),
      });
      return;
    }
    toastStore.pushToast({
      tone: "info",
      title: t(
        k.transport === "api"
          ? "mcp.copiedApiExample"
          : "mcp.copiedSnippetToast",
      ),
    });
  };
  return (
    <>
      {" "}
      {k.localConnection ? (
        <LocalConnectionActions client={k} />
      ) : (
        <Button
          variant="plain"
          className="mcp-row-btn is-strong"
          onClick={() => void handleCopySnippet(k)}
        >
          {t(
            k.transport === "api" ? "mcp.copyApiExample" : "mcp.copyConfigBtn",
          )}
        </Button>
      )}
    </>
  );
}
