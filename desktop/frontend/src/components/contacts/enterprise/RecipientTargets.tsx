import { useI18n } from "../../../i18n";
import type { Member } from "../../../services/enterpriseDirectory";
import { parseMailAddressDisplay } from "../../../utils/agentMailFormat";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import type { RecipientField } from "./recipients";
import { fields, type Addresses } from "./selection";

interface Props {
  active: RecipientField;
  activate: (field: RecipientField) => void;
  people: Record<RecipientField, Member[]>;
  draft?: Addresses | null;
  remove: (email: string) => void;
}

export function RecipientTargets({
  active,
  activate,
  people,
  draft,
  remove,
}: Props) {
  const { t } = useI18n();
  return (
    <aside className="ed-targets" aria-label={t("enterprise.destination")}>
      {fields.map((field) => {
        const prior = draft?.[field] ?? [];
        const count = people[field].length + prior.length;
        const label = t(`enterprise.${field}`);
        return (
          <section
            key={field}
            className="ed-target"
            data-active={active === field}
          >
            <Button
              variant="plain"
              className="ed-target-label"
              aria-label={label}
              aria-pressed={active === field}
              onClick={() => activate(field)}
            >
              <Icon
                name={
                  field === "bcc" ? "eyeOff" : field === "cc" ? "copy" : "mail"
                }
                size={15}
              />
              <strong>{label}</strong>
              <span>{count}</span>
              {active === field && <Icon name="check" size={15} />}
            </Button>
            <div className="ed-chips">
              {!count && (
                <Button
                  variant="plain"
                  aria-label={label}
                  className="ed-target-empty"
                  onClick={() => activate(field)}
                >
                  <Icon name="plus" size={16} />
                </Button>
              )}
              {prior.map((token, i) => {
                const parsed = parseMailAddressDisplay(token);
                return (
                  <span
                    key={token + i}
                    className="ed-chip ed-prior"
                    title={t("enterprise.already") + " · " + token}
                  >
                    {parsed.name || parsed.email}
                  </span>
                );
              })}
              {people[field].map((person) => (
                <Button
                  variant="plain"
                  key={person.email}
                  title={person.email}
                  className="ed-chip"
                  aria-label={t("enterprise.remove", {
                    name: person.name,
                    field: label,
                  })}
                  onClick={() => remove(person.email)}
                >
                  <span className="truncate">{person.name}</span>
                  <Icon name="x" size={12} />
                </Button>
              ))}
            </div>
          </section>
        );
      })}
    </aside>
  );
}
