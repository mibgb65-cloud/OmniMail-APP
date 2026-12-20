import { useI18n } from "../../../i18n";
import { Checkbox } from "../../common/Checkbox";
import { sameGroup, useContactGroups } from "../contactViews";

export function GroupCheckboxes({
  selected,
  onChange,
}: {
  selected: string[];
  onChange: (names: string[]) => void;
}) {
  const { t, localizeGroup } = useI18n();
  const groups = useContactGroups();
  if (!groups.length) return null;
  return (
    <fieldset className="contact-group-choices">
      <legend>{t("contacts.fieldGroup")}</legend>
      <div>
        {groups.map(({ name }) => (
          <Checkbox
            key={name}
            checked={selected.some((value) => sameGroup(value, name))}
            ariaLabel={localizeGroup(name)}
            onChange={(checked) =>
              onChange(
                checked
                  ? [...selected.filter((n) => !sameGroup(n, name)), name]
                  : selected.filter((n) => !sameGroup(n, name)),
              )
            }
          >
            <span className="truncate" title={localizeGroup(name)}>
              {localizeGroup(name)}
            </span>
          </Checkbox>
        ))}
      </div>
    </fieldset>
  );
}
