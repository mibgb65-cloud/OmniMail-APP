import { useState } from "react";
import { useI18n } from "../../../i18n";
import type { Member } from "../../../services/enterpriseDirectory";
import { Checkbox } from "../../common/Checkbox";
import { Icon } from "../../common/Icon";
import { Button } from "../../ui/button";
import {
  alreadyIncluded,
  listDepartments,
  type RecipientField,
} from "./recipients";
import type { Selection } from "./selection";

interface Props {
  members: Member[];
  used: Set<string>;
  selected: Selection;
  target: RecipientField;
  change: (next: Selection) => void;
  empty: string;
}

export function DirectoryMembers({
  members,
  used,
  selected,
  target,
  change,
  empty,
}: Props) {
  const { t } = useI18n();
  const [limit, setLimit] = useState(80);
  const [expanded, setExpanded] = useState("");
  const available = members.filter(
    (m) =>
      !m.blocked &&
      (selected.has(m.email) || !alreadyIncluded(m, used)) &&
      (!selected.has(m.email) || selected.get(m.email) === target),
  );
  const count = available.filter((m) => selected.has(m.email)).length;
  const toggle = (rows: Member[], add: boolean) => {
    const next = new Map(selected);
    for (const row of rows) {
      if (add) next.set(row.email, target);
      else next.delete(row.email);
    }
    change(next);
  };
  return (
    <div className="ed-members">
      <div className="ed-list-heading">
        <Checkbox
          size="sm"
          ariaLabel={t("enterprise.selectAll")}
          checked={!!count && count === available.length}
          indeterminate={count > 0 && count < available.length}
          disabled={!available.length}
          onChange={(add) => toggle(available, add)}
        >
          {t("enterprise.selectAll")} ({members.length})
        </Checkbox>
        <span>
          <Icon name="arrowRight" size={14} />
          {t(`enterprise.${target}`)}
        </span>
      </div>
      <div
        className="ed-list"
        onScroll={(event) => {
          const el = event.currentTarget;
          if (
            el.scrollTop + el.clientHeight >= el.scrollHeight - 300 &&
            limit < members.length
          )
            setLimit(limit + 80);
        }}
      >
        {!members.length && <div className="ed-empty">{empty}</div>}
        {members.slice(0, limit).map((person) => {
          const { email, name, department, title, blocked } = person;
          const taken = !selected.has(email) && alreadyIncluded(person, used);
          const field = selected.get(email);
          const details = [
            person.aliases?.join(" · "),
            person.mobile && t("enterprise.mobile") + " " + person.mobile,
            person.phone && t("enterprise.phone") + " " + person.phone,
            person.fax && t("enterprise.fax") + " " + person.fax,
          ]
            .filter(Boolean)
            .join(" · ");
          const subtitle = [department, title].filter(Boolean).join(" · ");
          return (
            <div className="ed-member" key={email} data-selected={!!field}>
              <Button
                variant="plain"
                className="ed-member-main"
                aria-label={name + " " + email}
                aria-pressed={!!field}
                disabled={blocked || taken}
                title={[name, email, subtitle].join("\n")}
                onClick={(event) => {
                  if (event.detail < 2) toggle([person], field !== target);
                }}
              >
                <span className="ed-mark">
                  {field ? <Icon name="check" size={13} /> : null}
                </span>
                <span className="ed-identity">
                  <strong className="truncate">{name}</strong>
                  <span className="truncate">{email}</span>
                </span>
                <span className="ed-affiliation">
                  {blocked || taken ? (
                    t(blocked ? "enterprise.blocked" : "enterprise.already")
                  ) : field ? (
                    t(`enterprise.${field}`)
                  ) : (
                    <>
                      <span className="truncate">
                        {listDepartments(person)
                          .map((path) => path.split(" / ").at(-1))
                          .join(" · ")}
                      </span>
                      <span className="truncate">{title}</span>
                    </>
                  )}
                </span>
              </Button>
              {!!details && (
                <Button
                  variant="icon"
                  aria-expanded={expanded === email}
                  aria-label={t("enterprise.details", { name })}
                  onClick={() => setExpanded(expanded === email ? "" : email)}
                >
                  <Icon
                    name={expanded === email ? "chevronUp" : "info"}
                    size={15}
                  />
                </Button>
              )}
              {expanded === email && (
                <div className="ed-details">
                  {subtitle}
                  <br />
                  {details}
                </div>
              )}
            </div>
          );
        })}
      </div>
    </div>
  );
}
