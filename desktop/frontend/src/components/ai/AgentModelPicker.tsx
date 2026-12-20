import { Button } from "../ui/button";
import {
  useCallback,
  useId,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
} from "react";
import { useI18n } from "../../i18n";
import type { AgentModelOption } from "../../types/agent";
import { Icon } from "../common/Icon";
import {
  computePopoverGeometry,
  usePopoverDismiss,
  type PopoverGeometry,
} from "../common/popoverPosition";
import { AgentModelPopover } from "./AgentModelPopover";
import {
  buildAgentModelChoices,
  resolveAgentModelTriggerMeta,
  type AgentModelChoice,
} from "./agentModelChoices";

export function AgentModelPicker({
  value,
  defaultModel = "",
  models = [],
  disabled = false,
  compact = false,
  ariaLabel,
  onChange,
}: {
  value: string;
  defaultModel?: string;
  models?: AgentModelOption[];
  disabled?: boolean;
  compact?: boolean;
  ariaLabel?: string;
  onChange: (model: string) => void;
}) {
  const { t } = useI18n();
  const listId = useId();
  const [geo, setGeo] = useState<PopoverGeometry | null>(null);
  const [search, setSearch] = useState("");
  const [focusIdx, setFocusIdx] = useState(0);
  const btnRef = useRef<HTMLButtonElement | null>(null);
  const menuRef = useRef<HTMLDivElement | null>(null);
  const isOpen = geo !== null;
  const closeMenu = useCallback(() => {
    setGeo(null);
    setSearch("");
  }, []);
  usePopoverDismiss(isOpen, btnRef, menuRef, closeMenu);

  const trimmedVal = value.trim();
  const triggerMeta = resolveAgentModelTriggerMeta(
    value,
    defaultModel,
    models,
    t,
  );
  const choices = useMemo(
    () => buildAgentModelChoices(value, defaultModel, models, search, t),
    [defaultModel, models, search, t, value],
  );

  const openMenu = () => {
    if (!btnRef.current || disabled) return;

    setFocusIdx(
      Math.max(
        0,
        choices.findIndex((item) => item.value === trimmedVal),
      ),
    );
    const composer = btnRef.current
      .closest<HTMLElement>(".agent-input-footer")
      ?.querySelector<HTMLElement>(".agent-context-bar");
    const anchor = composer ?? btnRef.current;
    const geometry = computePopoverGeometry(
      anchor,
      360,
      composer ? 0 : 290,
      360,
    );
    setGeo({ ...geometry, width: Math.min(geometry.width, 312) });
  };

  const commit = (choice?: AgentModelChoice) => {
    if (!choice) return;
    onChange(choice.value);
    closeMenu();
    btnRef.current?.focus({ preventScroll: true });
  };

  const handleKeyDown = (e: ReactKeyboardEvent<HTMLElement>) => {
    if (disabled || e.nativeEvent.isComposing) return;
    if (!isOpen) {
      if (["Enter", " ", "ArrowDown", "ArrowUp"].includes(e.key)) {
        e.preventDefault();
        openMenu();
      }
      return;
    }
    if (e.key === "Tab") {
      closeMenu();
      btnRef.current?.focus({ preventScroll: true });
      return;
    }
    const n = Math.max(1, choices.length);
    if (e.key === "ArrowDown") {
      e.preventDefault();
      setFocusIdx((i) => (i + 1) % n);
    } else if (e.key === "ArrowUp") {
      e.preventDefault();
      setFocusIdx((i) => (i - 1 + n) % n);
    } else if (e.key === "Enter") {
      e.preventDefault();
      commit(choices[focusIdx]);
    }
  };

  return (
    <>
      <Button
        variant="plain"
        ref={btnRef}
        role="combobox"
        aria-expanded={isOpen}
        aria-controls={isOpen ? listId : undefined}
        aria-haspopup="listbox"
        aria-label={ariaLabel ?? t("agentCopilot.modelPickerAria")}
        title={triggerMeta.title}
        disabled={disabled}
        data-open={isOpen ? "true" : "false"}
        className={`agent-model-trigger${compact ? " compact" : ""}`}
        onClick={() => (isOpen ? closeMenu() : openMenu())}
        onKeyDown={handleKeyDown}
      >
        {!compact && (
          <Icon name="sparkle" size={13} className="agent-model-trigger-icon" />
        )}
        <span className="agent-model-trigger-text truncate">
          {triggerMeta.label}
        </span>
        <Icon name="chevronDown" size={13} className="select-chevron" />
      </Button>

      {geo && (
        <AgentModelPopover
          ref={menuRef}
          geo={geo}
          listId={listId}
          search={search}
          choices={choices}
          selectedValue={trimmedVal}
          focusIdx={focusIdx}
          onSearch={(next) => {
            setSearch(next);
            setFocusIdx(0);
          }}
          onFocusIdx={setFocusIdx}
          onCommit={commit}
          onKeyDown={handleKeyDown}
        />
      )}
    </>
  );
}
