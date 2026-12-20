import { useLayoutEffect, useRef, type RefObject } from "react";
import { createPortal } from "react-dom";
import { computePopoverGeometry } from "../common/popoverPosition";
import { useI18n } from "../../i18n";
import type { Recipient } from "../contacts/enterprise/recipients";
import type { GroupSuggestion } from "../contacts/enterprise/localDirectory";
import { Icon } from "../common/Icon";
import { Badge } from "../ui/badge";
import { Button } from "../ui/button";

interface Props {
  anchor: RefObject<HTMLDivElement | null>;
  id: string;
  items: (Recipient | GroupSuggestion)[];
  index: number;
  select: (item: Recipient | GroupSuggestion) => void;
}

export function RecipientSuggestions({
  anchor,
  id,
  items,
  index,
  select,
}: Props) {
  const menu = useRef<HTMLDivElement>(null);
  const { t, localizeGroup } = useI18n();
  useLayoutEffect(() => {
    const input = anchor.current?.querySelector("input");
    const panel = menu.current;
    if (!input || !panel) return;
    function reposition() {
      if (!input || !panel) return;
      const pos = computePopoverGeometry(input, items.length * 52 + 12, 300);
      panel.style.left = pos.left + "px";
      panel.style.top = pos.top === undefined ? "" : pos.top + "px";
      panel.style.bottom = pos.bottom === undefined ? "" : pos.bottom + "px";
      panel.style.width = Math.min(pos.width, 400) + "px";
      panel.style.maxHeight = pos.maxHeight + "px";
    }
    reposition();
    window.addEventListener("resize", reposition);
    window.addEventListener("scroll", reposition, true);
    return () => {
      window.removeEventListener("resize", reposition);
      window.removeEventListener("scroll", reposition, true);
    };
  }, [anchor, items.length]);
  useLayoutEffect(() => {
    menu.current?.children[index]?.scrollIntoView?.({ block: "nearest" });
  }, [index]);
  return createPortal(
    <div
      className="context-menu recipient-options"
      ref={menu}
      id={id}
      role="listbox"
    >
      {items.map((person, i) => (
        <Button
          variant="plain"
          key={"group" in person ? "group-" + person.group : person.email}
          role="option"
          id={id + "-" + i}
          aria-selected={index === i}
          tabIndex={-1}
          className="context-menu-item"
          onMouseDown={(e) => e.preventDefault()}
          onClick={() => select(person)}
        >
          {"group" in person ? (
            <>
              <Icon name="users" size={16} />
              <div style={{ minWidth: 0 }}>
                <strong className="truncate">
                  {localizeGroup(person.group)}
                </strong>
                <div className="text-xs text-muted">
                  {t("enterprise.groupSuggestion", {
                    count: person.members.length,
                  })}
                </div>
              </div>
            </>
          ) : (
            <>
              <div style={{ minWidth: 0 }}>
                <div className="truncate" style={{ fontWeight: 600 }}>
                  {person.name}{" "}
                  {person.department && (
                    <span className="text-xs text-muted">
                      {person.department}
                    </span>
                  )}
                </div>
                <div className="text-xs text-muted truncate">
                  {person.email}
                </div>
              </div>
              {person.vip && <Badge variant="warning">VIP</Badge>}
            </>
          )}
        </Button>
      ))}
    </div>,
    document.body,
  );
}
