import { useLayoutEffect, useRef, type KeyboardEvent, type Ref } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import type { PopoverGeometry } from "../common/popoverPosition";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import type { AgentModelChoice } from "./agentModelChoices";

export function AgentModelPopover({
  ref,
  geo,
  search,
  choices,
  selectedValue,
  focusIdx,
  onSearch,
  onFocusIdx,
  onCommit,
  onKeyDown,
}: {
  ref: Ref<HTMLDivElement>;
  geo: PopoverGeometry;
  search: string;
  choices: AgentModelChoice[];
  selectedValue: string;
  focusIdx: number;
  onSearch: (next: string) => void;
  onFocusIdx: (idx: number) => void;
  onCommit: (choice: AgentModelChoice) => void;
  onKeyDown: (e: KeyboardEvent<HTMLElement>) => void;
}) {
  const { t } = useI18n();
  const searchRef = useRef<HTMLInputElement | null>(null);

  useLayoutEffect(() => {
    searchRef.current?.focus({ preventScroll: true });
  }, []);

  return createPortal(
    <div
      ref={ref}
      data-omnimail-popover="agent-model"
      data-side={geo.side}
      className="agent-model-popover"
      style={{
        left: geo.left,
        top: geo.top,
        bottom: geo.bottom,
        width: geo.width,
        maxHeight: geo.maxHeight,
      }}
    >
      <input
        ref={searchRef}
        type="search"
        className="agent-model-search"
        aria-label={t("agentCopilot.modelSearchPlaceholder")}
        placeholder={t("agentCopilot.modelSearchPlaceholder")}
        value={search}
        onChange={(e) => onSearch(e.target.value)}
        onKeyDown={onKeyDown}
      />
      <FadeScroll surface="--bg-popover" className="agent-model-list-scroll">
        <div className="agent-model-options" role="listbox">
          {choices.map((c, idx) => {
            const selected = !c.isCustom && c.value === selectedValue;
            return (
              <button
                key={
                  c.isCustom ? `__custom_${c.value}` : c.value || "__default"
                }
                type="button"
                role="option"
                aria-selected={selected}
                className={`agent-model-option${selected ? " selected" : ""}${focusIdx === idx ? " focused" : ""}`}
                onMouseEnter={() => onFocusIdx(idx)}
                onClick={() => onCommit(c)}
              >
                <span className="agent-model-option-main">
                  <span className="truncate">{c.label}</span>
                  {c.sublabel && (
                    <span className="agent-model-option-sub truncate">
                      {c.sublabel}
                    </span>
                  )}
                </span>
                <span className="row" style={{ gap: 5, flexShrink: 0 }}>
                  {c.badge && (
                    <span className="agent-model-badge">{c.badge}</span>
                  )}
                  {selected && <Icon name="check" size={12} />}
                </span>
              </button>
            );
          })}
          {choices.length === 0 && (
            <div className="agent-model-empty" role="status">
              {t("agentCopilot.modelNoMatch")}
            </div>
          )}
        </div>
      </FadeScroll>
    </div>,
    document.body,
  );
}
