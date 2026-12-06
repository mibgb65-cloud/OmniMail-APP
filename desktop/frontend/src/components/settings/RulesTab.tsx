import { useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError, ruleApi } from "../../services/backendClient";
import { useApp } from "../../state/AppContext";
import { resolveSidebarAccountTitle } from "../../utils/accountDisplay";
import { Icon } from "../common/Icon";
import { ToggleSwitch } from "../common/ModalShell";
import { ProviderIcon } from "../common/ProviderIcon";

export function RulesTab() {
  const { workspace, mailStore, toastStore } = useApp();
  const { lang, t } = useI18n();
  const [runningRuleId, setRunningRuleId] = useState<string | null>(null);

  const handleRunNow = (ruleId: string, ruleName: string) => {
    setRunningRuleId(ruleId);
    void ruleApi
      .runRuleNow(ruleId)
      .then(async (hitCount) => {
        const freshRules = await ruleApi.listRules();
        workspace.setRules(freshRules);
        void mailStore.reloadMessages();
        toastStore.pushToast({
          tone: "success",
          title: t("toasts.ruleExecutedTitle", { name: ruleName }),
          detail: t("toasts.ruleExecutedDetail", { count: hitCount }),
        });
      })
      .catch((err) =>
        toastStore.pushToast({
          tone: "danger",
          title: t("toasts.runRuleFailed"),
          detail: parseBackendError(err).message,
        }),
      )
      .finally(() => setRunningRuleId(null));
  };

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: 12 }}>
      <div className="row-between">
        <div>
          <strong style={{ fontSize: 15 }}>
            {t("settings.rulesHeading", { count: workspace.rules.length })}
          </strong>
          <div className="text-xs text-muted">{t("settings.rulesDesc")}</div>
        </div>
        <button
          type="button"
          className="btn btn-primary btn-sm"
          onClick={() => workspace.setOverlay({ type: "rule-editor" })}
        >
          <Icon name="plus" size={14} /> {t("settings.newRuleBtn")}
        </button>
      </div>

      {workspace.rules.length === 0 ? (
        <div
          className="settings-card"
          style={{ alignItems: "center", textAlign: "center", padding: 28 }}
        >
          <Icon name="rule" size={24} />
          <strong style={{ fontSize: 13.5 }}>
            {t("settings.rulesEmptyTitle")}
          </strong>
          <p
            className="text-xs text-muted"
            style={{ margin: 0, maxWidth: 380, lineHeight: 1.55 }}
          >
            {t("settings.rulesEmptyDesc")}
          </p>
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            style={{ marginTop: 4 }}
            onClick={() => workspace.setOverlay({ type: "rule-editor" })}
          >
            <Icon name="plus" size={13} />
            <span>{t("settings.newRuleBtn")}</span>
          </button>
        </div>
      ) : (
        workspace.rules.map((rule) => {
          const matchedAcc =
            rule.accountScope !== "all"
              ? workspace.accounts.find((a) => a.id === rule.accountScope)
              : undefined;
          const scopeLabel =
            rule.accountScope === "all"
              ? t("settings.allAccountsBadge")
              : matchedAcc
                ? resolveSidebarAccountTitle(matchedAcc, lang)
                : rule.accountScope;
          return (
            <div key={rule.id} className="settings-card">
              <div className="row-between" style={{ gap: 8 }}>
                <div className="row" style={{ gap: 8, minWidth: 0 }}>
                  <strong className="truncate" style={{ fontSize: 14 }}>
                    {rule.name}
                  </strong>
                  <span
                    className="pill pill-neutral"
                    style={{ display: "inline-flex", gap: 4 }}
                  >
                    {matchedAcc && (
                      <ProviderIcon provider={matchedAcc.provider} size={13} />
                    )}
                    <span>{scopeLabel}</span>
                  </span>
                </div>
                <div className="row" style={{ gap: 8, flexShrink: 0 }}>
                  <button
                    type="button"
                    className="btn btn-secondary btn-sm"
                    disabled={runningRuleId === rule.id}
                    onClick={() => handleRunNow(rule.id, rule.name)}
                  >
                    {t("settings.runNowBtn")}
                  </button>
                  <button
                    type="button"
                    className="btn btn-ghost btn-sm"
                    onClick={() =>
                      workspace.setOverlay({
                        type: "rule-editor",
                        ruleId: rule.id,
                      })
                    }
                  >
                    {t("common.edit")}
                  </button>
                  <ToggleSwitch
                    ariaLabel={rule.name}
                    checked={rule.enabled}
                    onChange={() => workspace.toggleRule(rule.id)}
                  />
                </div>
              </div>
              <div
                className="text-xs"
                style={{ color: "var(--text-body)", lineHeight: 1.6 }}
              >
                <strong>{t("settings.conditionLabel")}</strong>
                {rule.conditionSummary}
                <br />
                <strong>{t("settings.actionLabel")}</strong>
                {rule.actionSummary}
              </div>
              <div className="text-xs text-muted">
                {t("settings.ruleHitsRow", {
                  hits: rule.hitsLast7Days,
                  status: rule.enabled
                    ? t("settings.ruleStatusActive")
                    : t("settings.ruleStatusPaused"),
                })}
              </div>
            </div>
          );
        })
      )}
    </div>
  );
}
