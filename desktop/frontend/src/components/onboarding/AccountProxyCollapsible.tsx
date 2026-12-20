import { Button } from "../ui/button";
import { useEffect, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import {
  accountProxyApi,
  validProxyDraft,
  type AccountProxy,
  type ProxyTestResult,
} from "../../services/accountProxyApi";
import { parseBackendError } from "../../services/errorParser";
import { Icon } from "../common/Icon";
import { AccountProxyFields } from "../settings/AccountProxyFields";
import "../settings/networkProxyCard.css";

export function AccountProxyCollapsible({
  value,
  onChange,
  disabled,
  openSignal = 0,
}: {
  value: AccountProxy;
  onChange: (next: AccountProxy) => void;
  disabled?: boolean;
  openSignal?: number;
}) {
  const { t, lang } = useI18n();
  const rootRef = useRef<HTMLDivElement>(null);
  const [manualOpen, setManualOpen] = useState(
    () => value.mode === "custom" || value.mode === "off",
  );
  const [dismissedSignal, setDismissedSignal] = useState(0);
  const [testing, setTesting] = useState(false);
  const [testResult, setTestResult] = useState<ProxyTestResult>();
  const open = manualOpen || openSignal > dismissedSignal;

  useEffect(() => {
    if (openSignal > 0) {
      rootRef.current?.scrollIntoView?.({ block: "nearest" });
    }
  }, [openSignal]);

  const badge =
    value.mode === "custom"
      ? t("networkProxy.accountBadgeCustom", {
          address: value.address.trim() || "…",
        })
      : value.mode === "off"
        ? t("networkProxy.accountBadgeOff")
        : t("networkProxy.accountBadgeInherit");

  const runDraftTest = async () => {
    if (!validProxyDraft(value) || testing) return;
    if (!accountProxyApi.enabled()) {
      setTestResult({
        ok: false,
        latencyMs: 0,
        route: "",
        errorCode: "DESKTOP_ONLY",
        message: "",
      });
      return;
    }
    setTesting(true);
    setTestResult(undefined);
    try {
      setTestResult(await accountProxyApi.testDraft(value));
    } catch (err) {
      const parsed = parseBackendError(err, lang);
      setTestResult({
        ok: false,
        latencyMs: 0,
        route: "",
        errorCode: parsed.code,
        message: parsed.message,
      });
    } finally {
      setTesting(false);
    }
  };

  return (
    <div ref={rootRef} className="pcm-field">
      <span className="pcm-label">{t("networkProxy.accountTitle")}</span>
      <Button
        variant="plain"
        className="pcm-server-toggle"
        aria-expanded={open}
        data-open={open ? "true" : "false"}
        onClick={() => {
          if (open) {
            setManualOpen(false);
            setDismissedSignal(openSignal);
          } else {
            setManualOpen(true);
          }
        }}
      >
        <span className="row" style={{ gap: 8, minWidth: 0, flex: 1 }}>
          <Icon name="globe" size={14} />
          <span className="truncate">{badge}</span>
        </span>
        <span className="pcm-server-chevron" aria-hidden="true">
          <Icon name="chevronDown" size={15} />
        </span>
      </Button>

      {open && (
        <div className="pcm-server-panel">
          <AccountProxyFields
            value={value}
            disabled={disabled || testing}
            onChange={(next) => {
              setTestResult(undefined);
              onChange(next);
            }}
          />
          <div className="network-proxy-actions">
            <Button
              variant="secondary"
              size="sm"
              disabled={disabled || testing || !validProxyDraft(value)}
              onClick={() => void runDraftTest()}
            >
              {t(
                testing
                  ? "networkProxy.accountDraftTesting"
                  : "networkProxy.accountDraftTest",
              )}
            </Button>
          </div>
          {testResult && (
            <div
              role={testResult.ok ? "status" : "alert"}
              className="network-proxy-feedback"
              data-tone={testResult.ok ? "success" : "error"}
            >
              {testResult.ok
                ? t("networkProxy.testOK", { ms: testResult.latencyMs })
                : testResult.errorCode === "DESKTOP_ONLY"
                  ? t("networkProxy.desktopOnly")
                  : testResult.errorCode === "ERR_INVALID_INPUT"
                    ? t("networkProxy.invalid")
                    : t("networkProxy.testFailed")}
            </div>
          )}
        </div>
      )}
    </div>
  );
}
