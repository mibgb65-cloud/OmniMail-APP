import { useEffect, useId, useRef, useState } from "react";
import { useI18n } from "../../i18n";
import { parseBackendError } from "../../services/errorParser";
import { profileApi } from "../../services/profileApi";
import type { ProxySettings } from "../../types/settings";
import { Icon } from "../common/Icon";
import { NetworkProxyFields } from "./NetworkProxyFields";
import { NetworkProxyMode } from "./NetworkProxyMode";
import "./networkProxyCard.css";

type Result = Awaited<ReturnType<typeof profileApi.testProxyConnection>>;

export function NetworkProxyCard({
  settings,
  focus,
  updateSettings,
}: {
  settings: ProxySettings;
  focus?: boolean;
  updateSettings: (patch: ProxySettings) => Promise<ProxySettings>;
}) {
  const { t } = useI18n();
  const id = useId();
  const heading = useRef<HTMLHeadingElement>(null);
  const [draft, setDraft] = useState<ProxySettings>(() => ({
    proxyMode: settings.proxyMode,
    proxyProtocol: settings.proxyProtocol,
    proxyAddress: settings.proxyAddress,
  }));
  const [system, setSystem] = useState<Awaited<
    ReturnType<typeof profileApi.getProxyStatus>
  > | null>();
  const [busy, setBusy] = useState<"test" | "save" | null>(null);
  const [result, setResult] = useState<Result>();
  const [saveError, setSaveError] = useState<string>();
  const custom = draft.proxyMode === "custom";
  const request = custom
    ? draft
    : {
        proxyMode: draft.proxyMode,
        proxyProtocol: settings.proxyProtocol,
        proxyAddress: settings.proxyAddress,
      };
  const currentTestFailed = result && !result.ok;
  const dirty =
    request.proxyMode !== settings.proxyMode ||
    request.proxyProtocol !== settings.proxyProtocol ||
    request.proxyAddress !== settings.proxyAddress;

  useEffect(() => {
    let disposed = false;
    void profileApi.getProxyStatus().then(
      (status) => {
        if (!disposed) setSystem(status);
      },
      () => {
        if (!disposed) setSystem(null);
      },
    );
    return () => {
      disposed = true;
    };
  }, []);

  useEffect(() => {
    if (focus && heading.current) {
      heading.current.focus({ preventScroll: true });
      heading.current.scrollIntoView?.({ block: "nearest" });
    }
  }, [focus]);

  function edit(patch: Partial<ProxySettings>) {
    setDraft((prev) => ({ ...prev, ...patch }));
    setResult(undefined);
    setSaveError(undefined);
  }

  async function test() {
    setBusy("test");
    setResult(undefined);
    try {
      setResult(await profileApi.testProxyConnection(request));
    } catch (err) {
      setResult({
        ok: false,
        latencyMs: 0,
        route: "",
        errorCode: parseBackendError(err).code,
      });
    } finally {
      setBusy(null);
    }
  }

  async function save() {
    setBusy("save");
    setSaveError(undefined);
    try {
      setDraft(await updateSettings(request));
    } catch (err) {
      setSaveError(parseBackendError(err).code || "ERR_INTERNAL");
    } finally {
      setBusy(null);
    }
  }

  return (
    <section
      className="settings-card network-proxy"
      aria-labelledby={`${id}-title`}
      data-highlight={focus || undefined}
    >
      <div className="network-proxy-head">
        <div className="row" style={{ gap: 8 }}>
          <Icon name="globe" size={18} />
          <h3 id={`${id}-title`} tabIndex={-1} ref={heading}>
            {t("networkProxy.title")}
          </h3>
        </div>
        <span className="network-proxy-chip">{t("networkProxy.scope")}</span>
      </div>
      <div
        className="network-proxy-chip"
        data-detected={system?.systemProxyEnabled || undefined}
      >
        {system?.systemProxyEnabled
          ? t("networkProxy.systemDetected", {
              address: system.detectedSystemProxy,
            })
          : system === null
            ? t("networkProxy.systemUnknown")
            : system
              ? t("networkProxy.systemMissing")
              : "…"}
      </div>

      <NetworkProxyMode
        value={draft.proxyMode}
        disabled={busy !== null}
        onChange={(proxyMode) => edit({ proxyMode })}
      />

      <NetworkProxyFields draft={draft} disabled={busy !== null} edit={edit} />

      <div className="network-proxy-actions">
        <button
          type="button"
          className="btn btn-secondary btn-sm"
          disabled={busy !== null || (custom && !draft.proxyAddress)}
          onClick={() => void test()}
        >
          {t(busy === "test" ? "networkProxy.testing" : "networkProxy.test")}
        </button>
        <button
          type="button"
          className="btn btn-primary btn-sm"
          disabled={busy !== null || !dirty || (custom && !draft.proxyAddress)}
          onClick={() => void save()}
        >
          {t(busy === "save" ? "networkProxy.saving" : "networkProxy.save")}
        </button>
      </div>
      {result && (
        <div
          role="status"
          className="network-proxy-feedback"
          data-tone={result.ok ? "success" : "error"}
        >
          {result.ok
            ? t("networkProxy.testOK", { ms: result.latencyMs })
            : t(
                result.errorCode === "DESKTOP_ONLY"
                  ? "networkProxy.desktopOnly"
                  : result.errorCode === "ERR_INVALID_INPUT"
                    ? "networkProxy.invalid"
                    : "networkProxy.testFailed",
              )}
          {currentTestFailed &&
            result.errorCode &&
            result.errorCode !== "DESKTOP_ONLY" && (
              <code>{result.errorCode}</code>
            )}
        </div>
      )}
      {saveError && (
        <div role="alert" className="network-proxy-feedback" data-tone="error">
          {t(
            saveError === "ERR_INVALID_INPUT"
              ? "networkProxy.invalid"
              : "networkProxy.saveFailed",
          )}
        </div>
      )}
    </section>
  );
}
