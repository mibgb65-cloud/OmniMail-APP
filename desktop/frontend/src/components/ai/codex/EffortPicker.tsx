import { getMessages, useI18n } from "../../../i18n";
import { CustomSelect } from "../../common/CustomSelect";
import { Icon } from "../../common/Icon";
import { localizedEffort } from "./effort";
import type { useEffort } from "./useEffort";

export function EffortPicker({
  omni,
  effort,
  efforts,
  defaultEffort,
  setChoice,
  disabled,
}: ReturnType<typeof useEffort> & { omni: boolean; disabled: boolean }) {
  const { t } = useI18n();
  if (!efforts.length) return null;
  const messages: Record<string, string> = getMessages().omni;
  const defaultHint =
    defaultEffort && efforts.includes(defaultEffort)
      ? t("omni.reportedDefault", { level: localizedEffort(defaultEffort, t) })
      : t("omni.effortDefault");
  return (
    <CustomSelect
      compact
      disabled={disabled}
      value={effort}
      minMenuWidth={omni ? 208 : 128}
      ariaLabel={t(omni ? "omni.effort" : "codexUi.effort")}
      options={["", ...efforts].map((id) => {
        const label = id ? localizedEffort(id, t) : t("codexUi.auto");
        if (!omni) return { value: id, label };
        return {
          value: id,
          label,
          icon: <Icon name="sparkle" size={14} />,
          sublabel: id ? messages[`effortHint_${id}`] : defaultHint,
        };
      })}
      onChange={setChoice}
    />
  );
}
