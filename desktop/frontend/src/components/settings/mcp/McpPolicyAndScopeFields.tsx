import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import type { McpSendPolicy } from "../../../types/mcp";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { Checkbox } from "../../common/Checkbox";
import { ToggleSwitch } from "../../common/ModalShell";
import { ProviderIcon } from "../../common/ProviderIcon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";

export function McpPolicyAndScopeFields(props: {
  policy: McpSendPolicy;
  hourlyLimit: string;
  accounts: Array<Pick<EmailAccount, "id" | "name" | "email" | "provider">>;
  selectedAccounts: string[];
  allowOtp: boolean;
  onPolicy: (p: McpSendPolicy) => void;
  onHourlyLimit: (v: string) => void;
  onToggleAccount: (id: string, checked: boolean) => void;
  onClearAccounts: () => void;
  onAllowOtp: (v: boolean) => void;
}) {
  const { t, lang } = useI18n();
  const selCount = props.selectedAccounts.length;
  const totalCount = props.accounts.length;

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

      {totalCount > 0 && (
        <div className="mcp-field">
          <div className="mcp-accounts-head">
            <span className="mcp-field-label">
              {t("mcp.allowedAccountsLabel")}
            </span>
            <div className="mcp-accounts-meta">
              <span
                className={`mcp-tag ${selCount > 0 ? "is-accent" : "is-neutral"}`}
              >
                {selCount > 0
                  ? t("mcp.accountsSelectedBadge", {
                      selected: selCount,
                      total: totalCount,
                    })
                  : t("mcp.accountsDefaultAllBadge", { count: totalCount })}
              </span>
              {selCount > 0 && (
                <button
                  type="button"
                  className="mcp-inline-copy-btn"
                  onClick={props.onClearAccounts}
                >
                  {t("mcp.accountsResetAllBtn")}
                </button>
              )}
            </div>
          </div>
          <FadeScroll
            className="mcp-accounts-scroll"
            surface="--bg-surface"
            label={t("mcp.allowedAccountsLabel")}
          >
            <div className="mcp-accounts-grid">
              {props.accounts.map((acc) => {
                const checked = props.selectedAccounts.includes(acc.id);
                const title = resolveSidebarAccountTitle(acc, lang);
                return (
                  <div
                    key={acc.id}
                    className={`mcp-account-cell ${checked ? "is-checked" : ""}`}
                  >
                    <Checkbox
                      size="sm"
                      checked={checked}
                      onChange={(next) => props.onToggleAccount(acc.id, next)}
                    >
                      <span className="mcp-account-label">
                        <ProviderIcon provider={acc.provider} size={16} bare />
                        <span className="mcp-account-title">{title}</span>
                        <code className="mcp-account-email">{acc.email}</code>
                      </span>
                    </Checkbox>
                  </div>
                );
              })}
            </div>
          </FadeScroll>
        </div>
      )}

      <div className="mcp-otp-box">
        <div style={{ minWidth: 0 }}>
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
