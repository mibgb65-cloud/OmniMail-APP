import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { EmailAccount } from "../../../types/account";
import type { McpClientKey, McpTransport } from "../../../types/mcp";
import { ModalShell } from "../../common/ModalShell";
import {
  buildMcpPresets,
  createInitialKeyForm,
  type McpKeyFormState,
} from "./McpKeyModal";
import {
  McpPermissionFields,
  isEligibleMcpAccount,
} from "./McpPermissionFields";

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
  const eligible = accounts.filter(isEligibleMcpAccount);
  const selected = form.selectedAccounts.filter((id) =>
    eligible.some((account) => account.id === id),
  );
  const canSubmit =
    form.name.trim() &&
    form.scopes.length > 0 &&
    (form.allAccounts || selected.length > 0) &&
    !submitting;
  const profileName = mcpStore.status?.activeProfileName;

  const changeTransport = (transport: McpTransport) => {
    if (transport === form.transport) return;
    patchForm({
      transport,
      name: transport === "api" ? t("mcp.transportApi") : "Claude Code",
      preset: transport === "api" ? "generic" : "claude_code",
      scopes: ["read_meta"],
      allowOtp: false,
    });
  };

  const handleSubmit = async () => {
    if (!canSubmit) return;
    setSubmitting(true);
    try {
      const payload = {
        name: form.name.trim(),
        preset: form.preset,
        scopes: form.scopes,
        allowedAccountIds: form.allAccounts ? [] : selected,
        allAccounts: form.allAccounts,
        sendPolicy: form.scopes.includes("send_mail")
          ? form.policy === "direct_controlled"
            ? ("direct_controlled" as const)
            : ("approval" as const)
          : ("disabled" as const),
        hourlySendLimit: Number(form.hourlyLimit),
        allowOtpPlaintext: form.allowOtp,
      };
      if (editing) await mcpStore.updateKey({ id: editing.id, ...payload });
      else await mcpStore.createKey({ ...payload, transport: form.transport });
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
              disabled={!canSubmit}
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
        <div className="mcp-field">
          <span className="mcp-field-label">{t("mcp.transportLabel")}</span>
          <div
            className="mcp-segmented"
            role="group"
            aria-label={t("mcp.transportLabel")}
          >
            {(["mcp", "api"] as const).map((transport) => (
              <button
                key={transport}
                type="button"
                className={`mcp-seg-btn ${form.transport === transport ? "is-active" : ""}`}
                aria-pressed={form.transport === transport}
                disabled={Boolean(editing)}
                onClick={() => changeTransport(transport)}
              >
                {transport === "mcp"
                  ? t("mcp.transportMcp")
                  : t("mcp.transportApi")}
              </button>
            ))}
          </div>
          <span className="mcp-footer-hint">
            {profileName
              ? t("mcp.keyBoundProfile", { name: profileName })
              : t("mcp.boundWorkspacePill")}
          </span>
        </div>
        <div className="mcp-form-top-row">
          {form.transport === "mcp" && (
            <div className="mcp-field">
              <span className="mcp-field-label">{t("mcp.presetLabel")}</span>
              <div className="mcp-segmented">
                {presets.map(([id, chipLabel, defaultName]) => (
                  <button
                    key={id}
                    type="button"
                    className={`mcp-seg-btn ${form.preset === id ? "is-active" : ""}`}
                    aria-pressed={form.preset === id}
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
          )}
          <label className="mcp-field mcp-name-field">
            <span className="mcp-field-label">{t("mcp.clientNameLabel")}</span>
            <input
              type="text"
              className="input-control"
              value={form.name}
              maxLength={64}
              placeholder={t("mcp.clientNamePlaceholder")}
              onChange={(e) => patchForm({ name: e.target.value })}
            />
          </label>
        </div>

        <McpPermissionFields
          form={form}
          accounts={eligible}
          onPatch={patchForm}
        />
      </div>
    </ModalShell>
  );
}
