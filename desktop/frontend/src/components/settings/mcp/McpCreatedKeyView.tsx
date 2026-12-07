import { useState } from "react";
import { useI18n } from "../../../i18n";
import {
  buildMcpClientSnippet,
  type McpSnippetPreset,
} from "../../../services/backendClient";
import { buildKeySetupExample } from "../../../services/mcpSnippets";
import { useApp } from "../../../state/AppContext";
import type { McpCreateKeyResult } from "../../../types/mcp";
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

  const copyToken = async () => {
    await navigator.clipboard
      ?.writeText(result.plainToken)
      .catch(() => undefined);
    toastStore.pushToast({ tone: "success", title: t("mcp.copiedTokenToast") });
  };

  const copyJson = async () => {
    await navigator.clipboard?.writeText(snippet.json).catch(() => undefined);
    toastStore.pushToast({
      tone: "success",
      title: t(isAPI ? "mcp.copiedApiExample" : "mcp.copiedSnippetToast"),
    });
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
        <div className="mcp-snippet-footer">
          <span className="mcp-editor-status is-warn text-xs truncate">
            <Icon name="shield" size={14} />
            <span className="truncate">{t("mcp.tokenOnceWarn")}</span>
          </span>
          <div className="mcp-editor-actions">
            <button
              type="button"
              className="btn btn-secondary"
              onClick={() => void copyJson()}
            >
              {t(isAPI ? "mcp.copyApiExample" : "mcp.copyJsonBtn")}
            </button>
            <button type="button" className="btn btn-primary" onClick={onClose}>
              {t("mcp.doneBtn")}
            </button>
          </div>
        </div>
      }
    >
      <div className="mcp-snippet-stage">
        <div className="mcp-plain-token-box">
          <div className="row-between" style={{ gap: 8 }}>
            <span className="mcp-field-label">
              {t("mcp.plainTokenBoxLabel")}
            </span>
            <button
              type="button"
              className="mcp-row-btn is-strong"
              onClick={() => void copyToken()}
            >
              {t("mcp.copyTokenOnlyBtn")}
            </button>
          </div>
          <code className="mcp-plain-token-value">{result.plainToken}</code>
        </div>

        {!isAPI && (
          <div className="mcp-snippet-tabs" role="tablist">
            {tabs.map((item) => (
              <button
                key={item.id}
                type="button"
                role="tab"
                aria-selected={tab === item.id}
                className={`mcp-snippet-tab ${tab === item.id ? "is-active" : ""}`}
                onClick={() => setTab(item.id)}
              >
                {item.label}
              </button>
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
    </ModalShell>
  );
}
