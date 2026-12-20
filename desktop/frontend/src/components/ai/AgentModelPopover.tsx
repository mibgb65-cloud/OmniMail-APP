import { useLayoutEffect, useRef, type KeyboardEvent, type Ref } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../i18n";
import { Icon } from "../common/Icon";
import type { PopoverGeometry } from "../common/popoverPosition";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { Button } from "../ui/button";
import { Input } from "../ui/input";
import { Label } from "../ui/label";
import type { AgentModelChoice } from "./agentModelChoices";

export function AgentModelPopover({
  ref,
  geo,
  listId,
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
  listId: string;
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
  const searchRef = useRef<HTMLInputElement>(null);
  const listRef = useRef<HTMLDivElement>(null);
  const pointing = useRef(false);
  const activeId = choices[focusIdx] ? listId + "-" + focusIdx : undefined;

  useLayoutEffect(() => {
    searchRef.current?.focus({ preventScroll: true });
  }, []);
  useLayoutEffect(() => {
    if (!pointing.current) {
      listRef.current?.children[focusIdx]?.scrollIntoView?.({
        block: "nearest",
      });
    }
  }, [focusIdx, search]);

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
      <Label className="agent-model-search-row">
        <Icon name="search" size={17} />
        <Input
          variant="plain"
          ref={searchRef}
          type="search"
          role="combobox"
          autoComplete="off"
          spellCheck={false}
          className="agent-model-search"
          aria-label={t("agentCopilot.modelSearchPlaceholder")}
          placeholder={t("agentCopilot.modelSearchPlaceholder")}
          aria-autocomplete="list"
          aria-expanded="true"
          aria-controls={listId}
          aria-activedescendant={activeId}
          value={search}
          onChange={(e) => {
            pointing.current = false;
            onSearch(e.target.value);
          }}
          onKeyDown={(e) => {
            pointing.current = false;
            onKeyDown(e);
          }}
        />
      </Label>
      <FadeScroll
        surface="--bg-popover"
        className="agent-model-list-scroll"
        viewportProps={{ tabIndex: -1 }}
      >
        <div
          ref={listRef}
          id={listId}
          className="agent-model-options"
          role="listbox"
          aria-label={t("agentCopilot.modelPickerAria")}
        >
          {choices.map((choice, idx) => {
            const selected = !choice.isCustom && choice.value === selectedValue;
            return (
              <Button
                variant="plain"
                key={choice.value}
                role="option"
                id={listId + "-" + idx}
                tabIndex={-1}
                title={choice.value || choice.sublabel}
                data-automatic={!choice.value}
                aria-selected={selected}
                className="agent-model-option"
                data-focused={focusIdx === idx}
                onMouseMove={() => {
                  pointing.current = true;
                  if (focusIdx !== idx) onFocusIdx(idx);
                }}
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => onCommit(choice)}
              >
                <span className="agent-model-option-main">
                  <span className="agent-model-name">{choice.label}</span>
                  {choice.sublabel && (
                    <span className="agent-model-option-sub">
                      {choice.sublabel}
                    </span>
                  )}
                </span>
                {choice.badge && (
                  <span className="agent-model-badge">{choice.badge}</span>
                )}
                <span className="agent-model-check">
                  {selected && <Icon name="check" size={17} />}
                </span>
              </Button>
            );
          })}
        </div>
        {!choices.length && (
          <div className="agent-model-empty" role="status">
            {t("agentCopilot.modelNoMatch")}
          </div>
        )}
      </FadeScroll>
    </div>,
    document.body,
  );
}
