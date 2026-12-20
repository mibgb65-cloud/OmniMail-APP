import { Button } from "../../ui/button";
import { useState } from "react";
import { useI18n } from "../../../i18n";
import {
  buildMcpClientSnippet,
  type McpSnippetPreset,
} from "../../../services/backendClient";
import { buildKeySetupExample } from "../../../services/mcpSnippets";
import { useApp } from "../../../state/AppContext";
import type { McpCreateKeyResult } from "../../../types/mcp";
import { isWailsDesktop } from "../../../state/storageHelpers";
import {
  importPlugin,
  type ImportedPlugin,
  PluginResult,
} from "./PluginResult";
import { Icon } from "../../common/Icon";
import { ModalShell } from "../../common/ModalShell";

export function McpCreatedKeyView({
  result,
  onClose,
}: {
  result: McpCreateKeyResult;
  onClose: () => void;
}) {
  const { toastStore } = useApp();
  const { t } = useI18n();
  const initialTab: McpSnippetPreset =
    result.client.preset === "codex" ||
    result.client.preset === "cursor" ||
    result.client.preset === "claude_code" ||
    result.client.preset === "deepseek"
      ? result.client.preset
      : "generic";
  const [tab, setTab] = useState<McpSnippetPreset>(initialTab);
  const isAPI = result.client.transport === "api";
  const snippet = isAPI
    ? buildKeySetupExample(result.client, result.endpointUrl)
    : buildMcpClientSnippet(tab, result.endpointUrl, result.plainToken);

  const [plugin, setPlugin] = useState<ImportedPlugin>();
  const [installing, setInstalling] = useState(false);
  const connect = async () => {
    if (installing) return;
    setInstalling(true);
    try {
      setPlugin(
        await importPlugin(
          result,
          tab === "codex" || tab === "claude_code" ? tab : "generic",
        ),
      );
    } catch (error) {
      toastStore.pushToast({ tone: "danger", title: String(error) });
    } finally {
      setInstalling(false);
    }
  };
  const copy = async (value: string, success: string) => {
    try {
      await navigator.clipboard.writeText(value);
      toastStore.pushToast({ tone: "success", title: success });
    } catch {
      toastStore.pushToast({ tone: "warning", title: t("codexUi.copyFailed") });
    }
  };
  const tabs: Array<{ id: McpSnippetPreset; label: string }> = [
    { id: "claude_code", label: t("mcp.presetClaudeCode") },
    { id: "deepseek", label: t("mcp.presetDeepSeek") },
    { id: "codex", label: t("mcp.presetCodex") },
    { id: "cursor", label: t("mcp.presetCursor") },
    { id: "generic", label: t("mcp.snippetGenericTab") },
  ];

  return (
    <ModalShell
      heading={t("mcp.modalCreatedHeading")}
      subtitle={t("mcp.modalCreatedSub")}
      maxWidth={600}
      cardClassName="mcp-created-dialog"
      backdropClassName="mcp-key-modal-backdrop"
      onClose={onClose}
      badge={
        <span className="mcp-tag is-success">
          {t("mcp.boundWorkspacePill")}
        </span>
      }
      headerRight={
        <span className="mcp-tag is-neutral">
          {t(isAPI ? "mcp.transportApi" : "mcp.transportMcp")}
        </span>
      }
      footer={
        !plugin && (
          <div className="mcp-snippet-footer">
            <span className="mcp-editor-status is-warn text-xs truncate">
              <Icon name="shield" size={14} />
              <span className="truncate">{t("mcp.tokenOnceWarn")}</span>
            </span>
            <div className="mcp-editor-actions">
              <Button
                variant="secondary"
                onClick={() =>
                  void copy(
                    snippet.json,
                    t(
                      isAPI ? "mcp.copiedApiExample" : "mcp.copiedSnippetToast",
                    ),
                  )
                }
              >
                {t(
                  isAPI
                    ? "mcp.copyApiExample"
                    : tab === "codex"
                      ? "mcp.copyConfigBtn"
                      : "mcp.copyJsonBtn",
                )}
              </Button>
              <Button onClick={onClose}>{t("mcp.doneBtn")}</Button>
            </div>
          </div>
        )
      }
    >
      {plugin ? (
        <PluginResult result={plugin} onDone={onClose} />
      ) : (
        <div className="mcp-snippet-stage">
          {!isAPI && isWailsDesktop() && (
            <Button disabled={installing} onClick={() => void connect()}>
              {installing
                ? t("codexUi.installing")
                : tab === "codex"
                  ? t("codexUi.codexInstall")
                  : tab === "claude_code"
                    ? t("codexUi.claudeInstall")
                    : t("codexUi.generic")}
            </Button>
          )}
          <div className="mcp-plain-token-box">
            <div className="row-between" style={{ gap: 8 }}>
              <span className="mcp-field-label">
                {t("mcp.plainTokenBoxLabel")}
              </span>
              <Button
                variant="plain"
                className="mcp-row-btn is-strong"
                onClick={() =>
                  void copy(result.plainToken, t("mcp.copiedTokenToast"))
                }
              >
                {t("mcp.copyTokenOnlyBtn")}
              </Button>
            </div>
            <code className="mcp-plain-token-value">{result.plainToken}</code>
          </div>

          {!isAPI && (
            <div className="mcp-snippet-tabs" role="tablist">
              {tabs.map((item) => (
                <Button
                  variant="plain"
                  key={item.id}
                  role="tab"
                  aria-selected={tab === item.id}
                  className={`mcp-snippet-tab ${tab === item.id ? "is-active" : ""}`}
                  onClick={() => setTab(item.id)}
                >
                  {item.label}
                </Button>
              ))}
            </div>
          )}
          <pre className="mcp-code-block">
            {snippet.comment && (
              <span className="mcp-code-comment">
                {snippet.comment}
                {"\n"}
              </span>
            )}
            <code>{snippet.json}</code>
          </pre>
        </div>
      )}
    </ModalShell>
  );
}
