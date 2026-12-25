import { useI18n } from "../../i18n";
import { CustomSelect } from "../common/CustomSelect";
import { DateTimePicker } from "../common/DateTimePicker";
import { Icon } from "../common/Icon";
import { Checkbox } from "../common/Checkbox";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import {
  fieldName,
  fields,
  leaf,
  numbers,
  operatorName,
  operators,
  type Condition,
  type Scope,
} from "./fields";
import { useOptions, withPlaceholder } from "./options";

type Props = {
  node: Condition;
  scope: Scope;
  update: (node: Condition) => void;
  remove: () => void;
};
export function ConditionRow({ node, scope, update, remove }: Props) {
  const { t } = useI18n();
  const { field, operator, value } = node;
  const options = useOptions();
  const choices = options(field);
  const isList = ["in", "not_in", "contains_any"].includes(operator);
  const placeholder = isList
    ? t("conditionUi.list")
    : field === "sender_email"
      ? "name@example.com"
      : field === "sender_domain"
        ? "example.com"
        : field === "language"
          ? t("conditionUi.language")
          : t("conditionUi.value");
  const label = fieldName(field);
  const set = (value: string) => update({ ...node, value });
  const opList = operators(field);
  return (
    <>
      {node.negate && (
        <Checkbox
          ariaLabel={t("conditionUi.except")}
          checked
          onChange={(negate) => update({ ...node, negate })}
        >
          {t("conditionUi.except")}
        </Checkbox>
      )}
      <div className="condition-line">
        <CustomSelect
          fullWidth
          value={field}
          ariaLabel={t("overlays.ruleCondFieldAria")}
          searchLabel={t("conditionUi.search")}
          options={fields[scope].map((value) => ({
            value,
            label: fieldName(value),
          }))}
          onChange={(next) => {
            if (field !== next)
              update({ ...leaf(next, node), negate: node.negate });
          }}
        />
        <CustomSelect
          fullWidth
          value={operator}
          ariaLabel={t("conditionUi.operator")}
          options={opList.map((value) => ({
            value,
            label: operatorName(value),
          }))}
          onChange={(operator) => update({ ...node, operator })}
        />
        {choices ? (
          <CustomSelect
            fullWidth
            value={value}
            ariaLabel={label}
            searchLabel={
              choices.length > 7 ? t("conditionUi.searchValue") : undefined
            }
            options={withPlaceholder(
              choices,
              value,
              t("conditionUi.choose"),
              t("conditionUi.missing"),
              field,
            )}
            onChange={set}
          />
        ) : field === "date_ms" ? (
          <DateTimePicker
            mode="datetime"
            ariaLabel={label}
            value={
              value
                ? new Date(Number(value))
                    .toLocaleString("sv-SE")
                    .slice(0, 16)
                    .replace(" ", "T")
                : ""
            }
            onChange={(d) => set(d ? String(new Date(d).getTime()) : "")}
          />
        ) : (
          <Input
            aria-label={label}
            value={value}
            placeholder={placeholder}
            type={numbers.includes(field) ? "number" : "text"}
            min={0}
            max={field === "hour" ? 23 : undefined}
            maxLength={operator === "regex" ? 512 : 1024}
            onChange={(e) => set(e.target.value)}
          />
        )}
        <Button
          variant="icon"
          aria-label={t("conditionUi.remove")}
          title={t("conditionUi.remove")}
          onClick={remove}
        >
          <Icon name="x" size={14} />
        </Button>
      </div>
    </>
  );
}
