import { Checkbox } from "../../common/Checkbox";
import type { ContactItem } from "../../../types/workspace";

interface MemberListProps {
  people: ContactItem[];
  checked: Set<string>;
  disabled: boolean;
  empty: string;
  onCheck: (id: string, checked: boolean) => void;
}

export function MemberList({
  people,
  checked,
  disabled,
  empty,
  onCheck,
}: MemberListProps) {
  return (
    <div className="group-member-list">
      {!people.length && <span className="group-empty">{empty}</span>}
      {people.map((person) => (
        <Checkbox
          key={person.id}
          checked={checked.has(person.id)}
          ariaLabel={person.name + " " + person.email}
          disabled={disabled}
          onChange={(value) => onCheck(person.id, value)}
        >
          <span className="group-member-name">
            <strong className="truncate">{person.name}</strong>
            <span className="truncate text-muted">{person.email}</span>
          </span>
        </Checkbox>
      ))}
    </div>
  );
}
