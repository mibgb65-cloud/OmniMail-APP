import { useState } from "react";
import { PreviewAutomation } from "../../../../bindings/omnimail/services/agentservice";
import type { PreviewResult } from "../../../../bindings/omnimail/internal/automation/models";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { isWailsDesktop } from "../../../state/storageHelpers";
import { parseBackendError } from "../../../services/backendClient";
import { previewWorkflow } from "../../../services/browserConditions";
import { ConditionTree } from "../../conditions/ConditionTree";
import { Button } from "../../ui/button";
import { Checkbox } from "../../common/Checkbox";
import { isMail } from "./events";
import { scopeOf, type EditWorkflow } from "./workflow";
import { ViewLabel } from "./ViewLabel";
export function WorkflowFilters({ w, change }: EditWorkflow) {
  const { t } = useI18n();
  const { workspace, mailStore } = useApp();
  const [busy, setBusy] = useState(false);
  const [preview, setPreview] = useState<{
    key: string;
    result?: PreviewResult;
    error?: string;
  }>();
  const key = JSON.stringify(w);
  const scope = scopeOf(w);
  const mail = isMail(w);
  async function load() {
    if (busy) return;
    setBusy(true);
    try {
      const result = isWailsDesktop()
        ? await PreviewAutomation(workspace.activeProfileId, w)
        : previewWorkflow(w, mailStore?.mails ?? []);
      setPreview({ key, result });
    } catch (err) {
      setPreview({ key, error: parseBackendError(err).message });
    } finally {
      setBusy(false);
    }
  }
  const visible = preview?.key === key ? preview : undefined;
  if (w.event === "schedule" && !w.filterMail) return null;
  return (
    <div className="automation-section">
      {w.view && (
        <div className="settings-row">
          <ViewLabel view={w.view} />
          <Button
            variant="ghost"
            size="sm"
            onClick={() => change({ view: undefined })}
          >
            {t("workflow.viewRemove")}
          </Button>
        </div>
      )}
      <ConditionTree
        nodes={w.conditions ?? []}
        mode={w.mode}
        exclude={w.exclude ?? []}
        onExclude={(exclude) => change({ exclude })}
        title={t("workflow.filters")}
        scope={scope}
        onChange={(conditions, mode) => change({ conditions, mode })}
      />
      {mail && (
        <div className="automation-filter-actions">
          <Checkbox
            checked={Boolean(w.skipAutomatic)}
            ariaLabel={t("workflow.skipAuto")}
            disabled={w.event === "automated"}
            onChange={(skipAutomatic) => change({ skipAutomatic })}
          >
            {t("workflow.skipAuto")}
          </Checkbox>
          {!["scheduled", "send_failed"].includes(w.event) && (
            <Button
              variant="secondary"
              size="sm"
              disabled={busy}
              onClick={() => void load()}
            >
              {t(busy ? "automation.loading" : "workflow.matches")}
            </Button>
          )}
        </div>
      )}
      {visible?.error && (
        <p role="alert" className="settings-form-error">
          {visible.error}
        </p>
      )}
      {visible?.result && (
        <div className="automation-preview" role="status">
          <strong>
            {t("workflow.previewCount", { count: visible.result.hitCount })}
          </strong>
          <span className="text-xs text-muted">{t("workflow.matchNote")}</span>
          {visible.result.samples?.map((s) => (
            <div className="truncate" title={s.subject} key={s.id}>
              {s.subject} · {s.senderEmail}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
