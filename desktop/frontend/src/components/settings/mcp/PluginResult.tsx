import { useState } from "react";
import { ImportPlugin } from "../../../../bindings/omnimail/services/mcpservice";
import { useI18n } from "../../../i18n";
import type { McpCreateKeyResult } from "../../../types/mcp";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";

export type PluginTarget = "codex" | "claude_code" | "generic";
export type ImportedPlugin = Awaited<ReturnType<typeof ImportPlugin>>;
export function importPlugin(key: McpCreateKeyResult, target: PluginTarget) {
  return ImportPlugin(key.client.id, key.plainToken, target);
}
export function PluginResult({
  result,
  onDone,
}: {
  result: ImportedPlugin;
  onDone: () => void;
}) {
  const { t } = useI18n();
  const [feedback, setFeedback] = useState("");
  const generic = result.target === "generic";
  const copy = async () => {
    try {
      await navigator.clipboard.writeText(result.config);
      setFeedback(t("codexUi.copied"));
    } catch {
      setFeedback(t("codexUi.copyFailed"));
    }
  };
  return (
    <div className="quick-result" role="status">
      <strong>
        <Icon name="checkCircle" size={16} />
        {generic
          ? t("codexUi.generic")
          : t("codexUi.success", { name: result.name })}
      </strong>
      <span>
        {generic ? t("codexUi.useJson") : t("codexUi.newSession")}{" "}
        {t("codexUi.local")}
      </span>
      {generic && (
        <pre className="mcp-code-block selectable">{result.config}</pre>
      )}
      <div className="quick-connect-footer">
        <span>{feedback}</span>
        {generic && (
          <Button variant="secondary" onClick={() => void copy()}>
            {t("codexUi.copyJson")}
          </Button>
        )}
        <Button onClick={onDone}>{t("mcp.doneBtn")}</Button>
      </div>
    </div>
  );
}
