import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { EmailAccount } from "../../../types/account";
import type { McpClientKey } from "../../../types/mcp";
import { resolveSidebarAccountTitle } from "../../../utils/accountDisplay";
import { Checkbox } from "../../common/Checkbox";
import { Icon } from "../../common/Icon";
import { ToggleSwitch } from "../../common/ModalShell";
import { ProviderIcon } from "../../common/ProviderIcon";
import { FadeScroll } from "../../common/scroll-fade/FadeScroll";
import type { McpKeyFormState } from "./McpKeyModal";

export function McpPolicyAndScopeFields({
  editing,
  form,
  accounts,
  onPatch,
}: {
  editing?: McpClientKey;
  form: McpKeyFormState;
  accounts: Array<Pick<EmailAccount, "id" | "name" | "email" | "provider">>;
  onPatch: (patch: Partial<McpKeyFormState>) => void;
}) {
  const { t, lang } = useI18n();
  const [advOpen, setAdvOpen] = useState(() =>
    Boolean(
      editing &&
      (editing.allowedAccountIds.length > 0 ||
        editing.allowOtpPlaintext ||
        editing.sendPolicy === "direct_controlled"),
    ),
  );

  const selCount = form.selectedAccounts.length;
  const totalCount = accounts.length;
  const isDirect = form.tpl === "send" && form.policy === "direct_controlled";

  const summaryParts = [
    totalCount > 0
      ? selCount > 0
        ? t("mcp.accountsSelectedBadge", {
            selected: selCount,
            total: totalCount,
          })
        : t("mcp.accountsDefaultAllBadge", { count: totalCount })
      : "",
    form.allowOtp ? t("mcp.summaryOtpPlain") : t("mcp.summaryOtpRedacted"),
    isDirect
      ? t("mcp.modeBadgeDirect", { limit: Number(form.hourlyLimit) || 10 })
      : t("mcp.advDirectSummaryHint"),
  ].filter(Boolean);

  return (
    <div className="mcp-adv-box">
      <button
        type="button"
        className="mcp-adv-trigger"
        aria-expanded={advOpen}
        onClick={() => setAdvOpen((v) => !v)}
      >
        <span className="mcp-adv-summary truncate">
          {t("mcp.advSummaryBar", { summary: summaryParts.join(" · ") })}
        </span>
        <span className="mcp-adv-action">
          <span>
            {advOpen ? t("mcp.collapseAdvBtn") : t("mcp.expandAdvBtn")}
          </span>
          <Icon name={advOpen ? "chevronUp" : "chevronDown"} size={12} />
        </span>
      </button>

      {advOpen && (
        <div className="mcp-adv-body">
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
                      onClick={() => onPatch({ selectedAccounts: [] })}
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
                  {accounts.map((acc) => {
                    const checked = form.selectedAccounts.includes(acc.id);
                    return (
                      <div
                        key={acc.id}
                        className={`mcp-account-cell ${checked ? "is-checked" : ""}`}
                      >
                        <Checkbox
                          size="sm"
                          checked={checked}
                          onChange={(on) =>
                            onPatch({
                              selectedAccounts: on
                                ? [...form.selectedAccounts, acc.id]
                                : form.selectedAccounts.filter(
                                    (x) => x !== acc.id,
                                  ),
                            })
                          }
                        >
                          <span className="mcp-account-label">
                            <ProviderIcon
                              provider={acc.provider}
                              size={16}
                              bare
                            />
                            <span className="mcp-account-title">
                              {resolveSidebarAccountTitle(acc, lang)}
                            </span>
                            <code className="mcp-account-email">
                              {acc.email}
                            </code>
                          </span>
                        </Checkbox>
                      </div>
                    );
                  })}
                </div>
              </FadeScroll>
            </div>
          )}

          {form.tpl === "send" && (
            <div className="mcp-direct-box">
              <div className="row-between" style={{ gap: 12 }}>
                <div style={{ minWidth: 0 }}>
                  <div className="mcp-card-title">
                    {t("mcp.directToggleTitle")}
                  </div>
                  <div className="mcp-card-sub">
                    {t("mcp.directToggleDesc")}
                  </div>
                </div>
                <ToggleSwitch
                  checked={isDirect}
                  ariaLabel={t("mcp.directToggleTitle")}
                  onChange={(on) =>
                    onPatch({ policy: on ? "direct_controlled" : "approval" })
                  }
                />
              </div>
              {isDirect && (
                <label className="mcp-inline-quota">
                  <span>{t("mcp.hourlyLimitLabel")}</span>
                  <input
                    type="text"
                    inputMode="numeric"
                    className="mcp-port-input"
                    value={form.hourlyLimit}
                    onChange={(e) =>
                      onPatch({
                        hourlyLimit: e.target.value
                          .replace(/[^\d]/g, "")
                          .slice(0, 2),
                      })
                    }
                  />
                </label>
              )}
            </div>
          )}

          <div className="mcp-otp-box">
            <div style={{ minWidth: 0 }}>
              <div className="mcp-card-title">{t("mcp.otpPlaintextTitle")}</div>
              <div className="mcp-otp-warn">{t("mcp.otpPlaintextWarn")}</div>
            </div>
            <ToggleSwitch
              checked={form.allowOtp}
              ariaLabel={t("mcp.otpPlaintextTitle")}
              onChange={(allowOtp) => onPatch({ allowOtp })}
            />
          </div>
        </div>
      )}
    </div>
  );
}
