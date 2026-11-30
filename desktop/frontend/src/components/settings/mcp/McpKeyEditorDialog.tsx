import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type {
  McpClientKey,
  McpClientPreset,
  McpScope,
  McpSendPolicy,
} from "../../../types/mcp";
import { ModalShell } from "../../common/ModalShell";
import { McpPolicyAndScopeFields } from "./McpPolicyAndScopeFields";

type QuickTemplate = "readonly" | "drafts" | "send";

function scopesForTemplate(tpl: QuickTemplate): McpScope[] {
  if (tpl === "readonly") return ["read_meta", "read_body"];
  if (tpl === "drafts") return ["read_meta", "read_body", "write_draft"];
  return ["read_meta", "read_body", "write_draft", "send_mail"];
}

export function McpKeyEditorDialog({
  editing,
  accounts,
  onClose,
  onError,
}: {
  editing?: McpClientKey;
  accounts: Array<{ id: string; name: string; email: string }>;
  onClose: () => void;
  onError: (err: unknown) => void;
}) {
  const { mcpStore } = useApp();
  const { t } = useI18n();
  const [preset, setPreset] = useState<McpClientPreset>(
    editing?.preset ?? "claude_code",
  );
  const [name, setName] = useState(editing?.name ?? "Claude Code");
  const [tpl, setTpl] = useState<QuickTemplate>(() => {
    if (!editing) return "drafts";
    if (
      editing.scopes.includes("send_mail") &&
      editing.sendPolicy !== "disabled"
    )
      return "send";
    return editing.scopes.includes("write_draft") ? "drafts" : "readonly";
  });
  const [policy, setPolicy] = useState<McpSendPolicy>(
    editing?.sendPolicy ?? "approval",
  );
  const [hourlyLimit, setHourlyLimit] = useState(
    String(editing?.hourlySendLimit ?? 10),
  );
  const [selectedAccounts, setSelectedAccounts] = useState<string[]>(
    editing?.allowedAccountIds ?? [],
  );
  const [allowOtp, setAllowOtp] = useState(Boolean(editing?.allowOtpPlaintext));
  const [submitting, setSubmitting] = useState(false);

  const presets: Array<{ id: McpClientPreset; label: string }> = [
    { id: "claude_code", label: t("mcp.presetClaudeCode") },
    { id: "codex", label: t("mcp.presetCodex") },
    { id: "cursor", label: t("mcp.presetCursor") },
    { id: "openclaw", label: t("mcp.presetOpenClaw") },
    { id: "generic", label: t("mcp.presetGeneric") },
  ];

  const handleSubmit = async () => {
    const cleanName = name.trim();
    if (!cleanName) return;
    setSubmitting(true);
    try {
      const payload = {
        name: cleanName,
        preset,
        scopes: scopesForTemplate(tpl),
        allowedAccountIds: selectedAccounts,
        sendPolicy: tpl === "readonly" ? ("disabled" as const) : policy,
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
      maxWidth={600}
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
            {presets.map((p) => (
              <button
                key={p.id}
                type="button"
                className={`mcp-seg-btn ${preset === p.id ? "is-active" : ""}`}
                onClick={() => {
                  setPreset(p.id);
                  if (!editing) setName(p.label);
                }}
              >
                {p.label}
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
            {(
              [
                ["readonly", t("mcp.tplReadOnly")],
                ["drafts", t("mcp.tplReadWrite")],
                ["send", t("mcp.tplSendCapable")],
              ] as const
            ).map(([id, label]) => (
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
            if (next !== "disabled" && tpl !== "send") setTpl("send");
          }}
          onHourlyLimit={setHourlyLimit}
          onToggleAccount={(id, checked) =>
            setSelectedAccounts((prev) =>
              checked ? [...prev, id] : prev.filter((x) => x !== id),
            )
          }
          onAllowOtp={setAllowOtp}
        />
      </div>
    </ModalShell>
  );
}
