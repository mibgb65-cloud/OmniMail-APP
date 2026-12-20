import {
  DialogOverlay,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "../ui/dialog";
import { Button } from "../ui/button";
import type { CSSProperties, ReactNode } from "react";
import { useI18n } from "../../i18n";
import { Switch } from "../ui/switch";
import { Icon } from "./Icon";
import { Tooltip } from "./Tooltip";
import { FadeScroll } from "./scroll-fade/FadeScroll";

interface ModalShellProps {
  heading?: string;
  subtitle?: string;
  badge?: ReactNode;
  maxWidth?: number;
  onClose: () => void;
  footer?: ReactNode;
  children: ReactNode;
  headerRight?: ReactNode;
  noPadding?: boolean;
  cardClassName?: string;
  backdropClassName?: string;
  ariaLabel?: string;
}

export function ModalShell({
  heading,
  subtitle,
  badge,
  maxWidth = 640,
  onClose,
  footer,
  children,
  headerRight,
  noPadding = false,
  cardClassName,
  backdropClassName,
  ariaLabel,
}: ModalShellProps) {
  const { t } = useI18n();

  return (
    <DialogOverlay
      className={backdropClassName}

      onDismiss={onClose}
    >
      <DialogContent
        aria-label={ariaLabel ?? heading}
        className={cardClassName}
        style={{ "--modal-max-w": `${maxWidth}px` } as CSSProperties}
      >
        {heading && (
          <DialogHeader>
            <div style={{ minWidth: 0 }}>
              <div className="dialog-title-row">
                <DialogTitle>{heading}</DialogTitle>
                {badge}
              </div>
              {subtitle && <p className="modal-sub">{subtitle}</p>}
            </div>
            <div className="dialog-actions">
              {headerRight}
              <Tooltip label={t("common.closeModal")} shortcut="Esc">
                <Button
                  variant="iconOutline"
                  onClick={onClose}
                  aria-label={t("common.closeModal")}
                >
                  <Icon name="x" size={15} />
                </Button>
              </Tooltip>
            </div>
          </DialogHeader>
        )}
        {noPadding ? (
          <div className="pcm-stage-slot">
            <div className="dialog-stage">{children}</div>
            {footer && <DialogFooter>{footer}</DialogFooter>}
          </div>
        ) : (
          <>
            <FadeScroll
              className="modal-body"
              label={
                heading
                  ? t("common.modalBodyNamed", { heading })
                  : t("common.modalBody")
              }
            >
              {children}
            </FadeScroll>
            {footer && <DialogFooter>{footer}</DialogFooter>}
          </>
        )}
      </DialogContent>
    </DialogOverlay>
  );
}

interface ToggleSwitchProps {
  checked: boolean;
  onChange: (next: boolean) => void;
  ariaLabel: string;
}

export function ToggleSwitch({
  checked,
  onChange,
  ariaLabel,
}: ToggleSwitchProps) {
  return (
    <Switch
      checked={checked}
      aria-label={ariaLabel}
      onCheckedChange={onChange}
    />
  );
}
