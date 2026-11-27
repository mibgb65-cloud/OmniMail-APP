import { useApp } from "../../../state/AppContext";
import { TranslationBannerView } from "./TranslationBannerView";
import { useTranslation } from "./TranslationContext";

export { TranslationBannerView } from "./TranslationBannerView";

export function TranslationBanner() {
  const t = useTranslation();
  const { workspace, aiStore } = useApp();
  return (
    <TranslationBannerView
      result={t.result}
      language={t.language}
      pending={t.pending}
      partial={t.partial}
      hasTranslation={t.hasTranslation}
      failed={t.failed}
      disabled={t.disabled}
      completedBatches={t.completedBatches}
      totalBatches={t.totalBatches}
      error={t.error}
      errorCode={t.errorCode}
      isSensitiveOverridden={t.isSensitiveOverridden}
      mode={t.mode}
      onSetMode={t.setMode}
      onRetry={() => {
        if (t.result) void t.translate(t.result.options, true);
      }}
      onTranslateAnyway={() => {
        if (t.mailId) aiStore.allowSensitiveOnce(t.mailId);
        const options = t.result?.options ?? {
          source: "auto" as const,
          target: t.preferences.target,
          mode: t.preferences.mode,
          includeSubject: t.preferences.includeSubject,
        };
        void t.translate(options, true, true);
      }}
      onRevokeOverride={t.revokeSensitiveTranslation}
      onOpenSettings={() =>
        workspace.setOverlay({ type: "settings", tab: "translation" })
      }
    />
  );
}
