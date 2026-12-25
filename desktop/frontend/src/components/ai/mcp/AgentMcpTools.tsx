import { useCallback, useId, useRef, useState, type RefObject } from "react";
import { createPortal } from "react-dom";
import { useI18n } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { Icon } from "../../common/Icon";
import {
  computePopoverGeometry,
  usePopoverDismiss,
  type PopoverGeometry,
} from "../../common/popoverPosition";
import { Button } from "../../ui/button";
import { McpBrowser } from "./McpBrowser";

export function AgentMcpTools({
  input,
  disabled = false,
  prompt,
  onChange,
}: {
  disabled?: boolean;
  input: RefObject<HTMLTextAreaElement | null>;
  prompt: string;
  onChange: (prompt: string) => void;
}) {
  const { t } = useI18n();
  const { agentStore, aiStore, workspace } = useApp();
  const id = useId();
  const trigger = useRef<HTMLButtonElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const [geo, setGeo] = useState<PopoverGeometry | null>(null);
  const close = useCallback(() => setGeo(null), []);
  usePopoverDismiss(!!geo, trigger, panel, close, {
    ignoreOutsideScroll: true,
  });
  if (geo && (disabled || aiStore?.aiOpen === false)) close();
  const toggle = () => {
    const el = trigger.current;
    if (geo || !el) return close();
    const pane = el.closest(".agent-copilot-pane");
    const bounds = pane?.getBoundingClientRect();
    const header = pane
      ?.querySelector(".agent-copilot-header")
      ?.getBoundingClientRect();
    const space = el.getBoundingClientRect().top - (header?.bottom ?? 0) - 16;
    const width = Math.min(354, (bounds?.width || window.innerWidth) - 24);
    const position = computePopoverGeometry(
      el,
      400,
      width,
      Math.min(474, space),
    );
    setGeo({
      ...position,
      left: bounds?.width
        ? Math.max(
            10,
            Math.min(bounds.left + 12, window.innerWidth - position.width - 10),
          )
        : position.left,
    });
  };
  const prefix = prompt && !/\s$/.test(prompt) ? prompt + "\n" : prompt;
  const title = t("agentTools.toolTitle");
  return (
    <>
      <Button
        variant="plain"
        className="agent-skill-pill agent-mcp-trigger"
        ref={trigger}
        aria-label={title}
        disabled={disabled}
        aria-haspopup="dialog"
        aria-controls={geo ? id : undefined}
        aria-expanded={!!geo}
        onClick={toggle}
      >
        <Icon name="plug" size={15} />
        {t("agentTools.label")}
        {agentStore.mcpSessionLive && (
          <i className="agent-mcp-live" aria-hidden="true" />
        )}
      </Button>
      {geo &&
        createPortal(
          <div
            ref={panel}
            id={id}
            role="dialog"
            aria-label={title}
            className="agent-model-popover agent-mcp-popover"
            style={{
              top: geo.top,
              bottom: geo.bottom,
              left: geo.left,
              width: geo.width,
              maxHeight: geo.maxHeight,
            }}
          >
            <McpBrowser
              remaining={16000 - prefix.length}
              onInsert={(text) => {
                close();
                onChange(prefix + text);
                input.current?.focus({ preventScroll: true });
              }}
              onSettings={() => {
                close();
                workspace.setOverlay({
                  type: "settings",
                  tab: "mcp",
                  mcpSection: "internal",
                });
              }}
            />
          </div>,
          document.body,
        )}
    </>
  );
}
