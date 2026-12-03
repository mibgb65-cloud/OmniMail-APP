import { useI18n } from "../../../i18n";
import type { McpScope } from "../../../types/mcp";
import { Icon } from "../../common/Icon";
import { SwitchRow } from "../SwitchRow";
import type { McpKeyFormState } from "./McpKeyModal";
import { McpKeySection } from "./McpKeySection";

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
      ["write_draft", t("mcp.permDraft")],
      ["send_mail", t("mcp.permSend")],
    );
    if (form.allAccounts) scopes.push(["read_contacts", t("mcp.permContacts")]);
  }
  const toggleScope = (scope: McpScope, checked: boolean) => {
    onPatch({
      scopes: checked
        ? [...form.scopes, scope]
        : form.scopes.filter((item) => item !== scope),
      ...(scope === "read_body" && !checked ? { allowOtp: false } : {}),
    });
  };
  const sendEnabled = isMcp && form.scopes.includes("send_mail");
  const keepDirect = sendEnabled && form.policy === "direct_controlled";
  const otpOption = isMcp && form.scopes.includes("read_body");
  return (
    <McpKeySection
      icon="shield"
      title={t("mcp.authModeLabel")}
      description={t("mcp.permissionHelp")}
      detail={
        <span className="mcp-tag is-neutral" aria-live="polite">
          {t("mcp.permissionCount", { count: form.scopes.length })}
        </span>
      }
    >
      <div className="mcp-key-permissions">
        {scopes.map(([scope, title]) => (
          <SwitchRow
            key={scope}
            heading={title}
            checked={form.scopes.includes(scope)}
            disabled={submitting}
            onChange={(checked) => toggleScope(scope, checked)}
          />
        ))}
      </div>
      {(sendEnabled || otpOption) && (
        <div className="mcp-key-extra-permissions">
          {keepDirect ? (
            <SwitchRow
              heading={t("mcp.keepLegacyDirect")}
              checked
              disabled={submitting}
              onChange={() => onPatch({ policy: "approval" })}
            />
          ) : (
            sendEnabled && (
              <p className="mcp-key-note text-xs text-muted">
                <Icon name="shield" size={14} />
                {t("mcp.sendRequiresApproval")}
              </p>
            )
          )}
          {otpOption && (
            <SwitchRow
              heading={t("mcp.otpPlaintextTitle")}
              desc={t("mcp.otpPlaintextWarn")}
              checked={form.allowOtp}
              disabled={submitting}
              onChange={(allowOtp) => onPatch({ allowOtp })}
            />
          )}
        </div>
      )}
    </McpKeySection>
  );
}
