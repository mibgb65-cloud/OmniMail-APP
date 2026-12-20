import { Checkbox } from "../../common/Checkbox";
import type { ContactItem } from "../../../types/workspace";
import { useVirtualRows } from "../useVirtualRows";

interface MemberListProps {
  people: ContactItem[];
  checked: Set<string>;
  disabled: boolean;
  empty: string;
  onCheck: (id: string, checked: boolean) => void;
}

export const MEMBER_ROW_HEIGHT = 40;

export function MemberList({
  people,
  checked,
  disabled,
  empty,
  onCheck,
}: MemberListProps) {
  const { viewportRef, onScroll, start, end, topHeight, bottomHeight } =
    useVirtualRows(people.length, MEMBER_ROW_HEIGHT, 0);
  const visible = people.slice(start, end);
  return (
    <div className="group-member-list" ref={viewportRef} onScroll={onScroll}>
      {!people.length && <span className="group-empty">{empty}</span>}
      {topHeight > 0 && (
        <div aria-hidden="true" style={{ height: topHeight, flexShrink: 0 }} />
      )}
      {visible.map((person) => (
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
      {bottomHeight > 0 && (
        <div
          aria-hidden="true"
          style={{ height: bottomHeight, flexShrink: 0 }}
        />
      )}
    </div>
  );
}
