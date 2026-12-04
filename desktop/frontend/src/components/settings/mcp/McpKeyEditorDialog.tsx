import { useState } from "react";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import type { McpClientKey, McpTransport } from "../../../types/mcp";
import { Icon } from "../../common/Icon";
import { ModalShell } from "../../common/ModalShell";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import {
  McpKeyAccountFields,
  isEligibleMcpAccount,
  type McpKeyAccount,
} from "./McpKeyAccountFields";
import {
  McpKeyConnectionFields,
  McpTransportSegmented,
} from "./McpKeyConnectionFields";
import { createInitialKeyForm, type McpKeyFormState } from "./McpKeyModal";
import { McpPermissionFields } from "./McpPermissionFields";

export function McpKeyEditorDialog({
  editing,
  accounts,
  onClose,
  onError,
}: {
  editing?: McpClientKey;
  accounts: McpKeyAccount[];
  onClose: () => void;
  onError: (err: unknown) => void;
}) {
  const { mcpStore } = useApp();
  const { t } = useI18n();
  const [form, setForm] = useState(() => createInitialKeyForm(editing));
  const [submitting, setSubmitting] = useState(false);

  const patchForm = (patch: Partial<McpKeyFormState>) =>
    setForm((prev) => ({ ...prev, ...patch }));
  const eligible = accounts.filter(isEligibleMcpAccount);
  const selected = form.selectedAccounts.filter((id) =>
    eligible.some((account) => account.id === id),
  );
  const missing = !form.name.trim()
    ? "mcp.keyNameRequired"
    : !form.allAccounts && selected.length === 0
      ? "mcp.keyAccountRequired"
      : form.scopes.length === 0
        ? "mcp.keyPermissionRequired"
        : null;
  const canSubmit = !missing && !submitting;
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
      badge={
        <span className="mcp-workspace-pill">
          <Icon name="lock" size={11} />
          <span>
            {profileName
              ? t("mcp.keyBoundProfile", { name: profileName })
              : t("mcp.boundWorkspacePill")}
          </span>
        </span>
      }
      subtitle={t("mcp.modalCreateSub")}
      headerRight={
        <McpTransportSegmented
          transport={form.transport}
          editing={Boolean(editing)}
          submitting={submitting}
          onChange={changeTransport}
        />
      }
      maxWidth={788}
      noPadding
      cardClassName="mcp-key-editor"
      backdropClassName="mcp-key-modal-backdrop"
      onClose={onClose}
      footer={
        <div className="mcp-snippet-footer mcp-editor-footer">
          <span
            className={`mcp-editor-status text-xs${missing ? " is-missing" : ""}`}
            aria-live="polite"
          >
            <Icon name={missing ? "info" : "shield"} size={14} />
            <span>
              {t(
                missing ??
                  (editing ? "mcp.editFooterHint" : "mcp.createFooterHint"),
              )}
            </span>
          </span>
          <div className="mcp-editor-actions">
            <button
              type="button"
              className="btn btn-secondary"
              onClick={onClose}
            >
              {t("mcp.cancelBtn")}
            </button>
            <button
              type="button"
              className="btn btn-primary"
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
      <div className="mcp-key-workbench">
        <FadeScroll
          className="mcp-key-pane-left"
          surface="--bg-card"
          label={t("mcp.authModeLabel")}
        >
          <div className="mcp-key-left-stack">
            <McpKeyConnectionFields
              form={form}
              editing={Boolean(editing)}
              submitting={submitting}
              onPatch={patchForm}
            />
            <McpPermissionFields
              form={form}
              submitting={submitting}
              onPatch={patchForm}
            />
          </div>
        </FadeScroll>
        <McpKeyAccountFields
          form={form}
          accounts={eligible}
          selected={selected}
          submitting={submitting}
          onPatch={patchForm}
        />
      </div>
    </ModalShell>
  );
}
