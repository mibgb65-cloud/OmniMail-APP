import { useEffect, useId, useRef } from "react";
import { useI18n } from "../../i18n";
import { HandshakeSteps } from "../common/HandshakeSteps";
import { Icon } from "../common/Icon";
import { AccountProxyFields } from "./AccountProxyFields";
import {
  useAccountProxyCardState,
  type CardAccount,
} from "./useAccountProxyCardState";
import "./networkProxyCard.css";

export function AccountProxyCard({
  account,
  focus,
}: {
  account: CardAccount;
  focus?: boolean;
}) {
  const { t, localizeText } = useI18n();
  const titleId = useId();
  const headingRef = useRef<HTMLHeadingElement>(null);
  const s = useAccountProxyCardState(account);

  useEffect(() => {
    if (focus && headingRef.current) {
      headingRef.current.focus({ preventScroll: true });
      headingRef.current.scrollIntoView?.({ block: "nearest" });
    }
  }, [focus]);

  const canRetry = account.status === "error";
  const proxyBlocked =
    canRetry && account.lastError?.includes("[ERR_PROXY_UNREACHABLE]");

  const chipText = proxyBlocked
    ? t("networkProxy.accountPaused")
    : s.saved.mode === "custom"
      ? t("networkProxy.accountBadgeCustom", {
          address: s.saved.address || "…",
        })
      : s.saved.mode === "off"
        ? t("networkProxy.accountBadgeOff")
        : t("networkProxy.accountBadgeInherit");

  return (
    <section
      className="settings-card network-proxy"
      aria-labelledby={titleId}
      data-highlight={focus || undefined}
    >
      <div className="network-proxy-head">
        <div className="row" style={{ gap: 8 }}>
          <Icon name="globe" size={18} />
          <h3 id={titleId} tabIndex={-1} ref={headingRef}>
            {t("networkProxy.accountTitle")}
          </h3>
        </div>
        <span
          className="network-proxy-chip"
          data-tone={
            proxyBlocked
              ? "danger"
              : s.saved.mode === "custom"
                ? "accent"
                : undefined
          }
        >
          {chipText}
        </span>
      </div>
      <p className="text-xs text-muted">{t("networkProxy.accountScope")}</p>

      <AccountProxyFields
        value={s.draft}
        excludeAccountId={account.id}
        disabled={Boolean(s.busy)}
        onChange={s.edit}
      />

      <div className="network-proxy-actions">
        {canRetry && (
          <button
            type="button"
            className="btn btn-secondary btn-sm"
            disabled={Boolean(s.busy) || (s.dirty && !s.valid)}
            onClick={() => void s.run("retry")}
          >
            {t(
              s.dirty
                ? "networkProxy.accountRetry"
                : "networkProxy.accountRetryClean",
            )}
          </button>
        )}
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={Boolean(s.busy) || !s.valid}
          onClick={() => void s.run("test")}
        >
          {t(s.busy === "test" ? "networkProxy.testing" : "networkProxy.test")}
        </button>
        <button
          type="button"
          className="btn btn-primary btn-sm"
          disabled={Boolean(s.busy) || !s.valid || !s.dirty}
          onClick={() => void s.run("save")}
        >
          {t(s.busy === "save" ? "networkProxy.saving" : "networkProxy.save")}
        </button>
      </div>

      {(s.busy === "test" || s.report) && (
        <div className="network-proxy-probe" role="status">
          {s.report && (!s.report.steps || s.report.steps.length === 0) ? (
            <div
              className="network-proxy-feedback"
              data-tone={s.report.ok ? "success" : "error"}
            >
              {localizeText(s.report.summary)}
            </div>
          ) : (
            <HandshakeSteps
              protocol={account.protocol === "jmap" ? "jmap" : "imap"}
              running={s.busy === "test"}
              report={s.report}
            />
          )}
        </div>
      )}
      {s.message && (
        <div
          role="status"
          className="network-proxy-feedback"
          data-tone="success"
        >
          {s.message}
        </div>
      )}
      {s.error && (
        <div role="alert" className="network-proxy-feedback" data-tone="error">
          {s.error}
        </div>
      )}
    </section>
  );
}
