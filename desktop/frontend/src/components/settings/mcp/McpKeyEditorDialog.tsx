import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { EmailAccount } from "../../../types/account";
import type {
  McpClientKey,
  McpClientPreset,
  McpSendPolicy,
} from "../../../types/mcp";
import { ModalShell } from "../../common/ModalShell";
import {
  type McpQuickTemplate,
  resolveInitialPolicy,
  resolveInitialTpl,
  scopesForTemplate,
} from "./McpKeyModal";
import { McpPolicyAndScopeFields } from "./McpPolicyAndScopeFields";

export function McpKeyEditorDialog({
  editing,
  accounts,
  onClose,
  onError,
}: {
  editing?: McpClientKey;
  accounts: Array<Pick<EmailAccount, "id" | "name" | "email" | "provider">>;
  onClose: () => void;
  onError: (err: unknown) => void;
}) {
  const { mcpStore } = useApp();
  const { t } = useI18n();
  const [preset, setPreset] = useState<McpClientPreset>(
    editing?.preset ?? "claude_code",
  );
  const [name, setName] = useState(editing?.name ?? "Claude Code");
  const [tpl, setTpl] = useState<McpQuickTemplate>(() =>
    resolveInitialTpl(editing),
  );
  const [policy, setPolicy] = useState<McpSendPolicy>(() =>
    resolveInitialPolicy(editing),
  );
  const [hourlyLimit, setHourlyLimit] = useState(
    String(editing?.hourlySendLimit ?? 10),
  );
  const [selectedAccounts, setSelectedAccounts] = useState<string[]>(
    editing?.allowedAccountIds ?? [],
  );
  const [allowOtp, setAllowOtp] = useState(Boolean(editing?.allowOtpPlaintext));
  const [submitting, setSubmitting] = useState(false);

  const presets: Array<[McpClientPreset, string]> = [
    ["claude_code", t("mcp.presetClaudeCode")],
    ["codex", t("mcp.presetCodex")],
    ["cursor", t("mcp.presetCursor")],
    ["openclaw", t("mcp.presetOpenClaw")],
    ["generic", t("mcp.presetGeneric")],
  ];
  const templates: Array<[McpQuickTemplate, string]> = [
    ["readonly", t("mcp.tplReadOnly")],
    ["drafts", t("mcp.tplReadWrite")],
    ["send", t("mcp.tplSendCapable")],
  ];

  const handleSubmit = async () => {
    const cleanName = name.trim();
    if (!cleanName) return;
    setSubmitting(true);
    try {
      const sendPolicy: McpSendPolicy =
        tpl !== "send"
          ? "disabled"
          : policy === "disabled"
            ? "approval"
            : policy;
      const payload = {
        name: cleanName,
        preset,
        scopes: scopesForTemplate(tpl),
        allowedAccountIds: selectedAccounts,
        sendPolicy,
        hourlySendLimit: Math.min(60, Math.max(1, Number(hourlyLimit) || 10)),
        allowOtpPlaintext: allowOtp,
      };
      if (editing) await mcpStore.updateKey({ id: editing.id, ...payload });
      else await mcpStore.createKey(payload);
    } catch (err) {
      onError(err);
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ModalShell
      heading={
        editing ? t("mcp.modalEditHeading") : t("mcp.modalCreateHeading")
      }
      subtitle={t("mcp.modalCreateSub")}
      maxWidth={640}
      backdropClassName="mcp-key-modal-backdrop"
      onClose={onClose}
      footer={
        <div className="mcp-snippet-footer">
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            onClick={onClose}
          >
            {t("mcp.cancelBtn")}
          </button>
          <button
            type="button"
            className="btn btn-primary btn-sm"
            disabled={submitting || !name.trim()}
            onClick={() => void handleSubmit()}
          >
            {editing ? t("mcp.saveKeySubmitBtn") : t("mcp.createKeySubmitBtn")}
          </button>
        </div>
      }
    >
      <div className="mcp-key-form">
        <div className="mcp-field">
          <span className="mcp-field-label">{t("mcp.presetLabel")}</span>
          <div className="mcp-segmented">
            {presets.map(([id, label]) => (
              <button
                key={id}
                type="button"
                className={`mcp-seg-btn ${preset === id ? "is-active" : ""}`}
                onClick={() => {
                  setPreset(id);
                  if (!editing) setName(label);
                }}
              >
                {label}
              </button>
            ))}
          </div>
        </div>
        <label className="mcp-field">
          <span className="mcp-field-label">{t("mcp.clientNameLabel")}</span>
          <input
            type="text"
            className="input-control"
            value={name}
            placeholder={t("mcp.clientNamePlaceholder")}
            onChange={(e) => setName(e.target.value)}
          />
        </label>
        <div className="mcp-field">
          <span className="mcp-field-label">{t("mcp.quickTemplateLabel")}</span>
          <div className="mcp-segmented">
            {templates.map(([id, label]) => (
              <button
                key={id}
                type="button"
                className={`mcp-seg-btn ${tpl === id ? "is-active" : ""}`}
                onClick={() => {
                  setTpl(id);
                  if (id !== "send") setPolicy("disabled");
                  else if (policy === "disabled") setPolicy("approval");
                }}
              >
                {label}
              </button>
            ))}
          </div>
        </div>
        <McpPolicyAndScopeFields
          policy={policy}
          hourlyLimit={hourlyLimit}
          accounts={accounts}
          selectedAccounts={selectedAccounts}
          allowOtp={allowOtp}
          onPolicy={(next) => {
            setPolicy(next);
            if (next !== "disabled") setTpl("send");
            else if (tpl === "send") setTpl("drafts");
          }}
          onHourlyLimit={setHourlyLimit}
          onToggleAccount={(id, checked) =>
            setSelectedAccounts((prev) =>
              checked ? [...prev, id] : prev.filter((x) => x !== id),
            )
          }
          onClearAccounts={() => setSelectedAccounts([])}
          onAllowOtp={setAllowOtp}
        />
      </div>
    </ModalShell>
  );
}
