import { useI18n } from "../../../i18n";
import { Checkbox } from "../../common/Checkbox";
import { DurationField } from "./DurationField";
import { isMail, canBatch } from "./events";
import type { EditWorkflow } from "./workflow";

export function RunOptions({ w, change }: EditWorkflow) {
  const { t } = useI18n();
  const mail = isMail(w);
  return (
    <div className="automation-section">
      <span className="settings-field-title">{t("workflow.more")}</span>
      {mail && (
        <Checkbox
          checked={Boolean(w.oncePerMail)}
          ariaLabel={t("workflow.once")}
          onChange={(oncePerMail) => change({ oncePerMail })}
        >
          {t("workflow.once")}
        </Checkbox>
      )}
      <Checkbox
        checked={w.delay !== undefined}
        ariaLabel={t("workflow.delay")}
        onChange={(on) => change({ delay: on ? 15 : undefined })}
      >
        {t("workflow.delay")}
      </Checkbox>
      {w.delay !== undefined && (
        <DurationField
          label={t("workflow.after")}
          minutes={w.delay}
          set={(delay) => change({ delay })}
        />
      )}
      {canBatch(w) && w.semantic === undefined && (
        <Checkbox
          checked={w.batch !== undefined}
          ariaLabel={t("workflow.batch")}
          onChange={(on) => change({ batch: on ? 10 : undefined })}
        >
          {t("workflow.batch")}
        </Checkbox>
      )}
      {w.batch !== undefined && (
        <>
          <DurationField
            label={t("workflow.within")}
            maxMinutes={10080}
            minutes={w.batch}
            set={(batch) => change({ batch })}
          />
          <span className="text-xs text-muted">{t("workflow.batchNote")}</span>
        </>
      )}
    </div>
  );
}
