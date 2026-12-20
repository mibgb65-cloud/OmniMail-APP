import { useI18n } from "../../../i18n";
import type { McpScope } from "../../../types/mcp";
import { Icon } from "../../common/Icon";
import { SwitchRow } from "../SwitchRow";
import type { McpKeyFormState } from "./McpKeyModal";
import { McpKeySection } from "./McpKeySection";
import "./mcpPermissionFields.css";

export function McpPermissionFields({
  form,
  submitting,
  onPatch,
}: {
  form: McpKeyFormState;
  submitting: boolean;
  onPatch: (patch: Partial<McpKeyFormState>) => void;
}) {
  const { t } = useI18n();
  const isMcp = form.transport === "mcp";
  const scopes: Array<[McpScope, string]> = [
    ["read_meta", t("mcp.permMetadata")],
    ["read_body", t("mcp.permBody")],
  ];
  if (isMcp) {
    scopes.push(
      ["read_folders", t("mcp.permFolders")],
      ["read_attachments", t("mcp.permAttachments")],
      ["write_draft", t("mcp.permDraft")],
      ["send_mail", t("mcp.permSend")],
      ["ui_control", t("mcp.permUiControl")],
      ["propose_automation", t("codexUi.proposeAutomation")],
      ["read_calendar", t("mcp.permReadCalendar")],
      ["write_calendar", t("mcp.permWriteCalendar")],
    );
    if (form.allAccounts)
      scopes.push(
        ["read_contacts", t("mcp.permContacts")],
        ["read_knowledge", t("mcp.permKnowledge")],
        ["read_business", t("mcp.permBusiness")],
      );
  }
  const toggleScope = (scope: McpScope, checked: boolean) => {
    onPatch({
      scopes: checked
        ? [
            ...new Set([
              ...form.scopes,
              scope,
              ...(scope === "read_attachments" ? ["read_body" as const] : []),
            ]),
          ]
        : form.scopes.filter(
            (item) =>
              item !== scope &&
              (scope !== "read_body" || item !== "read_attachments"),
          ),
      ...(scope === "read_body" && !checked ? { allowOtp: false } : {}),
    });
  };
  const sendEnabled = isMcp && form.scopes.includes("send_mail");
  const keepDirect = sendEnabled && form.policy === "direct_controlled";
  const otpOption = isMcp && form.scopes.includes("read_body");

  return (
    <McpKeySection
      title={t("mcp.authModeLabel")}
      description={t("mcp.permissionHelp")}
      detail={
        <span
          className={`mcp-tag ${form.scopes.length ? "is-accent" : "is-neutral"}`}
          aria-live="polite"
        >
          {t("mcp.permissionCount", { count: form.scopes.length })}
        </span>
      }
    >
      <div className="mcp-perm-list">
        {scopes.map(([scope, title]) => {
          const enabled = form.scopes.includes(scope);
          return (
            <div
              key={scope}
              className={`mcp-perm-item${enabled ? " is-enabled" : ""}`}
            >
              <SwitchRow
                heading={title}
                checked={enabled}
                disabled={submitting}
                onChange={(checked) => toggleScope(scope, checked)}
              />
            </div>
          );
        })}
      </div>

      {(sendEnabled || otpOption) && (
        <div className="mcp-perm-extras">
          {keepDirect ? (
            <div className="mcp-perm-extra-card">
              <SwitchRow
                heading={t("mcp.keepLegacyDirect")}
                checked
                disabled={submitting}
                onChange={() => onPatch({ policy: "approval" })}
              />
            </div>
          ) : (
            sendEnabled && (
              <p className="mcp-perm-callout is-warn text-xs">
                <Icon name="shield" size={14} />
                <span>{t("mcp.sendRequiresApproval")}</span>
              </p>
            )
          )}
          {otpOption && (
            <div
              className={`mcp-perm-extra-card${form.allowOtp ? " is-caution" : ""}`}
            >
              <SwitchRow
                heading={t("mcp.otpPlaintextTitle")}
                desc={t("mcp.otpPlaintextWarn")}
                checked={form.allowOtp}
                disabled={submitting}
                onChange={(allowOtp) => onPatch({ allowOtp })}
              />
            </div>
          )}
        </div>
      )}
    </McpKeySection>
  );
}
