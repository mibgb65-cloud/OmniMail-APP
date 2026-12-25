import { t } from "../../i18n";
import { flags, fieldName, operatorName, type Condition } from "./fields";
export function summary(nodes: Condition[], mode: string): string {
  return nodes
    .map((c) => {
      const prefix = c.negate ? t("conditionUi.not") : "";
      if (c.mode) return prefix + "(" + summary(c.children ?? [], c.mode) + ")";
      const val =
        flags.includes(c.field) && ["true", "false"].includes(c.value)
          ? t(c.value === "true" ? "conditionUi.yes" : "conditionUi.no")
          : c.value;
      return (
        prefix +
        [fieldName(c.field), operatorName(c.operator || "contains"), val].join(
          " ",
        )
      );
    })
    .join(t(mode === "OR" ? "conditionUi.or" : "conditionUi.and"));
}
