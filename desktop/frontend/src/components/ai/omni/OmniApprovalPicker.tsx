import { useCallback, useId, useLayoutEffect, useRef, useState } from "react";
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
import "./approval.css";

const options = [
  { mode: "manual", label: "omni.manual", hint: "omni.manualHint" },
  { mode: "auto", label: "omni.automatic", hint: "omni.automaticHint" },
] as const;

export function OmniApprovalPicker({
  model,
  disabled,
}: {
  model: string;
  disabled: boolean;
}) {
  const { t } = useI18n();
  const { agentStore } = useApp();
  const { mode, set } = agentStore.approval;
  const auto = mode === "auto";
  const id = useId();
  const trigger = useRef<HTMLButtonElement>(null);
  const menu = useRef<HTMLDivElement>(null);
  const [geo, setGeo] = useState<PopoverGeometry | null>(null);
  const close = useCallback(() => setGeo(null), []);
  usePopoverDismiss(!!geo, trigger, menu, close);
  useLayoutEffect(() => {
    if (geo)
      menu.current
        ?.querySelector<HTMLElement>('[aria-checked="true"]')
        ?.focus();
  }, [geo]);
  const label = t(auto ? "omni.automatic" : "omni.manual");
  return (
    <>
      <span className="text-xs truncate" title={model}>
        {model}
      </span>
      <Button
        ref={trigger}
        variant="plain"
        className="omni-approval-trigger"
        data-mode={mode}
        disabled={disabled}
        aria-label={t("omni.nextApproval") + " · " + label}
        aria-expanded={!!geo}
        aria-controls={geo ? id : undefined}
        aria-haspopup="menu"
        onClick={(event) =>
          setGeo(
            geo ? null : computePopoverGeometry(event.currentTarget, 188, 312),
          )
        }
        onKeyDown={(event) => {
          if (event.key === "ArrowUp" || event.key === "ArrowDown") {
            event.preventDefault();
            setGeo(computePopoverGeometry(event.currentTarget, 188, 312));
          }
        }}
      >
        <Icon name={auto ? "shieldWarning" : "shield"} size={15} />
        {label}
        <Icon name="chevronDown" size={12} />
      </Button>
      {geo &&
        createPortal(
          <div
            ref={menu}
            role="menu"
            id={id}
            className="omni-approval-menu"
            aria-labelledby={id + "-title"}
            style={{
              left: geo.left,
              width: geo.width,
              top: geo.top,
              bottom: geo.bottom,
              maxHeight: geo.maxHeight,
            }}
            onKeyDown={(event) => {
              if (event.key === "Tab") {
                close();
                trigger.current?.focus();
              }
              if (!["ArrowUp", "ArrowDown", "Home", "End"].includes(event.key))
                return;
              event.preventDefault();
              const items =
                menu.current?.querySelectorAll<HTMLButtonElement>("button");
              if (!items) return;
              const first =
                event.key === "Home" ||
                (event.key !== "End" && items[0] !== document.activeElement);
              items[first ? 0 : 1].focus();
            }}
          >
            <div id={id + "-title"}>{t("omni.approvalTitle")}</div>
            {options.map((item) => (
              <Button
                variant="plain"
                key={item.mode}
                data-mode={item.mode}
                role="menuitemradio"
                aria-checked={item.mode === mode}
                tabIndex={-1}
                onClick={() => {
                  set(item.mode);
                  close();
                  trigger.current?.focus({ preventScroll: true });
                }}
              >
                <span>
                  {t(item.label)}
                  <small>{t(item.hint)}</small>
                </span>
                {item.mode === mode && <Icon name="check" size={18} />}
              </Button>
            ))}
          </div>,
          document.body,
        )}
    </>
  );
}
