import { useI18n } from "../../../i18n";
import type { McpSendPolicy } from "../../../types/mcp";
import { Checkbox } from "../../common/Checkbox";
import { ToggleSwitch } from "../../common/ModalShell";

export function McpPolicyAndScopeFields(props: {
  policy: McpSendPolicy;
  hourlyLimit: string;
  accounts: Array<{ id: string; name: string; email: string }>;
  selectedAccounts: string[];
  allowOtp: boolean;
  onPolicy: (p: McpSendPolicy) => void;
  onHourlyLimit: (v: string) => void;
  onToggleAccount: (id: string, checked: boolean) => void;
  onAllowOtp: (v: boolean) => void;
}) {
  const { t } = useI18n();
  return (
    <>
      <div className="mcp-field">
        <span className="mcp-field-label">{t("mcp.sendPolicyLabel")}</span>
        <div
          className="mcp-policy-grid"
          role="radiogroup"
          aria-label={t("mcp.sendPolicyLabel")}
        >
          {(
            [
              [
                "disabled",
                t("mcp.policyOptionDisabled"),
                t("mcp.policyOptionDisabledDesc"),
              ],
              [
                "approval",
                t("mcp.policyOptionApproval"),
                t("mcp.policyOptionApprovalDesc"),
              ],
              [
                "direct_controlled",
                t("mcp.policyOptionDirect"),
                t("mcp.policyOptionDirectDesc"),
              ],
            ] as const
          ).map(([id, title, desc]) => (
            <button
              key={id}
              type="button"
              role="radio"
              aria-checked={props.policy === id}
              className={`mcp-policy-card ${props.policy === id ? "is-selected" : ""}`}
              onClick={() => props.onPolicy(id)}
            >
              <strong>{title}</strong>
              <span>{desc}</span>
            </button>
          ))}
        </div>
        {props.policy === "direct_controlled" && (
          <label className="mcp-inline-quota">
            <span>{t("mcp.hourlyLimitLabel")}</span>
            <input
              type="text"
              inputMode="numeric"
              className="mcp-port-input"
              value={props.hourlyLimit}
              onChange={(e) =>
                props.onHourlyLimit(
                  e.target.value.replace(/[^\d]/g, "").slice(0, 2),
                )
              }
            />
          </label>
        )}
      </div>

      {props.accounts.length > 0 && (
        <div className="mcp-field">
          <span className="mcp-field-label">
            {t("mcp.allowedAccountsLabel")}
          </span>
          <div className="mcp-accounts-grid">
            {props.accounts.map((acc) => (
              <Checkbox
                key={acc.id}
                size="sm"
                checked={props.selectedAccounts.includes(acc.id)}
                onChange={(checked) => props.onToggleAccount(acc.id, checked)}
              >
                <span className="text-xs">
                  {acc.name} · <code>{acc.email}</code>
                </span>
              </Checkbox>
            ))}
          </div>
        </div>
      )}

      <div className="mcp-otp-box">
        <div>
          <div className="mcp-card-title">{t("mcp.otpPlaintextTitle")}</div>
          <div className="mcp-otp-warn">{t("mcp.otpPlaintextWarn")}</div>
        </div>
        <ToggleSwitch
          checked={props.allowOtp}
          ariaLabel={t("mcp.otpPlaintextTitle")}
          onChange={props.onAllowOtp}
        />
      </div>
    </>
  );
}
