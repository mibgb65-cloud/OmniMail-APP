import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { EmailAccount } from "../../../types/account";
import type { McpClientKey, McpSendPolicy } from "../../../types/mcp";
import { ModalShell } from "../../common/ModalShell";
import {
  buildMcpAuthModes,
  buildMcpPresets,
  createInitialKeyForm,
  type McpKeyFormState,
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
  const [form, setForm] = useState(() => createInitialKeyForm(editing));
  const [submitting, setSubmitting] = useState(false);

  const patchForm = (patch: Partial<McpKeyFormState>) =>
    setForm((prev) => ({ ...prev, ...patch }));
  const presets = buildMcpPresets(t);
  const modes = buildMcpAuthModes(
    t,
    form.tpl === "send" && form.policy === "direct_controlled",
    form.hourlyLimit,
  );

  const handleSubmit = async () => {
    const cleanName = form.name.trim();
    if (!cleanName) return;
    setSubmitting(true);
    try {
      const sendPolicy: McpSendPolicy =
        form.tpl !== "send"
          ? "disabled"
          : form.policy === "disabled"
            ? "approval"
            : form.policy;
      const payload = {
        name: cleanName,
        preset: form.preset,
        scopes: scopesForTemplate(form.tpl),
        allowedAccountIds: form.selectedAccounts,
        sendPolicy,
        hourlySendLimit: Math.min(
          60,
          Math.max(1, Number(form.hourlyLimit) || 10),
        ),
        allowOtpPlaintext: form.allowOtp,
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
          <span className="mcp-footer-hint truncate">
            {editing ? t("mcp.editFooterHint") : t("mcp.createFooterHint")}
          </span>
          <div className="row" style={{ gap: 8, flexShrink: 0 }}>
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
              disabled={submitting || !form.name.trim()}
              onClick={() => void handleSubmit()}
            >
              {editing
                ? t("mcp.saveKeySubmitBtn")
                : t("mcp.createKeySubmitBtn")}
            </button>
          </div>
        </div>
      }
    >
      <div className="mcp-key-form">
        <div className="mcp-form-top-row">
          <div className="mcp-field">
            <span className="mcp-field-label">{t("mcp.presetLabel")}</span>
            <div className="mcp-segmented">
              {presets.map(([id, chipLabel, defaultName]) => (
                <button
                  key={id}
                  type="button"
                  className={`mcp-seg-btn ${form.preset === id ? "is-active" : ""}`}
                  onClick={() => {
                    const cur = form.name.trim();
                    const keep =
                      editing &&
                      !presets.some(([, c, d]) => c === cur || d === cur);
                    patchForm({
                      preset: id,
                      name: keep ? form.name : defaultName,
                    });
                  }}
                >
                  {chipLabel}
                </button>
              ))}
            </div>
          </div>
          <label className="mcp-field mcp-name-field">
            <span className="mcp-field-label">{t("mcp.clientNameLabel")}</span>
            <input
              type="text"
              className="input-control"
              value={form.name}
              placeholder={t("mcp.clientNamePlaceholder")}
              onChange={(e) => patchForm({ name: e.target.value })}
            />
          </label>
        </div>

        <div className="mcp-field">
          <span className="mcp-field-label">{t("mcp.authModeLabel")}</span>
          <div
            className="mcp-policy-grid"
            role="radiogroup"
            aria-label={t("mcp.authModeLabel")}
          >
            {modes.map(([id, title, desc]) => (
              <button
                key={id}
                type="button"
                role="radio"
                aria-checked={form.tpl === id}
                className={`mcp-policy-card ${form.tpl === id ? "is-selected" : ""}`}
                onClick={() =>
                  patchForm({
                    tpl: id,
                    policy:
                      id !== "send"
                        ? "disabled"
                        : form.policy === "disabled"
                          ? "approval"
                          : form.policy,
                  })
                }
              >
                <strong>{title}</strong>
                <span>{desc}</span>
              </button>
            ))}
          </div>
        </div>

        <McpPolicyAndScopeFields
          editing={editing}
          form={form}
          accounts={accounts}
          onPatch={patchForm}
        />
      </div>
    </ModalShell>
  );
}
