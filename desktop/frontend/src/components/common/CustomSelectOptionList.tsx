import { Button } from "../ui/button";
import { useI18n } from "../../i18n";
import type { CustomSelectOption } from "./CustomSelect";
import { Icon } from "./Icon";

function CustomSelectOptionRow({
  option,
  selected,
  focused,
  mono,
  onFocusIndex,
  onChoose,
}: {
  option: CustomSelectOption;
  selected: boolean;
  focused: boolean;
  mono: boolean;
  onFocusIndex: () => void;
  onChoose: () => void;
}) {
  return (
    <Button
      variant="plain"
      role="option"
      aria-selected={selected}
      tabIndex={-1}
      className={`custom-select-option${mono ? " mono" : ""}${selected ? " selected" : ""}${focused ? " focused" : ""}`}
      onPointerEnter={(event) => {
        if (event.pointerType === "mouse") onFocusIndex();
      }}
      onClick={onChoose}
    >
      <span className="row">
        {option.icon}
        <span className="select-opt-copy">
          <span className="select-opt-label truncate">{option.label}</span>
          {option.sublabel && (
            <span className="select-opt-sub">{option.sublabel}</span>
          )}
        </span>
      </span>
      {(option.hint || selected) && (
        <span className="row select-opt-meta">
          {option.hint && (
            <span className="select-opt-hint truncate">{option.hint}</span>
          )}
          {selected && <Icon name="check" size={13} />}
        </span>
      )}
    </Button>
  );
}

export function CustomSelectOptionList({
  choices,
  value,
  focusIndex,
  mono,
  searchLabel,
  onFocusIndex,
  onChoose,
}: {
  choices: CustomSelectOption[];
  value: string | number;
  focusIndex: number;
  mono: boolean;
  searchLabel?: string;
  onFocusIndex: (index: number) => void;
  onChoose: (option: CustomSelectOption) => void;
}) {
  const { t } = useI18n();

  return (
    <div
      className="custom-select-options"
      role={searchLabel ? "listbox" : undefined}
      aria-label={searchLabel}
    >
      {choices.map((option, index) => (
        <CustomSelectOptionRow
          key={String(option.value)}
          option={option}
          selected={String(option.value) === String(value)}
          focused={focusIndex === index}
          mono={mono}
          onFocusIndex={() => onFocusIndex(index)}
          onChoose={() => onChoose(option)}
        />
      ))}
      {choices.length === 0 && (
        <span className="text-xs text-muted custom-select-empty" role="status">
          {t("common.noMatchingOptions")}
        </span>
      )}
    </div>
  );
}
