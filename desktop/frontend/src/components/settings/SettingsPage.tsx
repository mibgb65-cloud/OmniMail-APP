import type { ReactNode } from "react";
import { useI18n } from "../../i18n";
import { useApp } from "../../state/AppContext";
import { Icon } from "../common/Icon";
import { FadeScroll } from "../common/scroll-fade/FadeScroll";
import { Button } from "../ui/button";
import { DialogHeader, DialogTitle } from "../ui/dialog";

export function SettingsPage({
  title,
  badge,
  onBack,
  backLabel,
  busy,
  children,
}: {
  title: string;
  badge?: ReactNode;
  onBack?: () => void;
  backLabel?: string;
  busy?: boolean;
  children: ReactNode;
}) {
  const { workspace } = useApp();
  const { t } = useI18n();
  return (
    <section className="settings-content">
      <DialogHeader>
        <div className="row settings-page-title">
          {onBack && (
            <Button
              variant="icon"
              className="settings-header-button"
              aria-label={backLabel ?? t("common.back")}
              disabled={busy}
              onClick={onBack}
            >
              <Icon name="arrowLeft" size={16} />
            </Button>
          )}
          <DialogTitle className="truncate">{title}</DialogTitle>
          {badge}
        </div>
        <Button
          variant="iconOutline"
          className="settings-header-button"
          aria-label={t("settings.closeSettingsAria")}
          onClick={() => workspace.setOverlay({ type: "none" })}
        >
          <Icon name="x" size={14} />
        </Button>
      </DialogHeader>
      <FadeScroll className="modal-body" label={title}>
        <div className="settings-tab-stage settings-stack">{children}</div>
      </FadeScroll>
    </section>
  );
}
